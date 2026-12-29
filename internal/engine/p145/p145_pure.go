package p145

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p144"
	"math"
	"unsafe"
)

func Fn66(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, d, c, n, t, e, f, C, D, E, g, h, o, F, G int32
	var u, H, I, J, v, w, p, i, j, q, K, L, x, N, O, P int32
	var y, z, r, k, l, s, Q, R, A int32
	B = m.G0
	b = B - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	c = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	n = d + c*l1
	t = d + c*l0
	e = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	C = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, n, t, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= C {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = d + c*l0
	h = d + c*l1
	o = c
e:
	if o != 0 {
		F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(G)
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(F)
		u = 1
		g = g + u
		h = h + u
		o = o + -1
		goto e
	}
d:
	H = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d+c*l2, n, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= H {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	v = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	p = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = w + p*l1
	j = w + p*l2
	q = p
f:
	if q == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(K)
	x = 1
	i = i + x
	j = j + x
	q = q + -1
	goto f
a:
	return
b:
	N = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, n, t, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 <= N {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	y = b + 32
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	r = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k = z + r*l0
	l = z + r*l1
	s = r
g:
	if s != 0 {
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(R)
		*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
		A = 1
		k = k + A
		l = l + A
		s = s + -1
		goto g
	}
c:
	m.G0 = b + 48
	return
	goto c
}
func Fn81(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, i, b, j, k, c, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if uint32(e) < 1072693248 {
		goto b
	}
	if e+-1072693248|base.I32_wrap_i64(d) != 0 {
		goto c
	}
	if -1 < d {
		goto d
	}
	h = float64(3.141592653589793)
e:
	return h
b:
	if uint32(e) < 1071644672 {
		goto f
	}
	if -1 < d {
		goto g
	}
	i = float64(1)
	b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
	j = base.F64_sqrt(b)
	k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
	return base.F64_add(k, k)
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
d:
	h = float64(0)
	goto e
a:
	return o
g:
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f)), base.F64_mul(g, base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)))), f)
	o = base.F64_add(n, n)
	goto a
f:
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto a
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
}
func Fn195(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var l, n, b, o, c, h, d, p, q, i, j, f, k, e, r, s int32
	var t, u, v, w, x, y int32
	var g int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 < 1 {
		goto c
	}
	g = l2
	c = 0
d:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152027
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152028
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p <= c {
		goto e
	}
	q = base.I32_wrap_i64(g)
	*(*uint8)(unsafe.Add(a, uint32(d+c+12))) = uint8(q)
	i = c + 1
	if l1 != i {
		g = g >> 8
		c = i
		goto d
	}
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152029
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152031
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	e = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto f
	}
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+108))
	m.T0[w].(func(*base.Module, int32, int32, int32, int32))(m, e, k, t, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
e:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 729749303328768
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = c | 1
	Fn253(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn253(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169947
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82502168)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169948
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn252(m, c, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		*(*int32)(unsafe.Add(a, _consts[6])) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, j, k, c, l, e, n, o, p, q, r, d, s int32
	var t, u, f, v, w, x, y int32
	_ = s
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110986
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if j&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110987
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110988
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = Fn24743(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110990
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-5416) < 6 {
		d = c
		goto b
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
b:
	s = Fn445(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn24988(m, l0, l1, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110992
	f = Fn452(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110993
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn24744(m, l2, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return
	}
a:
	return
d:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, c, l, e, n, o, p, q, r, d, s int32
	var t, u, v, f, w, x, y, z int32
	_ = s
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109374
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if j&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109375
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109376
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn24743(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109378
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-5416) < 6 {
		d = c
		goto b
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
b:
	s = Fn445(m, l0, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn439(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109380
	f = Fn452(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn24744(m, l1, f)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return u
	}
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn753(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, d, n, o, e, p, q, r, f, g, s, t int32
	var u, v, w, h, x, y, z, A, B, c, C int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146045
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	n = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if n&d != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146046
	e = Fn536(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146047
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = Fn24901(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if q == f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146048
	g = Fn537(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146049
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = Fn24901(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146050
	v = Fn536(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
a:
	return 0
b:
	c = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146051
	h = Fn537(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146052
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	y = Fn24901(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146053
	A = Fn537(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
	goto c
}
func Fn803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x int32
	var y, z, c, A, B, C, d, D, e, E float64
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 516014550810624
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if i&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120146
	y = Fn24887(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	z = Fn25001(m, y)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120147
	c = base.F64_mul(z, float64(0.5))
	Fn24930(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120148
	Fn24900(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120151
	A = Fn24940(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = A
d:
	E = Fn25001(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn24890(m, l0, E)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 16
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120153
	B = Fn24940(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = Fn25001(m, B)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120154
	d = base.F64_mul(C, float64(0.5))
	Fn24930(m, l0, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120155
	Fn24900(m, l0, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120158
	D = Fn24887(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = D
	goto d
}
func Fn944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, c, n, o, d, p, e, q, r, f, s, g int32
	var t, u, v, h, w, x, y int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146735
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	n = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if n&c != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146736
	d = Fn536(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146737
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn24884(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146738
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn24972(m, l1, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146739
	f = Fn537(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn24883(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146741
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn24972(m, l1, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146742
	Fn24831(m, l0, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146743
	h = Fn945(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146744
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn24831(m, h, 1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, g, o, p, d, q, r, s, e, t, u, v int32
	var w, h, i, f, x int32
	var y, c float64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 139660
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	o = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if o&g != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139661
	d = Fn22911(m, 83713752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139662
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn24747(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139663
	e = Fn514(m, l0, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 2147483647
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return f
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	y = Fn24781(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 139665
	v = Fn583(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = base.F64_mul(y, base.F64_convert_i32_s(v))
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) != 0 {
		f = base.I32_trunc_sat_f64_s(c)
		goto b
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto e
	}
	h = -2147483648
f:
	if base.F64_ne(c, c) != 0 {
		goto g
	}
	i = h
h:
	f = i
	goto b
e:
	h = 2147483647
	goto f
g:
	i = 0
	goto h
}
func Fn1267(m *base.Module, l0 float64, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, h, i, j, c, d, k, l, n, o, p, q int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153852
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if h&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
e:
	if base.F64_ge(l0, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(l0, float64(1)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153853
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j <= 0 {
		goto a
	}
	c = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153855
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153856
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if d < 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k <= d {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32((l1+19)&-8+d<<3))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153857
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l <= 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22930(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1531(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, o, p, e, q, r int32
	var s, t, u, v, w int32
	var x, y float64
	_, _, _ = k, o, r
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113158
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113159
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113160
	k = Fn1586(m, c, 91)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113161
	d = Fn1982(m, c, y)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113163
	o = Fn1586(m, d, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113164
	e = Fn1982(m, d, x)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = Fn1586(m, e, 93)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113167
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1538(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, b, i, j, d, e, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	var A float64
	_ = f
	f = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 114868
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	b = Fn22911(m, 82553200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 114869
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	Fn1344(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 114871
	if d != 0 {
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
	return 0
b:
	Fn1220(m, d, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = A
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(b-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	m.G0 = c + 32
	return b
}
func Fn1794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_, _, _, _, _ = d, h, n, p, v
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 6335076761601
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1476
	h = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12657268621312
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+128))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, c, i, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1477
	p = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 13344463388672
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+136))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, c, r, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1478
	Fn1793(m, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn1799(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, g, c, d, l, n, o, e, p, q, r, s, t, u int32
	var h, i, f, v, w, x, y, z int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == j {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137882
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if d < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= d {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+12+d))))
	h = o
	i = g
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return h
f:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22930(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137885
	f = Fn22911(m, 82571424)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137887
	Fn22925(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137884
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+112))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		h = s
		i = u
		goto e
	}
a:
	return 0
}
func Fn2869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, g, l, n, c, o, p, q, r, s int32
	var d, t, u, v, w, x int32
	var y, z int64
	_, _, _, _ = h, q, y, z
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54542
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = f | 1
	Fn2870(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54543
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = g | 1
	Fn2850(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54545
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == n {
		goto b
	}
	y = Fn2871(m, c, base.I64_extend_i32_s(l0))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54546
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = Fn4162(m, l1, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54548
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == s {
		goto b
	}
	z = Fn2871(m, d, base.I64_extend_i32_s(l2))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54549
	u = Fn2872(m, l0, l1, l2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return u
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, c, n, o, p, q, d, r, s, e int32
	var t, u, v, w, x, f, y, z int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == g {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = k + l<<3
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if n&-2 != 426 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52963
	o = *(*int32)(unsafe.Add(a, uint32(c)+180))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52965
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = Fn2944(m, d, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return f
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52968
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52969
	v = *(*int32)(unsafe.Add(a, uint32(c)+132))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52967
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = Fn2886(m, e, l1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = t
		goto c
	}
a:
	return 0
}
func Fn2950(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var g, h, b, i, j, k, l, c, n, o, p, q, d, r, e, s int32
	var t, u, v, w int32
	var x, y, z, f int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == g {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = k + l<<3
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if n&-2 != 426 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52978
	o = *(*int32)(unsafe.Add(a, uint32(c)+180))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52980
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	x = Fn2951(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = x
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52983
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52984
	t = *(*int32)(unsafe.Add(a, uint32(c)+116))
	z = m.T0[t].(func(*base.Module, int32, int32) int64)(m, l1, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = z
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52982
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	y = Fn2896(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = y
		goto c
	}
a:
	return 0
}
func Fn3131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, h, b, i, j, k, l, f, n, c, o, p, q, r, s int32
	var t, u, v, w, e, x, y, z, A, B, C int32
	g = l2
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 230270376607746
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == d {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53615
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = Fn25510(m, 82637248)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = Fn22907(m, k, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53617
	c = Fn3416(m, l1, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53619
	p = Fn25510(m, 82637248)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = Fn25509(m, p, r+s<<3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		e = c
		goto b
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
b:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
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
}
func Fn3137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, c, p, d, q, e, r int32
	var s, t, u, v, w, x int32
	_, _, _ = j, n, v
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 51545
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	j = Fn4162(m, l1, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51546
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	n = Fn4162(m, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51547
	c = Fn22911(m, 82632288)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51548
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = d | 1
	Fn3138(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51550
	v = Fn3113(m, l0, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return l0
	}
a:
	return 0
}
func Fn3176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, f, g, h, c, p, q, i, d, r, s, j, t, e int32
	var u, v, w, k, l, x int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if g == 48 {
		k = l1
		l = f
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53698
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn1707(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53700
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q < 1 {
		goto d
	}
	i = 0
	d = (c + 13) & -2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53701
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	s = g + -48 + r
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53700
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = i + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j < t {
		i = j
		d = d + 2
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53702
	e = Fn22911(m, 82575928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53703
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1720(m, e, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = e
	l = w
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return k
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, q, r, s, d int32
	var t, u, v, w, x, y, z, e, A, B int32
	_ = s
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56183
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if i&1 != 0 {
		goto b
	}
	Fn3279(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56184
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56185
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+136))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56186
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+140))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56187
	y = Fn3037(m, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return e
a:
	return 0
c:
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
func Fn3360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, q, r, s, d int32
	var t, u, v, w, x, y, e, z, A int32
	var B int64
	_ = s
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56188
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if i&1 != 0 {
		goto b
	}
	Fn3279(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56189
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56190
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+136))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56191
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+132))
	B = m.T0[v].(func(*base.Module, int32, int32) int64)(m, l1, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56192
	x = Fn2877(m, B)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return e
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, q, r, s, d int32
	var t, u, v, w, x, y, e, z, A int32
	var B int64
	_ = s
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56193
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if i&1 != 0 {
		goto b
	}
	Fn3279(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56194
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56195
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+136))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56196
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+132))
	B = m.T0[v].(func(*base.Module, int32, int32) int64)(m, l1, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56197
	x = Fn2964(m, B)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return e
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3512(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, f, c, k, l, g, n, o, p, q, r, d, s, t int32
	var h, u, e, v, w, x int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == l2 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15337
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15338
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+160))
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, c, g+l1, g+l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1 - l2 + r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15339
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = t
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15340
	e = Fn22911(m, 82650384)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15341
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15342
	Fn22925(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn3565(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _ = i, s, u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 372120261492739
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86642
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86643
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86645
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86646
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86647
	s = Fn1586(m, d, 61)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86648
	u = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 86649
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
}
func Fn3573(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _ = i, s, u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 237808044212227
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55370
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55371
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55373
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55374
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55375
	s = Fn1586(m, d, 61)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55376
	u = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55377
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
}
func Fn3817(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, e, c, f, l, n, h, o, p, q, r, s int32
	var g, t, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 757559216570369
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176384
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176385
	c = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176386
	if f < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= f {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+12+f))))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if n == h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176390
	o = Fn3822(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return o
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176387
	g = Fn22911(m, 82587408)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176389
	Fn22925(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
func Fn3818(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, e, c, f, l, n, h, o, p, q, r, s int32
	var g, t, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 757507676962817
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176373
	c = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176374
	if f < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= f {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+12+f))))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if n == h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176378
	o = Fn3823(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return o
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176375
	g = Fn22911(m, 82587408)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176376
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176377
	Fn22925(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
func Fn4032(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _ = i, s, u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 45530948304899
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10602
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10603
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10605
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10607
	s = Fn1586(m, d, 61)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10608
	u = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10609
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
}
func Fn4288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, b, p, d, g, q, r, s, t, u, c, e, i, v, w int32
	var x, j, y, k, l, n, h, z, A int32
	_ = t
	f = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 144852067024899
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if d == f {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+104))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g == 0 {
		h = f
		goto c
	}
	c = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33727
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33729
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+104))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, e, l1, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	h = c
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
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
	h = k
	goto c
e:
	k = 0
	if j < k {
		goto g
	}
	l = 20
h:
	n = *(*int32)(unsafe.Add(a, uint32(c+l)))
	if n != 0 {
		c = n
		goto d
	}
	goto f
g:
	l = 16
	goto h
}
func Fn4297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, v, b, h, i, j, k, e, c, l, d, n, w, x, y, z int32
	var o, A, p, f, q, r, s, B, t, u, C int32
	g = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == g {
		t = h
		u = g
		goto b
	}
	if l2 != 0 {
		goto c
	}
	j = 16
d:
	if l2 != 0 {
		goto e
	}
	k = 20
f:
	e = 0
	c = i
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33743
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33745
	if d == l {
		goto h
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	o = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l2 != 0 {
		goto i
	}
	p = o
j:
	if -1 < p {
		f = e
		q = 33747
		r = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	f = c
	q = 33746
	r = j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c+r)))
	if s != 0 {
		e = f
		c = s
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	t = B
	u = f
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return u
h:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = 20
	goto d
e:
	k = 16
	goto f
a:
	return 0
i:
	p = w - o
	goto j
}
func Fn4407(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _ = i, s, u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 45655502356483
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10631
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10632
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10633
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10634
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10635
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10636
	s = Fn1586(m, d, 61)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10637
	u = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10638
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
}
func Fn4688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, d, q, r, s, f, t int32
	var e, u, v, w, x, y, z, g, A int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39204461477889
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+188))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9130
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+116))
	f = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if -1 < f {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9132
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto f
	}
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return g
f:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+116))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9134
	goto e
a:
	return 0
}
func Fn4721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, b, f, g, c, o, p, q, r, s, d, t, u, v, h int32
	var w, x, y, i, j, z, k, l, A int32
	e = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58622
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l3 == e {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if g < l1 {
		k = e
		l = f
		goto c
	}
	c = l1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58623
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = Fn4957(m, l3, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58624
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4958(m, l3, r, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58626
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+116))
	h = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h <= -1 {
		goto e
	}
	j = c
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = j
	l = z
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return k
b:
	Fn22909(m)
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58627
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4958(m, l3, x, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = c + 1
	if i <= g {
		c = i
		goto d
	}
	j = h
	goto f
}
func Fn4825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, r, d, s, c int32
	var t, u, v, w, x, y, e, z, A int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4260
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+192))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4261
	if l3 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if o < l+l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+120))
	d = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4264
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+116))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, d+l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return e
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = -1
	goto e
d:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+46)) = uint8(y)
	goto c
}
func Fn4929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, d, q, r, s, f, t int32
	var e, u, v, w, x, y, z, g, A int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39247411150849
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+188))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9140
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+116))
	f = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if -1 < f {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9142
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto f
	}
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return g
f:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+116))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9144
	goto e
a:
	return 0
}
func Fn4962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, b, h, e, c, o, p, q, d, r, s, t, u, i, v int32
	var f, w, x, y, z, A, j, B, k, l, C int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == g {
		k = h
		l = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4088
	c = Fn3477(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4089
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4090
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p < q {
		goto f
	}
	j = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = B
	l = j
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return l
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
	j = 1
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4091
	d = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-971) < 154 {
		f = d
		goto h
	}
	i = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	f = i
h:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+132))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn5012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, c, k, l, d, n, o, p, q, r, s, t, e int32
	var u, g, v, w, x, y, z, h, A, B int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15371687952386
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3580
	k = Fn5003(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3581
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = Fn5003(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3582
	p = Fn5001(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3584
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+108))
	e = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, d, n, p)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3586
	if e == g {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+68))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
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
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, p, q, c, r, s, t, g, u int32
	var e, f, v, w, x, y, z, h, A, B int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 167065637879809
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+188))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, d, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38900
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+116))
	g = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if -1 < g {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38902
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		f = e
		goto d
	}
b:
	Fn22909(m)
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
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return h
d:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+116))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38904
	if c == 0 {
		goto b
	}
	f = c
	goto d
}
func Fn5204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, p, q, c, r, s, t, g, u int32
	var e, f, v, w, x, y, z, h, A, B int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 167031278141441
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+188))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, d, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38892
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+116))
	g = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if -1 < g {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38894
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		f = e
		goto d
	}
b:
	Fn22909(m)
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
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return h
d:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+116))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38896
	if c == 0 {
		goto b
	}
	f = c
	goto d
}
func Fn5218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, g, d, f, h, c, i, q, j, e, r, k, s, l int32
	var n, t, u int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33182917328897
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == o {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7727
	h = l1 & f
	if h < 0 {
		goto a
	}
	c = h
	i = 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q <= c {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+c<<2)))
	if j == 0 {
		goto e
	}
	if j != l1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7728
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7729
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r <= c {
		goto a
	}
	k = (e+15)&-4 + c<<2
g:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return s
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7727
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = (i + 1) & f
	n = (c + l) & f
	if 0 <= n {
		c = n
		i = l
		goto d
	}
	goto h
e:
	k = l0 + 20
	goto g
c:
	return 0
}
func Fn5278(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, k, f, l, n, c, o, p, q, e, r int32
	var s, t, u, v, w, x int32
	_, _ = g, t
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39134
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d = Fn22911(m, 82575928)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39135
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = Fn1925(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39136
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1720(m, d, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39137
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39138
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39139
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	e = Fn1572(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39141
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	t = Fn1572(m, e, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39142
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
}
func Fn5520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, f, g, c, q, r, d, s, e, h, t int32
	var u, v, i, w, x int32
	var j int64
	_, _ = k, o
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 415477956345860
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = Fn4163(m, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96737
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if f != 0 {
		i = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96738
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82914416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96739
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn9472(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96740
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 82748760)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96742
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	h = Fn17649(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96743
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn5501(m, d, h, l1, l2, l0, c, l3, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = d
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return i
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, e, l, n, o, f, p, q, r int32
	var s, t, u, v int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 96303
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82950000)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96304
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn10240(m, c, l0, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96306
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn13345(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if n&1 != 0 {
		goto c
	}
	Fn16362(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96308
	f = Fn22911(m, 82578416)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1790(m, f, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96311
	if e == 0 {
		goto b
	}
	Fn7778(m, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 96312
	s = Fn7755(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return s
	}
a:
	return 0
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
}
func Fn5550(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, e, l, n, f, o, p, q, r, s int32
	var t, u, g, v, w int32
	_, _, _ = h, p, r
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96435
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn5551(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if d == 0 {
		g = c
		goto b
	}
	if c != 0 {
		goto c
	}
	g = d
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return g
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96436
	e = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96437
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96438
	f = Fn1572(m, e, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96439
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96440
	p = Fn1586(m, f, 10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96441
	r = Fn1572(m, f, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96442
	t = Fn1573(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
	goto b
}
func Fn5652(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12231
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82752464)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[24])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12233
	c = Fn22911(m, 82752464)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12234
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[25]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12235
	w = Fn25510(m, 82752464)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = Fn22907(m, w, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[24]))
		B = *(*int32)(unsafe.Add(a, _consts[3]))
		C = *(*int32)(unsafe.Add(a, _consts[4]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[27])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 float64, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var f, g, h, i, j, b, k, l, n, o, c, p, e, q, r, s int32
	var t, u, d, v, w, x, y, z int32
	f = l2
	g = l3
	h = l5
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l10
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l6
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1648
	c = Fn4163(m, l7)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1649
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-857) < 2 {
		d = c
		goto b
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
b:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l12
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l11
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l9
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
a:
	return
}
func Fn5962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, c, o, d, e, p, q, f, r, g, s, t int32
	var h, u, v, w, i, x, y int32
	_, _ = j, u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96815
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, _consts[28]))
	c = Fn5521(m, l0, 1, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96816
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d != 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96817
	e = Fn5530(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96818
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	q = *(*int32)(unsafe.Add(a, _consts[28]))
	f = Fn12457(m, e, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96819
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = g | 1
	Fn5894(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96820
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	u = Fn5516(m, l0, l1, c, f, h, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = w
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return i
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
}
func Fn6081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, e, k, l, n, o, p, q, r, s int32
	var t, u, v, f, w, x int32
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 417191648296962
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 416435734052865
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if c == g {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97138
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+108))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, l1, l2, l3, l4, e, l5)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97139
	q = *(*int32)(unsafe.Add(a, _consts[31]))
	r = Fn8458(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 48
	return f
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97140
	Fn6051(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97141
	u = Fn8460(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
	goto d
}
func Fn6178(m *base.Module) {
	a := m.M
	var p, q, b, r, s, t, d, u, v, w, x, y, z, h, e, A int32
	var f, g, i, j, k, B, l, C, D, c, E, n, F, o, G, H int32
	var I, J, K int32
	_ = J
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 74895
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = Fn25510(m, 82575928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = Fn22907(m, s, 4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = z - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if h < 1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = A
	i = h
c:
	j = 4
	k = g + j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	l = i + -1
	if l != 0 {
		f = f + j
		g = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 74896
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	C = Fn3469(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = C
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 74897
	c = Fn22911(m, 82755664)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 74898
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	n = Fn22911(m, 82789880)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 74899
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
		G = *(*int32)(unsafe.Add(a, _consts[3]))
		H = *(*int32)(unsafe.Add(a, _consts[4]))
		I = base.I32_div_s(c-H, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
		J = 0
		*(*int32)(unsafe.Add(a, _consts[37])) = c
		K = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn6264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, c, o, f, p, q, g, r, s, t int32
	var u, e, v, w, h, x, y int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 677458076499969
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	l = Fn6205(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157734
	c = Fn22911(m, 82787912)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	g = 2048
	r = base.I32_div_s(c-q, g)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(l0-t, g)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	h = 1
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return h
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157737
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	v = Fn6195(m, e, l1, l2, l3, l4, l5, l6)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = v
		goto d
	}
a:
	return 0
}
func Fn6289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, n, d, c, o, g, p, q, r, s, t int32
	var e, u, v, h, w, x int32
	_ = s
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 677732954406914
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	l = Fn12477(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157798
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 82787912)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157801
	if d == g {
		goto b
	}
	s = Fn3413(m, d, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157803
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	u = Fn6195(m, e, l1, l2, l3, l4, l5, l6)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		h = u
		goto d
	}
a:
	return 0
}
func Fn6307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, g, h, c, p, i, j, d, q, r, e, s int32
	var t, k, u, v int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678682142179332
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if l1 == l {
		goto b
	}
	c = Fn6740(m, l1, f, h, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 158019
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158020
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	d = Fn6199(m, l0, l1, c, i, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if r != 0 {
		goto c
	}
	k = d
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return k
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
a:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158021
	e = Fn22911(m, 82799344)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158022
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn6800(m, e, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = e
	goto d
}
func Fn6472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, c, n, o, p, d, q, e, r, g int32
	var s, t, u, v, w, x int32
	_ = s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75128
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75129
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[39]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75130
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75131
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75132
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75136
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 39)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75137
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, f, g, h, c, p, q, r, e, s, d, t, u, v int32
	var i, w, j, x, y, z, A, B, C, k, l, D int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		k = f
		l = g
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194007
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+228))
	e = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194009
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+228))
	i = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194011
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == 0 {
		goto b
	}
	j = Fn6700(m, e, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = C
	l = j
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return l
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
a:
	return 0
}
func Fn6787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, b, i, j, k, l, e, n, f, o, p, q, r, c, s int32
	var g, t, u, v, w, x, y int32
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209738
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209739
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+184))
	e = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn6786(m, l0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209741
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+192))
	c = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209743
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+120))
	m.T0[v].(func(*base.Module, int32, int32))(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn6796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, d, c, k, l, n, g, o, p, q, e, r, h int32
	var s, t, u, v int32
	var w, x, y, z float64
	_ = l
	f = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 900895160139778
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	c = Fn6611(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209757
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 900925224910848
	w = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	g = Fn12062(m, w)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209758
	if c == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209759
	e = Fn6768(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209762
	x = *(*float64)(unsafe.Add(a, uint32(c)+16))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == h {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	z = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	s = Fn6771(m, e, base.F64_add(base.F64_add(y, x), z))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
	return s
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
a:
	return 0
}
func Fn6840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, p int32
	var e, q, r, s, t, u float64
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204970
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn7257(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204971
	if c != 0 {
		goto b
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
	return 0
b:
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204972
	d = Fn22911(m, 82797704)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204973
	q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204974
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	t = *(*float64)(unsafe.Add(a, uint32(c)+32))
	u = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819660148703232
	Fn13485(m, d, base.F64_add(e, r), q)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(e, s)
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 48
	return d
}
func Fn6861(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, f, g, l, c, n, o, d, p, q, r int32
	var s, t, u, v, w, x int32
	_, _, _ = h, r, t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 194271
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = Fn7677(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194272
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn1583(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194273
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194275
	d = Fn1572(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194276
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194277
	r = Fn1586(m, d, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194278
	t = Fn1572(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 194279
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
}
func Fn6973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, f, d, n, o, p, q, g, r, e, s int32
	var t, u, h, v, w, x, y, z int32
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188068
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 82807744)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188071
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+192))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188072
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	h = 2048
	v = base.I32_div_s(c-u, h)
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 188036
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(c-x, h)
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 48
	return c
}
func Fn7254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, f, c, k, l, d, n, o, p int32
	var q, r, s, t float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201357
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = Fn7256(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201359
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = Fn6611(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201360
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if e == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201361
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201362
	r = *(*float64)(unsafe.Add(a, uint32(c)+16))
	s = Fn7258(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201363
	d = Fn22911(m, 83039216)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		t = *(*float64)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201364
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_sub(q, r)
		*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(s, base.F64_mul(t, float64(-0.5)))
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return d
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, f, c, q, g, r, s, t, h, u, i int32
	var v, j, k, w, x, y, z int32
	var e int64
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 866870429220870
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201835
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = Fn6218(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201837
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if c == q {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+204))
	h = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201839
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	v = 0
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == v {
		goto b
	}
	k = 0
	w = Fn12502(m, d, f, g, h, i, j, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return w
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
	return 0
}
func Fn7486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, i, c, j, k, l, e, n, d, o, p, q, g, r int32
	var s, t, u, v int32
	var w, x, y float64
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 897618100092930
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+228))
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208994
	w = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	x = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	d = Fn22911(m, 83039216)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208995
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208996
	if e == 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208998
	p = Fn7487(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = Fn12062(m, base.F64_add(y, base.F64_convert_i32_u(p)))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208999
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	s = Fn12026(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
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
a:
	return 0
}
func Fn7729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, c, p, q, r, e, s, t, f int32
	var u, v int32
	var w, x, g, h float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 878269272424449
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	c = m.T0[o].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(w, float64(0)) != 0 {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_eq(x, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204490
	g = float64(24)
	q = Fn13583(m, c, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return f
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
a:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 204491
	e = Fn22911(m, 83101624)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204492
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = float64(24)
	Fn13485(m, e, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = e
	goto d
}
func Fn7951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, q, r, d, s int32
	var t, e, u, v, w, x, y int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121501
	c = Fn22911(m, 82646704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121502
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3617(m, c, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121503
	d = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3617(m, d, l4)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = 0
		u = *(*int32)(unsafe.Add(a, _consts[3]))
		v = *(*int32)(unsafe.Add(a, _consts[4]))
		w = base.I32_div_s(l0-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
		x = *(*int32)(unsafe.Add(a, _consts[43]))
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, e, n, d, o, p, f, q, r int32
	var s, t, u, v, w int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 5377
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82863936)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5378
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if k&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5379
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn5498(m, c, l2, e, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5380
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5382
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn5496(m, c, t)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = 0
		*(*int32)(unsafe.Add(a, uint32(c)+140)) = v
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn8404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, c, n, o, p, d, q, e, r, g int32
	var s, t, u, v, w, x int32
	_ = s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67702
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67703
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67704
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67705
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67706
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67708
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67710
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 39)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67711
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn8629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, c, n, o, p, d, q, e, r, g int32
	var s, t, u, v, w, x int32
	_ = s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83627
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83628
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[49]))
	f = Fn15668(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83629
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83630
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83631
	p = *(*int32)(unsafe.Add(a, _consts[50]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83633
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83635
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 34)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83636
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn8714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, c, n, o, p, d, q, e, r, g int32
	var s, t, u, v, w, x int32
	_ = s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83583
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83584
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83585
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83586
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83587
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83589
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83591
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 34)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83592
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn8845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, e, k, f, l, c, n, o, p, d, q, r int32
	var s, t, u, v, w int32
	_ = r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62860
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l2 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62861
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	e = Fn15667(m, l2, j, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62862
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn5742(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62863
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62864
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62865
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62867
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = Fn1572(m, d, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62868
	t = Fn1573(m, c)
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn9089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, e, k, f, l, c, n, o, p, d, q, r int32
	var s, t, u, v, w int32
	_ = r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 68018
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l2 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	e = Fn15667(m, l2, j, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68020
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn5742(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68021
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68022
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68023
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68025
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = Fn1572(m, d, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 68026
	t = Fn1573(m, c)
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn9296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, o, p, e, f, q, r, g, h, s int32
	var t, u, v, w int32
	var i int64
	_ = p
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 262757509234693
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = Fn22911(m, 82907304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61179
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn9291(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61180
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	f = *(*int32)(unsafe.Add(a, _consts[56]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = f | 1
	Fn9064(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = 0
	g = *(*int32)(unsafe.Add(a, _consts[57]))
	h = *(*int32)(unsafe.Add(a, _consts[58]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61181
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	Fn8663(m, c, d, e, g, h)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9599(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _ = i, s, u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 570642239848451
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132864
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132865
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132866
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132867
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132868
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132869
	s = Fn1586(m, d, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132870
	u = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 132871
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
}
func Fn9615(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = b
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	*(*int32)(unsafe.Add(a, _consts[61])) = b
	*(*int32)(unsafe.Add(a, _consts[62])) = b
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	*(*int32)(unsafe.Add(a, _consts[65])) = b
	*(*int32)(unsafe.Add(a, _consts[66])) = b
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	*(*int32)(unsafe.Add(a, _consts[68])) = b
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	*(*int32)(unsafe.Add(a, _consts[71])) = b
	*(*int32)(unsafe.Add(a, _consts[72])) = b
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int32)(unsafe.Add(a, _consts[77])) = b
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	*(*int32)(unsafe.Add(a, _consts[79])) = b
	*(*int32)(unsafe.Add(a, _consts[80])) = b
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	*(*int32)(unsafe.Add(a, _consts[82])) = b
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	*(*int32)(unsafe.Add(a, _consts[85])) = b
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	Fn25600(m, 82920784, 28)
	a = m.M
	return
}
func Fn10047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, d, j, k, l, n, e, o, c, p, q, r, s int32
	var f int64
	var t float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 797167404974084
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	d = Fn12180(m, float64(1.5))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185607
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+192))
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 185608
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185609
	t = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	c = Fn22911(m, 82942712)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185610
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185611
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	Fn13818(m, l2, e, c, float64(0), d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return
	}
a:
	return
b:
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
func Fn10111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, d, j, k, l, n, e, o, c, p, q, r, s int32
	var f int64
	var t float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 772033256357892
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	d = Fn12180(m, float64(1.5))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179754
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179755
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+192))
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 179756
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179757
	t = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	c = Fn22911(m, 82945808)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179758
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179759
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	Fn13818(m, l2, e, c, float64(0), d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return
	}
a:
	return
b:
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
func Fn10193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, e, k, l, f, n, c, o, p, d, q, r int32
	var s, t, u, v, w int32
	_ = r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69432
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69433
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[87]))
	e = Fn15667(m, l1, j, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69434
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = *(*int32)(unsafe.Add(a, _consts[88]))
	f = Fn15667(m, l1, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69435
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69436
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69437
	d = Fn1572(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69439
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	r = Fn1572(m, d, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69440
	t = Fn1573(m, c)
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn10419(m *base.Module, l0 int32) {
	a := m.M
	var d, k, b, l, e, c, n, o, p, q, r, s, f, g, h, t int32
	var j, u, i, v, w, x int32
	d = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 532021893922820
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == d {
		goto b
	}
	c = Fn3603(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 123872
	if c == 0 {
		f = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967267 < uint32(q+-1926) {
		f = c
		goto c
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123873
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn22911(m, 82957096)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123874
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn10415(m, h, f, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123876
	if g == i {
		goto b
	}
	Fn3599(m, g, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn10428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, b, j, e, k, l, c, n, o, f, p, g, q, r, s int32
	var h, t, u, v, w, x int32
	_ = q
	d = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 680717956677634
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158493
	e = Fn21045(m, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158494
	Fn21047(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158495
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158497
	f = Fn21045(m, l1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == f {
		goto c
	}
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158498
	q = Fn1586(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158499
	Fn21047(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158497
	h = Fn21045(m, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != e {
		g = h
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158500
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn10555(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, f, g, l, c, n, o, d, p, q, r int32
	var s, t, u, v, w, x int32
	_, _, _ = h, r, t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15773
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = Fn1568(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15774
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn1583(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15777
	d = Fn1572(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15778
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15779
	r = Fn1586(m, d, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15780
	t = Fn1572(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15781
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
}
func Fn10680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, b, o, p, q, r, c, f, g, d, e, s, t, h, i int32
	var u, j, k, v, w, x, y, z, A int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	if l3 < 1 {
		k = l2
		goto c
	}
	c = l2
	f = l3
d:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176683
	if l1 == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176684
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176686
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	s = Fn10681(m, e, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176688
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == h {
		goto a
	}
	i = Fn2906(m, c, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	j = f + s + -1
	if j != 0 {
		c = i
		f = j
		goto d
	}
	k = i
c:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn10707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, c, o, p, q, d, r, e int32
	var s, t, u, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158091
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Fn9676(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158092
	c = Fn22911(m, 82921800)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158093
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if p&1 != 0 {
		goto b
	}
	Fn9614(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158094
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn9642(m, c, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158095
	Fn9678(m, l0, l5)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, c, d, n, g, o, p, e, q, h, r, s, f int32
	var i, t, u, v, w, x int32
	_, _ = o, r
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 561867621662723
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = 0
	g = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130822
	if d == n {
		goto a
	}
	o = Fn4078(m, d, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130824
	if e == q {
		goto a
	}
	r = Fn4068(m, e, h, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130825
	if f == i {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130826
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn11760(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
c:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn11079(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _ = i, s, u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 456868556177411
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106374
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106375
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106376
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106377
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106378
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106379
	s = Fn1586(m, d, 45)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106380
	u = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 106381
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
}
func Fn11101(m *base.Module, l0 int32) float64 {
	a := m.M
	var k, l, b, n, d, o, p, q, f, g, e, r, h, i, c, s int32
	var j, t, u, v, w, x, y int32
	var z float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 102478
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if o&1 != 0 {
		goto c
	}
	Fn18259(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102480
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if d == q {
		goto b
	}
	e = Fn10748(m, d, g, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102482
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if e == h {
		goto b
	}
	c = Fn17681(m, e, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102484
	if c == j {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+132))
	z = m.T0[v].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return z
	}
a:
	return float64(0)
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
}
func Fn11102(m *base.Module, l0 int32) float64 {
	a := m.M
	var k, l, b, n, d, o, p, q, f, g, e, r, h, i, c, s int32
	var j, t, u, v, w, x, y int32
	var z float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 102485
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if o&1 != 0 {
		goto c
	}
	Fn18259(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102487
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if d == q {
		goto b
	}
	e = Fn10748(m, d, g, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102489
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if e == h {
		goto b
	}
	c = Fn17681(m, e, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102491
	if c == j {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+132))
	z = m.T0[v].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return z
	}
a:
	return float64(0)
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
}
func Fn11114(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, f, g, l, c, n, o, d, p, q, r int32
	var s, t, u, v, w, x int32
	_, _, _ = h, r, t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160824
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = Fn1568(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160825
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn1583(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160826
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160827
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160828
	d = Fn1572(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160829
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160830
	r = Fn1586(m, d, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160831
	t = Fn1572(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160832
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
}
func Fn11532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, p, q, r, s, e int32
	var f, t, u, v, w, x int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128345
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-6735) < 2 {
		c = l2
		goto b
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128346
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 == 460 {
		e = l3
		goto c
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128347
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128349
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto d
	}
	Fn10900(m, f, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128350
	u = Fn8460(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return u
	}
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, n, o, p, q, r, e int32
	var s, t, u, v, w, x, y, z int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128242
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-6021) < 8 {
		c = l2
		goto b
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 3960 {
		e = l3
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128245
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+164))
	m.T0[v].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128246
	x = Fn8460(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
}
func Fn11616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, n, o, p, q, r, e int32
	var s, t, u, v, w, x, y, z int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128248
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-6021) < 8 {
		c = l2
		goto b
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128249
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 460 {
		e = l3
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128251
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+204))
	m.T0[v].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128252
	x = Fn8460(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
}
func Fn11619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, n, o, p, q, r, e int32
	var s, t, u, v, w, x, y, z int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128261
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-6021) < 8 {
		c = l2
		goto b
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-5919) < 2 {
		e = l3
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128264
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+144))
	m.T0[v].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128265
	x = Fn8460(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
}
func Fn11622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, p, q, r, s, e int32
	var t, f, u, v, w, x, y, z int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128294
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-6021) < 8 {
		c = l2
		goto b
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1) < 2 {
		e = l3
		goto c
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
		goto d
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
	return 0
d:
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128297
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	x = Fn8460(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
}
func Fn11640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, n, o, p, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B, C int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127715
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-6021) < 8 {
		c = l2
		goto b
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127716
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = Fn25510(m, 82999752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l3 == 0 {
		e = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = Fn25509(m, n, p+q<<3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = l3
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127718
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+116))
	m.T0[y].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127719
	A = Fn8460(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
}
func Fn11797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, g, p, q, r, s, t, u, v, h, d, w int32
	var i, j, e, k, x, y, c, z, A int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l0 != l1 {
		goto d
	}
	c = 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = 0
	if l1 == f {
		c = f
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106158
	p = Fn1944(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn25522(m, 83028624)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if p != r {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106159
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-5069) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106160
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	j = l1
	e = h
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106162
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if e == 0 {
		goto c
	}
	x = Fn2978(m, e, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto b
	}
a:
	return 0
e:
	d = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106160
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto c
	}
	j = d
	e = i
	goto f
}
func Fn11856(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, f, j, c, k, d, l, n, o, p, q, e, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40877
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = f | 1
	Fn11853(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40878
	c = Fn22911(m, 83032928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40879
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83033184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn11857(m, d, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40881
	Fn11858(m, d, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		q = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return q
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40882
	e = Fn22911(m, 82572704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40883
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn1605(m, e, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40884
	Fn22925(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, b, j, h, k, f, d, l, n, o, p, q, r, e, s int32
	var g, t, u, v, w, x int32
	c = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l1 == c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13061
	h = Fn11935(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == -1 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13063
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	d = Fn3618(m, f, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13064
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967283 < uint32(p+-1559) {
		e = d
		goto b
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13065
	g = Fn22911(m, 82572704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13066
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn1605(m, g, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13067
	Fn22925(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn12185(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, e, o, p, f, q, r int32
	var s, t, u, v, w int32
	var x, y float64
	_ = r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52610
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	x = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52611
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52612
	l = *(*int32)(unsafe.Add(a, _consts[99]))
	d = Fn1572(m, c, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52614
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1982(m, d, x)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52616
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[100]))
	f = Fn1572(m, e, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52618
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	r = Fn1982(m, f, y)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, b, i, c, f, j, k, l, n, o, d, g, p, q, r int32
	var s, t, u, v int32
	_, _ = l, r
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110698487087106
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25775
	f = int32(uint32(l1)>>4) & 15
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= f {
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+f<<1))))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25776
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25777
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = Fn1586(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25778
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25779
	g = l1 & 15
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p <= g {
		goto c
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32((d+13)&-2+g<<1))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25780
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn1586(m, l0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
c:
	Fn22930(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn12255(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var p, q, b, f, g, h, i, c, d, e, r, j, k, s, t int32
	var l, u, v, n, o float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 446801152835586
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l0 == p {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= g {
		goto c
	}
	o = float64(0)
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return o
e:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 19
	i = -8
	l = float64(0)
	c = (l1 + h) & i
	d = (l0 + h) & i
	e = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104030
	u = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104031
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104032
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= e {
		goto e
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104029
	j = 8
	n = base.F64_add(l, base.F64_mul(u, v))
	k = e + 1
	if g != k {
		l = n
		c = c + j
		d = d + j
		e = k
		goto f
	}
	o = n
	goto d
b:
	return float64(0)
}
func Fn12431(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, o, p, e, q, r int32
	var s, t, u, v, w int32
	var x, y float64
	_, _, _ = k, o, r
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189211
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189212
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189213
	k = Fn1586(m, c, 40)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189214
	d = Fn1982(m, c, y)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189215
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189216
	o = Fn1586(m, d, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189217
	e = Fn1982(m, d, x)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189219
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = Fn1586(m, e, 41)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189220
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12546(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, e, j, k, l, n, o, p, q, f, r, s int32
	var t, u, v, w, x, y, z, A, c, B, C int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49828
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[102]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = e | 1
	Fn12547(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49829
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49830
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 2 {
		c = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49831
	f = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 124 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49832
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = base.B2i32(z == 95)
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return c
a:
	return 0
d:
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
func Fn12651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, d, h, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191676
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191677
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+212))
	m.T0[j].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191678
	c = Fn12648(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191680
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+148))
	m.T0[p].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191682
	if l1 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+216))
	m.T0[u].(func(*base.Module, int32))(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn12932(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, e, g, l, c, n, o, d, p, q, r int32
	var s, t, u, v, w, x int32
	_, _, _ = h, q, s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 164045
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f = Fn1568(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 164047
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	g = Fn3631(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 164048
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 164049
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 164050
	d = Fn1572(m, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 164051
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 164052
	q = Fn1586(m, d, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 164053
	s = Fn1572(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 164054
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return u
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12935(m *base.Module, l0 int32, l1 float32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, e, f, g, l, n, o, p, q, r int32
	var s, t, u int32
	var v, w, x int64
	h = 0
	i = m.G0
	b = i - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	base.MemoryFill(m, b+20, h, int32(44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25530
	c = Fn22911(m, 83097176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25532
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	n = Fn13412(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	w = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	x = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = v
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 64
	return c
}
func Fn13206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, e, f, k, l, c, d, n, o, p, q, g, r int32
	var s, t, u, v, w, x int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 107057
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	if f&e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = f | 1
	Fn13267(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107058
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107059
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107060
	if d < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= d {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	switch o + -1 {
	case 0:
		goto f
	case 1:
		g = l1
		goto d
	default:
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
a:
	return
c:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	goto g
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 107061
	p = Fn13252(m, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
	goto d
}
func Fn13580(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, o, p, e, q, r int32
	var s, t, u, v, w int32
	var x, y float64
	_, _, _ = k, o, r
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41806
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41807
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41808
	k = Fn1586(m, c, 91)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41809
	d = Fn1982(m, c, y)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41811
	o = Fn1586(m, d, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41812
	e = Fn1982(m, d, x)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = Fn1586(m, e, 93)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41815
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13597(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, o, p, e, q, r int32
	var s, t, u, v, w int32
	var x, y float64
	_, _, _ = k, o, r
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 95169
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95170
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95171
	k = Fn1586(m, c, 40)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95172
	d = Fn1982(m, c, y)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95173
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95174
	o = Fn1586(m, d, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95175
	e = Fn1982(m, d, x)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95177
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = Fn1586(m, e, 41)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, c, l, n, o, d, p, e, q, r, s, f, t int32
	var h, u, v, i, w, x int32
	var y, z float64
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 748453885902850
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174264
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	f = m.T0[s].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174267
	z = *(*float64)(unsafe.Add(a, uint32(f)+16))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == h {
		goto b
	}
	u = Fn13587(m, d, base.F64_add(y, float64(8)), z)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn13819(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, c, n, o, p, e, q, f, r, s int32
	var t int32
	var u, g float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	switch d + -45 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if d == 61 {
		goto f
	}
	if d == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186404
	u = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	k = Fn12180(m, u)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return e
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186409
	f = Fn22911(m, 82587408)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186411
	Fn22925(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = Fn12181(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186408
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186406
	c = Fn22911(m, 83045880)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186407
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = float64(1)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = float64(2)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = g
	e = c
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186405
	goto c
a:
	return 0
}
func Fn14167(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, e, c, l, n, o, p, q, f, r, g int32
	var s, t, u, v, w, x int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 685609924427777
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159633
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159635
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+116))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if k != p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159640
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		goto d
	}
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = Fn14168(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 159636
	g = Fn22911(m, 82587408)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159638
	Fn22925(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14332(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, c, k, l, n, o, p, q, r, s, t int32
	var u, f, v, w, x, y, d, z, A int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == g {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109051
	e = Fn2179(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109053
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	c = Fn2187(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109054
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109055
	l = *(*int32)(unsafe.Add(a, _consts[106]))
	n = Fn1714(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109056
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	q = Fn1714(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109057
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	t = Fn1714(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	f = 89442128
h:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	d = v
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[105]))
	d = y
	goto b
a:
	return 0
e:
	x = *(*int32)(unsafe.Add(a, _consts[109]))
	d = x
	goto b
f:
	w = *(*int32)(unsafe.Add(a, _consts[110]))
	d = w
	goto b
g:
	f = 89442124
	goto h
}
func Fn14430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, o, e, p, q, c, d, f, g, r, h int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 108625
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108626
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+184))
	e = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108627
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn14428(m, l0, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108628
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108629
	Fn14431(m, l0, l1, f, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108630
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn14432(m, l0, l1, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, d, h, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v int32
	var w, x, y, z float64
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108988
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = Fn22911(m, 83101624)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108990
	w = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	x = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	z = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn13485(m, d, base.F64_sub(w, x), base.F64_sub(y, z))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108992
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l2 == 0 {
		goto b
	}
	j = Fn3413(m, l2, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108993
	c = Fn22911(m, 83139064)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[112]))
		o = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(o)
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[113]))
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = *(*int32)(unsafe.Add(a, _consts[4]))
		t = base.I32_div_s(c-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
}
func Fn14485(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, p, g, h, e, d, q, i, r, s int32
	var t, u, v, f, w, x, y, z int32
	_, _ = j, w
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120569
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120570
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120571
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn3412(m, c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g+-1 < 0 {
		goto d
	}
	h = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120572
	e = h + -1
	d = Fn3618(m, l0, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = 0
	if d == i {
		f = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-4653) < 2 {
		f = d
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120575
	if c == 0 {
		goto b
	}
	w = Fn3413(m, c, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < e {
		h = e
		goto e
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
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
}
func Fn14569(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, d, n, o, f, p, e, q, r, s int32
	var t, g, u, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40829
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, _consts[114]))
	c = Fn14571(m, l0, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40830
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, _consts[115]))
	if n != o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40831
	f = *(*int32)(unsafe.Add(a, _consts[116]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = f | 1
	Fn14534(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40832
	e = Fn22911(m, 83151736)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40833
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn14533(m, e, d, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = e
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return g
a:
	return 0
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40834
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	s = Fn14535(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto e
}
func Fn14599(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, e, d, n, o, p, f, q, g, r, s int32
	var h, t, u, v, w, x, y int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26406
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83154896)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26408
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	d = Fn1724(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26409
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26410
	o = Fn1728(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26411
	f = Fn22911(m, 82576512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26412
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn1728(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26413
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1710(m, f, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = f
c:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return c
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
}
func Fn14671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, l, b, n, e, c, j, f, o, p, q, g, r, d, s, k int32
	var t, u, v, w, x, h, y int32
	_ = p
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 440715184177154
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto c
	}
	c = e
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l1 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102613
	f = Fn22911(m, 83167672)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102614
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = Fn3413(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102612
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g != 0 {
		c = g
		goto d
	}
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102615
	d = Fn3618(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102616
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = 0
	if d == k {
		h = k
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-7061) {
		h = d
		goto b
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return h
a:
	return 0
}
func Fn14715(m *base.Module) {
	a := m.M
	var p, q, b, r, d, s, t, u, c, v, h, w, x, y, z, A int32
	var B, C, i, e, D, f, g, j, k, l, E, n, o, F, G, H int32
	var I int32
	_ = H
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 124924
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	d = Fn22911(m, 82648584)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 124925
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	t = Fn25510(m, 82575928)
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
	h = 16
	w = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b+h))) = w
	x = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	y = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = C - h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if i < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (c + 15) & -4
	g = D
	j = i
c:
	k = 4
	l = g + k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	n = j + -1
	if n != 0 {
		f = f + k
		g = l
		j = n
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 124926
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	o = Fn3469(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 124927
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	Fn3470(m, d, o)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = 0
		*(*int32)(unsafe.Add(a, _consts[123])) = d
		I = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn14759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, d, q, f, e, g, h, i, r, s int32
	var t, j, u, v int32
	_, _ = k, s
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 131060
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131061
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3419(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131062
	d = Fn2190(m, l1, 44, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131063
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f < 1 {
		goto b
	}
	e = (d + 15) & -4
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131064
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131065
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn14758(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131067
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == 0 {
		goto c
	}
	s = Fn3482(m, c, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = g + -1
	if j != 0 {
		e = e + 4
		g = j
		goto d
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return c
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn14931(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, l, b, n, c, o, p, q, e, d, r, s, t, u, h, v int32
	var i, j, w, f, x, y, k, z, A int32
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 562838284271618
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l0 == g {
		goto b
	}
	c = Fn3477(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131047
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131048
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(p < q) == 0 {
		k = 0
		goto c
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131049
	d = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131052
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1) < 2 {
		i = d
		goto e
	}
	h = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
e:
	j = Fn1709(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131053
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if j < e {
		goto f
	}
	f = j
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131048
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x < y {
		e = f
		goto d
	}
	k = f
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return k
b:
	Fn22909(m)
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
	f = e
	goto g
}
func Fn15120(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var i, j, b, k, e, c, l, n, o, p, q, d, f, g, r, s int32
	var h, t, u int32
	var v float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*float64)(unsafe.Add(a, uint32(l0)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
b:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90412
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = Fn22907(m, 82492296, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	if e < 1 {
		goto a
	}
	d = 0
	f = (c + 15) & -4
	g = (l2 + 19) & -8
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90413
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r <= d {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90414
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= d {
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(f))) = base.F32_demote_f64(v)
	h = d + 1
	if e != h {
		d = h
		f = f + 4
		g = g + 8
		goto e
	}
	goto a
c:
	return
}
func Fn15331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, f, o, p, q, d, r, s, g, t int32
	var e, u, v, h, w int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26298
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 82574504)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26299
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1648(m, c, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26300
	f = Fn15332(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26301
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = Fn15333(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		h = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26302
	d = Fn22911(m, 82574504)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26303
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1648(m, d, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26304
	g = Fn15332(m, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26305
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	e = Fn22911(m, 83189096)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26306
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn15334(m, e, g, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = e
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return h
a:
	return 0
}
func Fn15582(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, d, p, q, r, s, e, t int32
	var u, v, w, f, x, y, z, A, g, B, C int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 347870876139521
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[124]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn1955(m, c, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80997
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[125]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = Fn1955(m, d, p, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80999
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[126]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = Fn1955(m, e, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81001
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[127]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = Fn1955(m, f, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	g = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return g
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
c:
	g = 1
	goto d
a:
	return 0
}
func Fn15674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, c, n, o, p, d, q, e, r, g int32
	var s, t, u, v, w, x int32
	_ = s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80412
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80413
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[128]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80414
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80415
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80416
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80420
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 39)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80421
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, e, j, k, l, c, n, o, p, q, r, d, s int32
	var f, t, u, v, w, x, y, z, A int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 176878
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = Fn12900(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176879
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = Fn25510(m, 82583304)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn22907(m, k, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176880
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn12483(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176882
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d != 0 {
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
	u = Fn12499(m, d, e, f, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
}
func Fn15916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, b, k, l, n, o, p, q, c, r, s, t, u, v, d int32
	var f, w, x, g, y, h, i, z int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186954
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == e {
		c = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if 4294967293 < uint32(o+-6797) {
		c = l1
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186955
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 == 0 {
		d = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-6797) {
		d = l2
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186956
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186958
	if d == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.G0 = b + 32
	h = g + (w - f - y)
	if h != 0 {
		goto e
	}
	i = f - g
f:
	return i
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = h
	goto f
}
func Fn15955(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, e, f, n, c, h, o, p, q, i, r, d, s int32
	var t, u, v, w, x, y, z, A, g, B, C int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 578837037449217
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == j {
		goto b
	}
	f = Fn15759(m, e, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134772
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134774
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1) < 2 {
		d = c
		goto d
	}
	i = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	d = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134775
	s = *(*int32)(unsafe.Add(a, _consts[130]))
	t = Fn1952(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134776
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	w = Fn1952(m, d, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134777
	y = *(*int32)(unsafe.Add(a, _consts[132]))
	z = Fn2169(m, d, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = base.B2i32(z != 0)
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return g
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
}
func Fn16003(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, e, f, n, c, o, p, q, h, r, d, i, s int32
	var t, u, v, w, x, y, z, A, g, B, C int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 556679301169153
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == j {
		goto b
	}
	f = Fn15759(m, e, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129613
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1) < 2 {
		d = c
		goto d
	}
	h = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129616
	i = 1
	s = *(*int32)(unsafe.Add(a, _consts[133]))
	t = Fn1714(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129617
	v = *(*int32)(unsafe.Add(a, _consts[134]))
	w = Fn1714(m, d, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129618
	y = *(*int32)(unsafe.Add(a, _consts[135]))
	z = Fn1714(m, d, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = base.B2i32(z != 0)
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return g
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
}
func Fn16042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, h, b, i, c, j, k, l, d, n, o, p, q, g, r, e int32
	var s, t, u, v, w, x, y int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 524162103771138
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l3 == f {
		goto b
	}
	c = Fn3477(m, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122042
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122043
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(k < l) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122044
	d = Fn3478(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122046
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-4977) < 2 {
		e = d
		goto e
	}
	g = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	e = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122047
	s = Fn5576(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122048
	Fn16043(m, l0, l1, l2, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122043
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v < w {
		goto d
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn16059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, k, c, l, n, o, d, p, g, q, r, s int32
	var t, u, f, v, w, x, y, z, A int32
	_ = v
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181194
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = Fn16057(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181196
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181197
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181198
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(n < o) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181199
	d = Fn3478(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181201
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = 0
	if d == g {
		f = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-7109) < 2 {
		f = d
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
c:
	v = Fn16082(m, l0, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181198
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x < y {
		goto e
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, n, b, o, e, p, c, f, g, h, d, i, j, q, r, s int32
	var t int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 778845074489348
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = *(*int32)(unsafe.Add(a, _consts[136]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = e | 1
	Fn16080(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181340
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181341
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181342
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181343
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	q = Fn16134(m, l0, g, f, j, i, l2, l3, l4, l5, l6)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return q
	}
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l int32
	var n, o, p, q, r, e, s, t, f, u float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181669
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, _consts[136]))
	if c&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = c | 1
	Fn16080(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181670
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	n = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(base.F64_sub(n, o), float64(0)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181672
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	p = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	q = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(base.F64_sub(p, q), float64(0)) != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(r, e) == 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_lt(e, s) == 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	f = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_lt(t, f) == 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	if base.F64_lt(f, u) != 0 {
		d = 1
		goto e
	}
a:
	d = 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return d
b:
	return 0
c:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16226(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var e, k, b, l, c, n, f, o, g, p, d, h, i, j, q, r int32
	var s, t float64
	e = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 788848053321729
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 788843758354433
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183669
	f = Fn22907(m, 82492040, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183670
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == 0 {
		goto a
	}
	d = f
	h = 24
	i = 8
d:
	j = (d + 19) & -8
	s = *(*float64)(unsafe.Add(a, uint32(l1+i)))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_sub(s, l2)
	t = *(*float64)(unsafe.Add(a, uint32(l1+h)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_add(l2, t)
	m.G0 = b + 48
	return d
a:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183671
	g = Fn22907(m, 82492040, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183672
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if l1 == 0 {
		goto a
	}
	d = g
	h = 32
	i = 16
	goto d
b:
	return 0
}
func Fn16296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, c, k, d, l, e, n, o, g, p, f, q, r int32
	var s, t int32
	var u float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 179054
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn16297(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179055
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn16298(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179056
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn22911(m, 83110224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179057
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn13628(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179058
	g = Fn13630(m, e, c, c, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 179059
	f = Fn12181(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179060
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 179061
	if l1 == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179062
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn16096(m, l1, g, u)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16553(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, f, g, l, c, n, o, d, p, q, r int32
	var s, t, u, v, w, x int32
	_, _, _ = h, r, t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 132788
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = Fn1568(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132789
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn1583(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132790
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132792
	d = Fn1572(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132793
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132794
	r = Fn1586(m, d, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132795
	t = Fn1572(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 132796
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
}
func Fn16842(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, c, s, g, t, u, v, w, x, y, z int32
	var A, B, C, h, d, D, e, f, i, j, k, E, l, F, G, H int32
	_ = n
	n = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 59593
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn25510(m, 82575928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 9)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 16
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b+g))) = t
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = w
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = x
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = C - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = D
	i = h
c:
	j = 4
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	l = i + -1
	if l != 0 {
		e = e + j
		f = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 59594
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	F = Fn3469(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, _consts[144])) = F
		H = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn16848(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, c, s, g, t, u, v, w, x, y, z int32
	var A, B, C, h, d, D, e, f, i, j, k, E, l, F, G, H int32
	_ = n
	n = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 59720
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn25510(m, 82575928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 9)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 16
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b+g))) = t
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = w
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = x
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = C - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = D
	i = h
c:
	j = 4
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	l = i + -1
	if l != 0 {
		e = e + j
		f = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 59721
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	F = Fn3469(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, _consts[145])) = F
		H = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn16854(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, c, s, g, t, u, v, w, x, y, z int32
	var A, B, C, h, d, D, e, f, i, j, k, E, l, F, G, H int32
	_ = n
	n = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 59745
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn25510(m, 82575928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 9)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 16
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b+g))) = t
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = w
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = x
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = C - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = D
	i = h
c:
	j = 4
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	l = i + -1
	if l != 0 {
		e = e + j
		f = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 59746
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	F = Fn3469(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, _consts[146])) = F
		H = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn16860(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, c, s, g, t, u, v, w, x, y, z int32
	var A, B, C, h, d, D, e, f, i, j, k, E, l, F, G, H int32
	_ = n
	n = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 59765
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn25510(m, 82575928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 9)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 16
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b+g))) = t
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = w
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = x
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = C - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = D
	i = h
c:
	j = 4
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	l = i + -1
	if l != 0 {
		e = e + j
		f = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 59766
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	F = Fn3469(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, _consts[147])) = F
		H = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn17009(m *base.Module, l0 int32) float64 {
	a := m.M
	var s, t, b, u, i, e, v, j, f, w, k, x, y, l, g, h int32
	var z, n, A, B int32
	var c, d, o, p, q, r float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 637562125287426
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn17008(m, l0, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148446
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == 0 {
		goto b
	}
	f = Fn16958(m, e, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148447
	if f == k {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148448
	x = Fn17013(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		r = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148450
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn17014(m, g, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148451
	if h == n {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(h)+16))
	if base.F64_ne(c, c) != 0 {
		p = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	q = d
f:
	r = q
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return r
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = p
	goto f
c:
	if base.F64_ge(c, d) != 0 {
		goto g
	}
	o = d
h:
	p = o
	goto d
g:
	o = c
	goto h
}
func Fn17024(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, c, o, d, p, q, f, r, s, t, g int32
	var e, u, v, h, w, x, y, z, A, B, C int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148331
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = Fn25510(m, 83196568)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn22907(m, l, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148333
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn16991(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(f)
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148335
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == f {
		goto b
	}
	u = Fn16991(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148336
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	z = Fn15558(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return z
	}
a:
	return 0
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
func Fn17025(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, c, o, d, p, q, f, r, s, t, g int32
	var e, u, v, h, w, x, y, z, A, B, C int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148337
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = Fn25510(m, 83196568)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn22907(m, l, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148339
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn16991(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(f)
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148341
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == f {
		goto b
	}
	u = Fn16991(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	z = Fn15556(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return z
	}
a:
	return 0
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
func Fn17039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, d, e, g, r, h, f, s, i, j, t, c, k int32
	var l, u, v, w, x int32
	var n int64
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 641479135461382
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == o {
		goto a
	}
	g = Fn16546(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149358
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	s = 0
	i = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if f == s {
		goto a
	}
	j = Fn16552(m, f, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149359
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149361
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if d == 0 {
		goto a
	}
	u = Fn17997(m, d, g, i, j, l, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 48
	return u
a:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn17082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, b, l, d, n, o, c, p, h, q, r, i, e, f, s int32
	var t, u, v, w, j, x, y int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 640864955138050
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	n = Fn16417(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149215
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == p {
		goto b
	}
	q = Fn16969(m, c, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149217
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto b
	}
	f = Fn16975(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149219
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	t = Fn15501(m, f, base.F64_mul(base.F64_convert_i32_u(q), float64(5)))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = t
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return j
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
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149221
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	v = Fn17030(m, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
	goto d
}
func Fn17141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, d, e, g, r, h, f, s, i, j, t, c, k int32
	var l, u, v, w, x int32
	var n int64
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 639228572598278
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == o {
		goto a
	}
	g = Fn16546(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148834
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	s = 0
	i = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if f == s {
		goto a
	}
	j = Fn16552(m, f, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148835
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148837
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if d == 0 {
		goto a
	}
	u = Fn17997(m, d, g, i, j, l, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 48
	return u
a:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn17163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, d, e, g, r, h, f, s, i, j, t, c, k int32
	var l, u, v, w, x int32
	var n int64
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 640276544618502
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == o {
		goto a
	}
	g = Fn16546(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149078
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	s = 0
	i = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if f == s {
		goto a
	}
	j = Fn16552(m, f, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149079
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149081
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if d == 0 {
		goto a
	}
	u = Fn17997(m, d, g, i, j, l, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 48
	return u
a:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn17225(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, d, e, f, o, g, h, p, q, r int32
	var s, t int32
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151245
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 82840616)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151246
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 649613803520001
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == n {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151248
	h = f
d:
	p = Fn1709(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151249
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn7802(m, c, p, 1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 48
		return c
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151248
	g = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == o {
		goto b
	}
	h = g
	goto d
}
func Fn17375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, c, k, l, d, n, o, p, f, q, r, e, s int32
	var g, t, u, v, w int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151613
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn17373(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151614
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151615
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= 1 {
		goto c
	}
	d = (c + 15) & -4
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151616
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	f = n - p
	if 2147483646 < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151617
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151618
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = Fn7812(m, l1, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	g = 0
	Fn7885(m, e, g, f, g, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	return
c:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn17432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, c, k, l, n, d, o, p, q, r, g, s, e int32
	var t, u, h, v, w int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 584618063429634
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == f {
		goto b
	}
	c = Fn3477(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136118
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136119
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l < n {
		goto d
	}
	h = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	h = e
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136120
	d = Fn3478(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136121
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136123
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-6457) < 4294967248 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136123
	e = d
h:
	t = Fn16939(m, e, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	goto f
g:
	g = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136123
	if g == 0 {
		goto b
	}
	e = g
	goto h
}
func Fn17444(m *base.Module, l0 int32) float64 {
	a := m.M
	var n, o, b, h, p, d, e, q, r, c, s, t, u, v, i, w int32
	var j, f, g, x, y, k, z int32
	var A, l float64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto c
	}
	k = h
	l = float64(0)
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return l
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130233
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	e = Fn17438(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130235
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = Fn3618(m, e, r+-1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-6455) {
		j = c
		goto e
	}
	i = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	j = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130238
	f = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130240
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	A = Fn15477(m, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = y
		l = A
		goto d
	}
b:
	return float64(0)
}
func Fn17467(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, b, o, e, c, p, q, r, f, d, s, t, u, v, i int32
	var w, j, k, g, x, y, l, z, A int32
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 875215550676994
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto a
	}
	c = Fn3477(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203778
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203779
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q < r {
		goto c
	}
	l = -2147483648
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return l
a:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	f = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203780
	d = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203782
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-8209) {
		j = d
		goto f
	}
	i = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	j = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203779
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if f < k {
		goto g
	}
	g = f
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x < y {
		f = g
		goto e
	}
	l = g
	goto d
g:
	g = k
	goto h
}
func Fn17500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, b, i, j, k, l, c, n, o, p, q, r, s, t, d int32
	var e, u, f, v, w, x int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 156124
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l4 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156125
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+172))
	c = m.T0[l].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l5 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156126
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l5)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+68))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156127
	e = Fn12457(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156128
	Fn17501(m, l0, l1, l1, l2, l3, l4, e, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	d = t
	goto d
}
func Fn18010(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, l, c, d, n, o, p, e, q, r int32
	var s, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 46224
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[150]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = g | 1
	Fn18217(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46225
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46226
	if d < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= d {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return o
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46227
	e = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = *(*int32)(unsafe.Add(a, _consts[151]))
	Fn1605(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46229
	Fn22925(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, c, n, d, e, o, p, q, r, s int32
	var t, u, v, w, x, f, y, z int32
	_ = r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 71685
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 71686
d:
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if l&-2 != 1446 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 71687
	e = Fn5507(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 71688
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = Fn5540(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 71689
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn18022(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 71690
	t = Fn8460(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return f
e:
	c = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 71686
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto d
	}
	d = c
	goto f
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 71691
	v = *(*int32)(unsafe.Add(a, _consts[153]))
	w = Fn8458(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto g
}
func Fn18261(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _ = i, s, u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 199136158679043
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46366
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46367
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46368
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46369
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46370
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46371
	s = Fn1586(m, d, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46372
	u = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 46373
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
}
func Fn18276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, g, n, o, p, h, q, r, s, t, c, e, u int32
	var f, i, v, w, d, x, y int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l0 != l1 {
		goto d
	}
	d = 1
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 0
	if l1 == g {
		d = g
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = o + p<<3
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(q+-3663) < 4294967294 {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46235
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if 4294967293 < uint32(r+-3663) {
		c = l1
		goto e
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	c = s
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46236
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = base.B2i32(e == u)
	goto a
c:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46237
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46239
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if f == 0 {
		goto b
	}
	v = Fn1714(m, f, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	d = v
	goto a
}
func Fn18320(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _ = i, s, u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 185997853720579
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43307
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43308
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43310
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43311
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43312
	s = Fn1586(m, d, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43313
	u = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43314
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
}
func Fn18557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, d, r, f, e, s, g, h, t int32
	var i, u, j, v, w, x, y int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 379237022302211
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == k {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+152))
	d = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88299
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	e = Fn18556(m, b, f, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88300
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn18556(m, b, g, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88302
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	i = Fn13584(m, e, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88304
	if d == j {
		goto b
	}
	v = Fn13584(m, d, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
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
a:
	return 0
}
func Fn18558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var f, g, b, e, h, i, j, k, c, l, n, o, p int32
	var q, r, s, t, d float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = *(*int32)(unsafe.Add(a, _consts[154]))
	if l3 == h {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[41]))
	if l3 != i {
		goto e
	}
	d = float64(0)
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return d
a:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 88293
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88294
	if l1 == 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	d = base.F64_mul(base.F64_sub(s, t), float64(0.5))
	goto c
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, _consts[155]))
	if l3 != k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88288
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88289
	if l1 == 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	d = base.F64_sub(q, r)
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88290
	c = Fn22911(m, 82587408)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88291
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88292
	Fn22925(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn18750(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, f, o, p, g, q, r, s, t, u, v int32
	var w, x, y int32
	var z, A, h, d, i, e float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188748
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn22911(m, 83325544)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188749
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188750
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188751
	z = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = A
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = z
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = base.F64_add(base.F64_add(l2, float64(-1.5707963267948966)), float64(1.5707963267948966))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = base.F64_div(base.F64_mul(h, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(d)), float64(0.05)) == g {
		goto d
	}
	e = float64(0)
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
d:
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), d)), float64(0.05)) != 0 {
		e = float64(1.5707963267948966)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), d)), float64(0.05)) != 0 {
		e = float64(3.141592653589793)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), d)), float64(0.05)) != 0 {
		e = float64(4.71238898038469)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), d)), float64(0.05)) != 0 {
		goto e
	}
	i = h
f:
	e = i
	goto a
e:
	i = float64(0)
	goto f
}
func Fn18951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, d, e, o, p, q, r, s, f, c, t int32
	var h, u, v, w, x, y, g, z, A int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 171855
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171856
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = Fn5813(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171858
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn17706(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	p = Fn17598(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171862
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = Fn4163(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	if c == h {
		g = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-6077) < 58 {
		g = c
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171861
	r = Fn5813(m, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = r
		goto e
	}
a:
	return 0
}
func Fn19231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, c, l, n, o, d, p, q, r, h, s, e, t int32
	var f, u, v, i, w, x int32
	_ = q
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52182
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52183
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52184
	o = *(*int32)(unsafe.Add(a, _consts[156]))
	d = Fn1572(m, c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52186
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = Fn1572(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52187
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52188
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	e = Fn19209(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52189
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn22911(m, 82574504)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52190
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1648(m, f, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = f
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return i
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, b, i, g, j, c, k, l, n, o, d, p, q, e, r int32
	var s, t, u, v, w, x int32
	_, _, _ = n, s, u
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15403
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15404
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	g = Fn1945(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15405
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15407
	n = Fn1586(m, c, 91)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15408
	d = Fn1572(m, c, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15410
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[157]))
	e = Fn1572(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15412
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = Fn1572(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15413
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn19306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, f, c, p, q, e, r, s, t, u, g int32
	var v, h, i, w, x int32
	var j int64
	_, _ = k, t
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 42739219562500
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 83347544)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9952
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9953
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9954
	e = Fn1572(m, c, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9956
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	t = Fn1572(m, e, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9957
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9958
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn19199(m, d, g, i, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return d
}
func Fn19380(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, b, k, e, c, l, n, o, f, g, p, q, r, s, i int32
	var d, t, u, v, w, x, y int32
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80990198300674
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18858
	l = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if l&1 != 0 {
		goto c
	}
	Fn19364(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18860
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == o {
		goto b
	}
	g = Fn5061(m, f, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18862
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn1709(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18864
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == i {
		goto b
	}
	d = Fn5015(m, g, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18865
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18866
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	v = Fn5023(m, d, u, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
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
a:
	return 0
}
func Fn19977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, c, q, r, s, t, e, u, f int32
	var g, v, d, w, x, h, y, z, A, B int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13867
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l4 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13868
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	c = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l4, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13871
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-1777) {
		f = c
		goto c
	}
	e = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = e
c:
	g = Fn19924(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = Fn19978(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13873
	x = *(*int32)(unsafe.Add(a, _consts[112]))
	h = x
e:
	y = Fn19912(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return y
b:
	Fn22909(m)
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = d
	goto e
}
func Fn20113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, c, o, p, q, r, e, s, f int32
	var t, u, v, w, d, x, y, z int32
	_ = v
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14432
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l4 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14433
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l4, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14436
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967293 < uint32(r+-1777) {
		f = c
		goto c
	}
	e = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = e
c:
	t = Fn20092(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14437
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	d = Fn22911(m, 83387520)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t ^ 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return d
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
	return 0
}
func Fn20320(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, o, d, p, q, g, e, r, s int32
	var t, u, v, f, w, x, y, z int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, _consts[160]))
	if k != l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48388
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = Fn1709(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 2 {
		g = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48390
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn1702(m, d, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48392
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = Fn1702(m, e, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48393
	t = Fn20322(m, r, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48394
	f = Fn22911(m, 82587408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48395
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48396
	Fn22925(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20326(m *base.Module) {
	a := m.M
	var k, l, b, n, e, o, p, q, f, c, r, d, s, g, t, u int32
	var h, i, j, v, w, x, y int32
	_, _ = k, x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 58422
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = e | 1
	Fn20326(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58423
	p = *(*int32)(unsafe.Add(a, _consts[162]))
	q = *(*int32)(unsafe.Add(a, _consts[163]))
	f = 0
	c = Fn5117(m, p, q, 1, 2, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58424
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn5127(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58425
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn5133(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58426
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = *(*int32)(unsafe.Add(a, _consts[164]))
	h = 0
	i = -1
	j = Fn5102(m, u, h, g, h, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn5103(m, c, d)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		*(*int32)(unsafe.Add(a, _consts[165])) = j
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20603(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var h, j, b, k, f, c, l, n, o, d, p, q, r, s, i, t int32
	var e, u, v, g, w, x int32
	var y, z float64
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 441282119860226
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == h {
		goto a
	}
	c = Fn3477(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102745
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102746
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(n < o) == 0 {
		g = 0
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102747
	d = Fn3478(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102749
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-6627) {
		e = d
		goto e
	}
	i = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	e = i
e:
	y = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_gt(l1, y) == 0 {
		goto f
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_lt(l1, z) != 0 {
		g = e
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102746
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u < v {
		goto d
	}
	g = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return g
a:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn20633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, i, j, k, l, n, o, p, q, c, r, e int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77165
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = Fn20661(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn9042(m, l0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77167
	p = Fn25510(m, 82575928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = (c + 15) & -4
	s = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[3]))
		B = *(*int32)(unsafe.Add(a, _consts[4]))
		C = base.I32_div_s(l0-B, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20878(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var h, i, b, j, c, k, d, l, e, n, o, p, q, r, s, t int32
	var u, v, f, w, g, x float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 775550834573313
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	u = Fn20569(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180574
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	v = Fn20568(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = base.F64_sub(u, v)
	if base.F64_eq(f, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180576
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = Fn20568(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = base.F64_div(base.F64_mul(base.F64_sub(l2, w), base.F64_add(base.F64_convert_i32_s(o), float64(-16))), f)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	x = Fn20863(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.G0 = b + 32
	return base.F64_sub(base.F64_add(base.F64_add(x, base.F64_convert_i32_s(s)), float64(-8)), g)
b:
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
	return float64(0)
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = base.F64_mul(base.F64_add(base.F64_convert_i32_s(p), float64(-16)), float64(0.5))
	goto d
}
func Fn20938(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, l, b, n, d, c, o, p, q, r, s, g, h, t, i, e int32
	var j, k, u, v, w int32
	var x float64
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 772527177596930
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	c = Fn3618(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179869
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179870
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
c:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if base.B2i32(uint32(s+-6721) < 2) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179870
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	e = g
	j = c
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179872
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if e == 0 {
		goto b
	}
	x = Fn20590(m, e, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return x
d:
	h = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179870
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if h == 0 {
		goto b
	}
	e = i
	j = h
	goto e
}
func Fn20975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, c, l, n, o, e, p, q, r int32
	var s, t, u, v int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, _consts[167]))
	if d == i {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	if d != k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190558
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190559
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = 112
e:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3+e)))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190563
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = 108
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190560
	c = Fn22911(m, 82587408)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190561
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190562
	Fn22925(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn21107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, c, o, p, q, r, s, t, u int32
	var v, f, g, w, x, d, y, z int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 29178
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l3 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29179
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	j = Fn1709(m, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l2-l1 != j {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29180
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	l = Fn1709(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 1 {
		d = 1
		goto b
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29181
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29182
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+104))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, l1+c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29183
	u = Fn1702(m, l3, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if s != u {
		d = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29180
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = 1
	g = c + f
	w = Fn1709(m, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g < w {
		c = g
		goto d
	}
	d = f
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return d
c:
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
	return 0
}
func Fn21340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, c, j, k, e, l, n, d, o, p, q, r, s int32
	var f, t, u, v, w int32
	_, _ = p, r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 42496
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42497
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42498
	e = Fn1572(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[169]))
	d = Fn1572(m, e, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42501
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42502
	p = Fn1626(m, d, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42503
	r = Fn1586(m, d, 41)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42505
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1605(m, l0, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, n, c, g, o, p, q, r, s, d int32
	var h, t, u, v, w, x, y, z int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56516
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[170]))
	if f&e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = f | 1
	Fn21513(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56517
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56518
	g = int32(uint32(l1)>>4) & 15
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= g {
		goto c
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(c+g)+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56519
	q = Fn21517(m, l0, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56520
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56521
	h = l1 & 15
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t <= h {
		goto c
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(d+h)+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56522
	v = Fn21517(m, q, u)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return v
	}
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn21591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, b, t, c, u, d, v, e, w, f, x, g, y, z, A int32
	var B int32
	var h, i, j, k, l, n, o, p, q float32
	_, _ = r, z
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 403933084254209
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	h = float32(1)
	i = base.F32_div(base.F32_convert_i32_u(l1&255), float32(255))
	if base.F32_gt(i, h) != 0 {
		goto c
	}
	j = i
d:
	d = Fn21524(m, c, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94050
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn21517(m, d, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94052
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = float32(1)
	l = base.F32_div(base.F32_convert_i32_u(l2&255), float32(255))
	if base.F32_gt(l, k) != 0 {
		goto e
	}
	n = l
f:
	f = Fn21524(m, e, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94054
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn21517(m, f, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94056
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	o = float32(1)
	p = base.F32_div(base.F32_convert_i32_u(l3&255), float32(255))
	if base.F32_gt(p, o) != 0 {
		goto g
	}
	q = p
h:
	z = Fn21524(m, g, q)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
c:
	j = h
	goto d
e:
	n = k
	goto f
g:
	q = o
	goto h
}
func Fn21861(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, l, d, n, o, p, q, r int32
	var s, t int32
	var u, v, w float32
	_, _ = g, s
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199682
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[172]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = f | 1
	Fn21856(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199683
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199684
	if l2 < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= l2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l2<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199685
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	u = Fn21867(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199686
	o = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if o&1 != 0 {
		goto e
	}
	Fn22774(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199687
	if d != 0 {
		goto f
	}
d:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float32(0)
f:
	s = 0
	v = *(*float32)(unsafe.Add(a, _consts[175]))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	w = *(*float32)(unsafe.Add(a, uint32(d)+52))
	m.G0 = b + 32
	return base.F32_mul(w, base.F32_mul(u, v))
b:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22008(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, l, d, n, o, p, q, r int32
	var s, t int32
	var u, v, w float32
	_, _ = g, s
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199655
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[172]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = f | 1
	Fn21856(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199656
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199657
	if l2 < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= l2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l2<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	u = Fn21867(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199659
	o = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if o&1 != 0 {
		goto e
	}
	Fn22774(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199660
	if d != 0 {
		goto f
	}
d:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float32(0)
f:
	s = 0
	v = *(*float32)(unsafe.Add(a, _consts[175]))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	w = *(*float32)(unsafe.Add(a, uint32(d)+60))
	m.G0 = b + 32
	return base.F32_mul(w, base.F32_mul(u, v))
b:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, j, k, b, l, e, f, n, c, o, p, g, q, r, s int32
	var d, t, u, v, w int32
	_ = j
	h = l1
	i = l4
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207295
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[176]))
	if f&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = f | 1
	Fn22200(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207297
	c = Fn22911(m, 82645600)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207298
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207299
	d = Fn22911(m, 82590736)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207300
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1721(m, d, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207301
	Fn22201(m, l0, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, e, l, d, n, o, p, f, q, r, s int32
	var t int32
	var u, v, w float32
	var g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208425
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208426
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn22239(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208427
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	u = *(*float32)(unsafe.Add(a, uint32(c)+40))
	v = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	*(*float32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208428
	e = Fn22911(m, 83503736)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208430
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	f = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208431
	w = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	g = base.F64_promote_f32(base.F32_div(w, u))
	Fn22610(m, e, f, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return e
b:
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
	return 0
}
func Fn22328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, t int32
	var h, u, v, w, x, y, z int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 851442906693636
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, _consts[177]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198243
	c = Fn22911(m, 83486848)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198244
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198245
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198246
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = Fn22527(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198247
	g = 0
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+49)))
	Fn22530(m, d, l0, f, g, g, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198248
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(u)
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
}
func Fn22503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, g, l, c, n, o, e, p, d, q, h, r, s int32
	var t, u, v, f, w, x, y, z, A, B, C int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 199318
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = *(*int32)(unsafe.Add(a, _consts[177]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = g | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199319
	c = Fn22911(m, 83473872)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199320
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int32)(unsafe.Add(a, _consts[178]))
	e = Fn22523(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199322
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	d = Fn21890(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199324
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = 0
	if d == h {
		f = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-8061) {
		f = d
		goto b
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return c
a:
	return 0
d:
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
func Fn22504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, g, l, c, n, o, e, p, d, q, h, r, s int32
	var t, u, v, f, w, x, y, z, A, B, C int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 199325
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = *(*int32)(unsafe.Add(a, _consts[177]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = g | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199326
	c = Fn22911(m, 83473872)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199327
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int32)(unsafe.Add(a, _consts[179]))
	e = Fn22523(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199329
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	d = Fn21890(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199331
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = 0
	if d == h {
		f = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-8061) {
		f = d
		goto b
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return c
a:
	return 0
d:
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
func Fn22552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float32, l5 int32, l6 int32) {
	a := m.M
	var e, k, l, b, n, o, f, p, q, r, c, s, t, u, d, v int32
	var w, x, g, h, i, y int32
	var j float32
	_ = k
	e = l5
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 893885773512704
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208125
	Fn22241(m, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	if l6 == f {
		d = 0
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = base.I32_div_s(l0-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
		*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(e)
		*(*float32)(unsafe.Add(a, uint32(l0)+32)) = l4
		g = d
		h = d
		j = float32(0)
		i = d
	} else {
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(l0-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(c)
		g = l2
		h = l3
		j = l4
		i = e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+49)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*float32)(unsafe.Add(a, uint32(l0)+36)) = j
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 16
	return
}
func Fn22564(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, g, o, p, q, c, r, d, e, s, t, h, u, v int32
	var f, w, i, x, y, z, A, j, k, B int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == p {
		j = g
		k = l
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 195049
	Fn22573(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r <= c {
		goto b
	}
	d = c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 195051
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	s = Fn1846(m, e, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u <= h {
		goto b
	}
	if s != 32 {
		d = h
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 195052
	Fn22573(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 195054
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Fn1854(m, f, c, w+-1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 195055
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	y = Fn22518(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = A
	k = y
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return k
c:
	Fn22909(m)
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
}
func Fn22657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, n, e, o, p, g, h, q, r, s int32
	var t, u, v, f, w, x float32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208264
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83504888)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208265
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22069(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208266
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208268
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = Fn22004(m, e, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208269
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208270
	h = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	u = *(*float32)(unsafe.Add(a, uint32(d)+60))
	v = *(*float32)(unsafe.Add(a, uint32(d)+64))
	Fn22045(m, c, h, u, v)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		f = base.F32_mul(t, float32(4))
		*(*float32)(unsafe.Add(a, uint32(c)+76)) = f
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		w = *(*float32)(unsafe.Add(a, uint32(c)+28))
		*(*float32)(unsafe.Add(a, uint32(c)+28)) = base.F32_add(f, w)
		x = *(*float32)(unsafe.Add(a, uint32(c)+20))
		*(*float32)(unsafe.Add(a, uint32(c)+20)) = base.F32_add(f, x)
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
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
func Fn23035(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, k, l, t, c, n, d, e, o, p, u, v, f, q int32
	var w, x, g int32
	var h, i float64
	var y, z, j int64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t != 0 {
		g = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91971
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n < 2 {
		goto b
	}
	d = (c + 19) & -8
	e = 1
	o = 0
	h = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91972
	p = d + 8
	y = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91973
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u < e {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	j = y - z
	v = base.B2i32(j < 63158400000)
	if j < 63158400000 {
		goto g
	}
	i = h
h:
	f = o + v
	q = e + 1
	if n != q {
		d = p
		e = q
		o = f
		h = i
		goto e
	}
	if f < 1 {
		goto b
	}
	g = base.F64_ge(base.F64_div(base.F64_div(i, base.F64_convert_i32_u(f)), float64(8.64e+07)), float64(25))
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return g
b:
	g = 0
	goto a
f:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = base.F64_add(h, base.F64_convert_i64_s(j))
	goto h
c:
	return 0
}
func Fn23175(m *base.Module) {
	a := m.M
	var p, q, b, f, r, z, A, s, B, g, C, D, h, c, E, t int32
	var F, G, l, u, d, H, I, v, J, i, w, e, K, L, N, x int32
	var O, j, P, n, Q, R, k, S, T, U, V, o, y int32
	_ = C
	p = *(*int32)(unsafe.Add(a, _consts[180]))
	if p < 1 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	b = q
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(b) < uint32(r) {
		g = f
		goto b
	}
	if -1 < f {
		g = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[180]))
	if uint32(r+z) <= uint32(b) {
		g = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = A << 1
	if s == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	g = B
b:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	h = D + g<<3
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(b) < uint32(c) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[180]))
	t = c + E
	if uint32(t) <= uint32(b) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < F {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = G << 1
	if l == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if -1 < u {
		goto a
	}
	d = u<<2 + c
	if d == 0 {
		goto a
	}
	if uint32(d) < uint32(c) {
		i = d
		goto d
	}
	if uint32(t) <= uint32(d) {
		i = d
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < H {
		i = d
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = I << 1
	if v == 0 {
		i = d
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = J
d:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = int32(uint32(i-c)>>2) | -2147483648
a:
	P = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if P == 0 {
		goto j
	}
	Fn23179(m, h, b)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if n == 0 {
		goto l
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if Q&240 != 0 {
		goto m
	}
	k = 4
n:
	S = base.I32_rem_u_s(k+11, k)
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = (k - S + T*k + 18) & -8
f:
	y = b + o
	if uint32(y) < uint32(q+p) {
		b = y
		goto h
	}
g:
	return
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = V
	goto f
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 < w {
		goto a
	}
	e = w<<2 + c
	if e == 0 {
		goto a
	}
	if uint32(e) < uint32(c) {
		j = e
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[180]))
	if uint32(c+K) <= uint32(e) {
		j = e
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < L {
		j = e
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = N << 1
	if x == 0 {
		j = e
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j = O
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(j-c)>>2) | -2147483648
	goto a
j:
	Fn23180(m, h, b)
	a = m.M
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = U
	goto f
m:
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	k = R
	goto n
}
func Fn23470(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, d, c, b int32
	a = *(*int32)(unsafe.Add(e, uint32(l1)+16))
	d = -18
	c = -4
	b = -2
	return base.B2i32(uint32(a+-2297) < 2100) & base.B2i32(uint32(a+-2477) < 4294967142) & (base.B2i32(uint32(a+-2533) < 4294967256) & base.B2i32(uint32(a+-2553) < uint32(d))) & (base.B2i32(uint32(a+-2571) < 4294967284) & base.B2i32(uint32(a+-2579) < uint32(c))) & (base.B2i32(uint32(a+-2609) < uint32(d)) & base.B2i32(uint32(a+-2619) < uint32(c))) & (base.B2i32(uint32(a+-2677) < 4294967268) & base.B2i32(uint32(a+-2681) < uint32(b))) & (base.B2i32(uint32(a+-2695) < uint32(b)) & base.B2i32(uint32(a+-2705) < uint32(b))) & (base.B2i32(uint32(a+-2717) < uint32(b)) & base.B2i32(uint32(a+-2721) < uint32(b))) & (base.B2i32(uint32(a+-2725) < uint32(b)) & base.B2i32(uint32(a+-2729) < uint32(b))) & (base.B2i32(uint32(a+-2735) < uint32(b)) & base.B2i32(uint32(a+-2805) < uint32(b))) & (base.B2i32(uint32(a+-2815) < uint32(b)) & base.B2i32(uint32(a+-2821) < uint32(b))) & (base.B2i32(uint32(a+-2827) < uint32(b)) & base.B2i32(uint32(a+-2873) < 4294967260)) & (base.B2i32(uint32(a+-2893) < 4294967282) & base.B2i32(uint32(a+-2899) < uint32(c))) & (base.B2i32(uint32(a+-2917) < uint32(b)) & base.B2i32(uint32(a+-2921) < uint32(b))) & base.B2i32(uint32(a&-5+-2939) < uint32(b)) & (base.B2i32(uint32(a+-2963) < uint32(b)) & base.B2i32(uint32(a+-2985) < uint32(b))) & (base.B2i32(uint32(a+-3033) < uint32(c)) & base.B2i32(uint32(a+-4395) < 4294965942))
}
func Fn23535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, e, f, o, p, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36811
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, _consts[181]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = c | 1
	Fn23481(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36812
	k = *(*int32)(unsafe.Add(a, _consts[182]))
	d = 1
	Fn23484(m, k, l2, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36813
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36814
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36815
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn24192(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36816
	if l1 != 0 {
		goto e
	}
c:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36817
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	r = Fn23828(m, l1, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
d:
	Fn22930(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23763(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, c, n, o, p, d, q, r, s, t int32
	var g, h, u, v, w, x int32
	_ = s
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 143426137882628
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	e = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	f = Fn23764(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33395
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33396
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33397
	p = *(*int32)(unsafe.Add(a, _consts[184]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33399
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	s = Fn1572(m, d, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33400
	h = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33401
	v = Fn24163(m, e, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
}
func Fn23910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, g, c, h, d, e, l, n, o, f, p, q, r, s int32
	var i int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 20058
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20059
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	h = 0
	d = h
	e = h
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < l {
		goto e
	}
	i = -1
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return i
a:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20060
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= d {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+e)))
	if l1 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20061
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20062
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p <= d {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+e)))
	if l1 < q {
		i = d
		goto f
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 20059
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = d + 1
	e = e + 4
	goto d
c:
	goto g
b:
	return 0
}
func Fn23940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, c, l, n, d, o, p, e, q, r, s int32
	var g, t, u, v, w, x int32
	_, _ = h, r
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 353802225975299
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 82377
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 82378
	d = Fn1572(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 82380
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[185]))
	e = Fn1572(m, d, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 82382
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = Fn1626(m, e, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 82383
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 82384
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	u = Fn24163(m, f, g)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return u
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, c, n, h, o, p, e, q, d, r int32
	var s int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30128
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[186]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = g | 1
	Fn24220(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30129
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30130
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn1702(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c&-1024 != 55296 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30131
	h = l1 + 1
	o = Fn1709(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= h {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30132
	e = Fn1702(m, l0, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e&-1024 != 56320 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30133
	d = c<<10&1047552 | e&1023 + 65536
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 55327 < uint32(c) {
		d = c
		goto b
	}
	if e&-64 != 55552 {
		d = c
		goto b
	}
	d = c<<6 + e + -3539200
	goto b
}
func Fn24489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, g, h, d, n, o, p, q, e, r, s int32
	var t, u, v, w, x, f, y int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97633196572673
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == i {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = l + l1
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22733
	d = Fn3618(m, c, h+-1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22734
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-2437) < 2) == 0 {
		goto d
	}
	f = d
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return f
c:
	f = 0
	goto b
e:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22735
	e = Fn3618(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22736
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-2437) < 2 {
		f = e
		goto b
	}
	goto d
a:
	return 0
}
func Fn24592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, c, n, o, p, e, q, f, g, r int32
	var s, t, u, v, w int32
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40010
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, _consts[187]))
	Fn24093(m, l2, d, d, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40011
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40012
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l <= 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40015
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-2657) {
		f = c
		goto d
	}
	e = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = e
d:
	g = Fn24446(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40016
	if l1 != 0 {
		goto e
	}
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40017
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = Fn23828(m, l1, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
c:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, d, j, e, k, l, z, f, b, A, B, n, o, C, p, D int32
	var E, q, g, r, s, c, t, u, v, h, w, F, x, i int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= y {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if j < e {
			k = j
		} else {
			k = e
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+264))
		z = *(*int32)(unsafe.Add(a, uint32(l0)+260))
		f = k - l + z*e
		if uint32(d) < uint32(f) {
			b = d
		} else {
			b = f
		}
		if l2 == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
			n = A + B&l
			o = *(*int32)(unsafe.Add(a, uint32(l2)))
			if o == 0 {
				p = n
			} else {
				if b == 0 {
				} else {
					base.MemoryCopy(m, o, n, b)
				}
				C = *(*int32)(unsafe.Add(a, uint32(l2)))
				p = C + b
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = p
		}
		D = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = D - b
		E = *(*int32)(unsafe.Add(a, uint32(l0)+264))
		q = E + b
		*(*int32)(unsafe.Add(a, uint32(l0)+264)) = q
		if l3 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l3))) = q
		}
		g = 1
		r = *(*int32)(unsafe.Add(a, uint32(l0)+588))
		s = g << (uint(int32(uint32(r)>>6)&63) % 32)
		c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if uint32(f) <= uint32(d) {
			if c != s {
				i = g
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				if h < c {
					i = g
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h - c
					w = 1
					F = *(*int32)(unsafe.Add(a, uint32(l0)+260))
					*(*int32)(unsafe.Add(a, uint32(l0)+260)) = F + w
					if h == c {
						x = 0
					} else {
						x = 8
					}
					*(*int32)(unsafe.Add(a, uint32(l0)+588)) = x | r&-9
					i = w
				}
			}
			return i
		}
		t = 3
		if c == s {
			u = t
		} else {
			u = 1
		}
		if l4 != 0 {
			v = t
		} else {
			v = u
		}
		return v
	}
	return -9
}
func Fn25233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var e, k, h, D, l, n, b, a, i, o, p, q, r, s, t, f int32
	var u, j, E, v, w, x, d, y, g, z, A, B, C int32
	if l3 == 255 {
		if l1 < 1 {
		} else {
			f = l0
			u = l1
			j = l2
			for {
				E = *(*int32)(unsafe.Add(c, uint32(j)))
				v = -1
				w = int32(uint32(E^v) >> 24)
				x = *(*int32)(unsafe.Add(c, uint32(f)))
				d = 16711935
				y = w * (x & d)
				g = 8
				z = 8388736
				A = int32(uint32(x)>>(uint(g)%32)) & d * w
				*(*int32)(unsafe.Add(c, uint32(f))) = int32(uint32(y+int32(uint32(y)>>(uint(g)%32))&d+z)>>(uint(g)%32))&d | (A+int32(uint32(A)>>(uint(g)%32))&d+z)&-16711936
				B = 4
				C = u + v
				if C != 0 {
					f = f + B
					u = C
					j = j + B
					continue
				}
				break
				break
			}
		}
	} else {
		if l1 < 1 {
		} else {
			e = l0
			k = l1
			h = l2
			for {
				D = *(*int32)(unsafe.Add(c, uint32(h)))
				l = -1
				n = int32(uint32(D^l)>>24) * l3
				b = 8
				a = 16711935
				i = 8388736
				o = int32(uint32(n+int32(uint32(n)>>(uint(b)%32))&a+i)>>(uint(b)%32))&a - l3 + 255
				p = *(*int32)(unsafe.Add(c, uint32(e)))
				q = o * (p & a)
				r = o * (int32(uint32(p)>>(uint(b)%32)) & a)
				*(*int32)(unsafe.Add(c, uint32(e))) = int32(uint32(q+int32(uint32(q)>>(uint(b)%32))&a+i)>>(uint(b)%32))&a | (r+int32(uint32(r)>>(uint(b)%32))&a+i)&-16711936
				s = 4
				t = k + l
				if t != 0 {
					e = e + s
					k = t
					h = h + s
					continue
				}
				break
				break
			}
		}
	}
	return
}
