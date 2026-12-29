package p144

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p143"
	"math"
	"unsafe"
)

func Fn79(m *base.Module, l0 float64) float64 {
	var f int64
	var d int32
	var g, a, c, h, i, j, k, l, e, n, o, p, b, q float64
	f = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if uint32(d) < 1072693248 {
		goto b
	}
	if d+-1072693248|base.I32_wrap_i64(f) != 0 {
		goto c
	}
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
b:
	if uint32(d) < 1071644672 {
		goto d
	}
	g = float64(1)
	a = base.F64_mul(base.F64_sub(g, base.F64_abs(l0)), float64(0.5))
	c = base.F64_sqrt(a)
	h = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), g))
	if uint32(d) <= 1072640818 {
		goto e
	}
	i = base.F64_add(c, base.F64_mul(c, h))
	j = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(i, i), float64(-6.123233995736766e-17)))
	if f < 0 {
		goto f
	}
	k = j
g:
	return k
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
a:
	return q
d:
	if uint32(d+-1048576) < 1044381696 {
		q = l0
		goto a
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(l0, base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))))
e:
	l = float64(0.7853981633974483)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	n = base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(c, e))
	o = base.F64_add(base.F64_add(base.F64_sub(l, base.F64_add(e, e)), base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_add(n, n)), base.F64_mul(base.F64_add(c, c), h))), l)
	if f < 0 {
		goto h
	}
	p = o
i:
	q = p
	goto a
f:
	k = base.F64_neg(j)
	goto g
h:
	p = base.F64_neg(o)
	goto i
}
func Fn271(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108093
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82503280)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[4])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108095
	c = Fn22911(m, 82503280)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[6])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108097
	w = Fn25510(m, 82503280)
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
		A = *(*int32)(unsafe.Add(a, _consts[4]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[7])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn297(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = r, t
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 447879189626883
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == i {
		goto b
	}
	f = Fn2002(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104281
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104282
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104284
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104285
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104286
	r = Fn1586(m, d, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104287
	t = Fn1572(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104288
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
func Fn365(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108184
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82507568)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108185
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[9])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108186
	c = Fn22911(m, 82507568)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108187
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[11])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108188
	w = Fn25510(m, 82507568)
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
		A = *(*int32)(unsafe.Add(a, _consts[9]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[12])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, e, o, g, p, q, r, f, c int32
	var s, t, u int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 394913652932611
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	e = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91949
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91950
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91951
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = Fn232(m, l1, l2, g+l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91952
	c = Fn22911(m, 82508608)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return c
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
	return 0
c:
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	f = r
	goto d
}
func Fn767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, o, d, e, p, c, f, q, r, g, s, t int32
	var h, u, i, v, w, x int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146269
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if n&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146270
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146271
	d = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn24860(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	c = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn24936(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146273
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn24974(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn24937(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn24974(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146276
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn24902(m, c, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146277
	i = Fn24906(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto e
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
a:
	return
c:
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
func Fn914(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, l, n, d, o, e, p, c, q, f, r, g int32
	var s, t, u, v, w int32
	_ = t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147517
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if k&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147518
	Fn915(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147519
	d = Fn537(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn536(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147521
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = Fn916(m, d, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147522
	f = Fn537(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147523
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn536(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = Fn917(m, f, g, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147525
	Fn918(m, l0, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, n, o, p, g, q, e, r, s, t int32
	var c, u, v, w, x, y, z, A, B, d, C, D int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 147209
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	l = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if l&f != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147210
	o = Fn24927(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 7 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147211
	g = Fn24880(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147212
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	e = Fn24866(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147214
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147215
	s = Fn24810(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn24729(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto f
	}
	d = 0
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return d
a:
	return 0
e:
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147217
	A = Fn901(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto b
f:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-5333) < 2 {
		d = c
		goto b
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto b
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, n, e, o, p, q, d, r, s, g int32
	var t, u, v, w, x, y int32
	var h int64
	_, _ = i, w
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 608017045258244
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = f | 1
	Fn994(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141566
	c = Fn539(m, l0, l1, l2, l3, 0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141567
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e = Fn22911(m, 83713752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141568
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn24747(m, e, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141569
	d = Fn22911(m, 83717064)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141570
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(d-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn547(m, l0, c, e, d, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn1023(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, l, g, n, o, p, q, r, d, e, s, c, t int32
	var u, v, w, x, y, f, z, h, A, B, C, D int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 138632
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	n = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if n&g != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138633
	Fn1095(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138634
	q = Fn24857(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 1 {
		goto d
	}
	d = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138635
	e = Fn24821(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto f
	}
	c = Fn24729(m, e, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138639
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto g
	}
	f = 0
b:
	Fn1023(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138634
	h = d + 1
	A = Fn24857(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h <= A {
		d = h
		goto e
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
a:
	return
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
g:
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-5331) < 2 {
		f = c
		goto b
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto b
}
func Fn1033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, g, n, o, p, q, d, e, r, c, s, t int32
	var u, v, w, x, f, y, h, z, A, B, C, D int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 140650
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	n = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if n&g != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140651
	p = Fn24857(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 1 {
		goto d
	}
	d = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140652
	e = Fn24821(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto f
	}
	c = Fn24729(m, e, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140656
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto g
	}
	f = 0
b:
	Fn1033(m, f, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140651
	h = d + 1
	z = Fn24857(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h <= z {
		d = h
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140657
	Fn1138(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return
	}
a:
	return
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
g:
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-5331) < 2 {
		f = c
		goto b
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto b
}
func Fn1087(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, l, n, o, f, p, c, q, r, d, e, s int32
	var t, g, u, v, w, x int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146629
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if k&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146630
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn24792(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146631
	f = Fn536(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146632
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	c = Fn24915(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146633
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r < 1 {
		goto c
	}
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146636
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = Fn24729(m, e, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l0 == s {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146633
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = d + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u <= g {
		goto c
	}
	d = g
	goto f
a:
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146634
	Fn24972(m, l0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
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
func Fn1150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, g, h, n, i, o, c, p, q, r, d, s, e int32
	var t, u, v, w, f, x, y int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141474
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if h&g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = h | 1
	Fn994(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141475
	if l1 == 0 {
		goto b
	}
	i = 1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if l1 == o {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141476
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn595(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141477
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = Fn24760(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 7 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141478
	d = Fn24757(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141480
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1706(m, d, 0, 7)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141482
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = Fn1736(m, e, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		f = i
		goto c
	}
d:
	f = 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return f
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
func Fn1203(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, i, j, d, k, l, c, n, e, o, p, q, r int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154195
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if i&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154196
	d = Fn22911(m, 82542712)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154197
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1189(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154198
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154199
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= 0 {
		goto b
	}
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154200
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154201
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154202
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= 3 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return d
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
func Fn1265(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64, l4 int32) {
	a := m.M
	var g, h, b, i, j, d, k, l, n, c, o, p, q, r, s, t int32
	var e, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 153846
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	k = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if k&d != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153847
	if l4 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153848
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if n <= 3 {
		goto a
	}
	c = (l4 + 19) & -8
	e = float64(3)
	f = base.F64_mul(l2, e)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_sub(base.F64_add(base.F64_mul(l1, e), l3), base.F64_add(l0, f))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153849
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if o <= 2 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(base.F64_add(base.F64_mul(l0, float64(3)), f), base.F64_mul(l1, float64(-6)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153850
	p = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if p <= 1 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_mul(base.F64_sub(l1, l0), float64(3))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153851
	q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if q <= 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = l0
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, d, c, r, h, i, e, f, g, j, s, t, u int32
	var v, w, k, l, n, x, y, z int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 153155
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if l0 == o {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= d {
		n = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153156
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = Fn1284(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d < 1 {
		goto d
	}
	h = 15
	i = -4
	e = (l0 + h) & i
	f = (c + h) & i
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153157
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153158
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153159
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= g {
		goto f
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	k = 4
	l = g + 1
	if d != l {
		e = e + k
		f = f + k
		g = l
		goto e
	}
d:
	n = c
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return n
f:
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
a:
	return 0
}
func Fn1850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, b, p, q, h, c, e, i, f, g, d, r, s, t, j int32
	var k, l, u, v, w int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3136
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1838(m, l0, l1, l4+l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if l4+l3 <= l3 {
		goto d
	}
	h = 1
	c = l1
	e = l3
	i = l4
	f = (l2+13)&-2 + l3<<(uint(h)%32)
	g = l1 << (uint(h) % 32)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3137
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3138
	if l3 < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r <= e {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3139
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3140
	if c < 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t <= c {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32((d+13)&-2+g))) = uint16(s)
	j = 1
	k = 2
	l = i + -1
	if l != 0 {
		c = c + j
		e = e + j
		i = l
		f = f + k
		g = g + k
		goto e
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return l0
b:
	return 0
a:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, g, e, j, k, c, l, n, d, o, f, p, q, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	e = l3 - l2
	if h < e {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = j
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 260
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d != 0 {
		goto d
	}
e:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = b + 48
	return s + e*l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 257
	f = Fn22911(m, 82589032)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 259
	Fn22925(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 256
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == k {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = base.I32_div_s(l^2147483647, e)
	if n < l1 {
		goto f
	}
	d = c
	goto c
a:
	return 0
}
func Fn2227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, i, j, d, e, f, c, g, p, k, q, r, s, l int32
	var h, t, u, v, w, x int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 < n {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j <= l1 {
		goto b
	}
	d = j + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if uint32(d) <= uint32(l1) {
		l = i
		goto d
	}
	e = l1
	f = l1 << 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2913
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2914
	g = e + 1
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= g {
		goto c
	}
	k = (c+13)&-2 + f
	q = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2915
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= e {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(q)
	if d != g {
		e = g
		f = f + 2
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = s
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return l0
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
f:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2916
	h = Fn22911(m, 82580552)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2917
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1610(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2918
	Fn22925(m, h)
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
func Fn2294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, d, o, p, q, e, r int32
	var s, t, u, v, w, x, y, z int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == f {
		goto b
	}
	i = Fn25522(m, 83717896)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l0 == i {
		goto c
	}
	if 0 <= l1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1429
	c = Fn22911(m, 82588512)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1430
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1431
	Fn22925(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1428
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = Fn25510(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn22907(m, v, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1435
	e = Fn22911(m, 82572704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1436
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1437
	Fn22925(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1432
	d = Fn22911(m, 82573472)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1433
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1434
	Fn22925(m, d)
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
}
func Fn2310(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, h, i, c, j, d, e, f, o, p, k, g, q, r int32
	var s, t int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = -4
	d = i
	e = i<<2 + (c+15)&j + j
d:
	if d < 1 {
		goto e
	}
	f = d + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33993
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33994
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o < d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		d = f
		e = e + -4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33996
	g = f
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= g {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+g<<2)))
	if r != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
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
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33995
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33996
	k = 0
	if d < k {
		goto a
	}
	g = k
	goto f
c:
	return
}
func Fn2315(m *base.Module, l0 int64) int32 {
	a := m.M
	var h, i, b, j, k, c, l, g, n, e, o, p, f, q, r, s int32
	var d, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l0 < 0 {
		goto c
	}
	if 10 < uint64(l0) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33807
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33808
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = base.I32_wrap_i64(l0)
	if l <= g {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+g<<2)))
	d = n
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return d
f:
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
c:
	if l0 == -1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33811
	f = Fn22911(m, 82594000)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn2320(m, f, -1, 0-l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = f
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33809
	e = Fn22911(m, 82594000)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn2320(m, e, 1, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = e
		goto b
	}
a:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	d = s
	goto b
}
func Fn2329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, e, f, o, g, d, p, h, q, c, r, s int32
	var i, t, u, v, w, x int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40271
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l0 != 0 {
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40272
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	e = l1 >> 5
	f = l1 & 31
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = e + base.B2i32(f != 0) + o
	d = Fn22907(m, 82492552, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40273
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn2387(m, d, h, e, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 82594000)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40276
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn2310(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn2333(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, l, c, n, o, p, d, q, r, s int32
	var t, e, u, v, w int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21569
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[23]))
	if g&f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = g | 1
	Fn2302(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	if l1 == 0 {
		goto e
	}
	if l0 != 0 {
		goto b
	}
	if l1 < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21570
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21571
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= l1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
	e = p
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return e
a:
	return 0
g:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21574
	s = Fn2334(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21572
	d = Fn22911(m, 82593744)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn2301(m, d, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = d
	goto c
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, g, h, i, f, j, k, c, d, e, s, t, u, l int32
	var v, w, x, n, o, y, z, p int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = 15
	f = -4
	j = l2<<(uint(h)%32) + f
	k = l2
	c = (l1+i)&f + j
	d = (l0+i)&f + j
d:
	e = k + -1
	if e < 0 {
		o = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58182
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58183
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s <= e {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58184
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58185
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u <= e {
		goto b
	}
	l = -4
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == v {
		k = e
		c = c + l
		d = d + l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58187
	p = 0
	w = *(*int32)(unsafe.Add(a, uint32(d+p)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58189
	x = *(*int32)(unsafe.Add(a, uint32(c+p)))
	if uint32(w) < uint32(x) {
		goto f
	}
	n = 1
g:
	o = n
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return o
b:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = -1
	goto g
c:
	return 0
}
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, b, q, g, h, i, c, d, e, j, r, f, s, k, l int32
	var n, t, u, v, w int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l2 < 1 {
		goto b
	}
	g = 15
	h = -4
	i = 0
	c = i
	d = (l0 + g) & h
	e = (l1 + g) & h
	j = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40286
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40287
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40288
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40289
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s <= c {
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f<<(uint(k)%32) | j
	l = 4
	n = c + k
	if l2 != n {
		c = n
		d = d + l
		e = e + l
		j = int32(uint32(f) >> 31)
		goto e
	}
	if -1 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40291
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t <= l2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32((l0+15)&-4+l2<<2))) = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
a:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn2552(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7625
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82605296)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7627
	d = Fn22911(m, 82605296)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[27]))
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(d-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7629
	e = Fn22911(m, 82605296)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[29]))
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[2]))
		z = *(*int32)(unsafe.Add(a, _consts[3]))
		A = base.I32_div_s(e-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, _consts[30])) = e
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn2657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, f, g, q, r, s, t, u, v, h, d, w int32
	var i, j, k, l, x, y, c, z, A int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l0 != l1 {
		goto c
	}
	c = 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
d:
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
	e = 0
	if l1 == e {
		c = e
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160458
	g = Fn1944(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160459
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	r = Fn1944(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != r {
		c = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160460
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 != 6174 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160461
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	j = h
	k = l1
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160462
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	x = Fn3425(m, j, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160461
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto d
	}
	j = i
	k = d
	goto f
}
func Fn2667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, f, g, q, r, s, t, u, v, h, d, w int32
	var i, j, k, l, x, y, c, z, A int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l0 != l1 {
		goto c
	}
	c = 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
d:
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
	e = 0
	if l1 == e {
		c = e
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160496
	g = Fn1944(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160497
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	r = Fn1944(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != r {
		c = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160498
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 != 6176 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160499
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	j = h
	k = l1
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160500
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	x = Fn3990(m, j, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160499
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto d
	}
	j = i
	k = d
	goto f
}
func Fn2674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, f, g, q, r, s, t, u, v, h, d, w int32
	var i, j, k, l, x, y, c, z, A int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l0 != l1 {
		goto c
	}
	c = 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
d:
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
	e = 0
	if l1 == e {
		c = e
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160423
	g = Fn1944(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160424
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	r = Fn1944(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != r {
		c = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160425
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 != 6166 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160426
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	j = h
	k = l1
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160427
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	x = Fn3425(m, j, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160426
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto d
	}
	j = i
	k = d
	goto f
}
func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, i, b, j, c, k, l, d, n, e, o, g, h, p, q, r int32
	var s, t int32
	_ = p
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160542
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160543
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn3689(m, l1, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160544
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160545
	if c < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c < n {
		g = d
		goto d
	}
c:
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
b:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+c<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160548
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160549
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	p = Fn1723(m, l2, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160546
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160547
	if c < 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o <= c {
		goto c
	}
	g = e
	goto d
}
func Fn2724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, i, b, j, c, k, l, d, n, e, o, g, h, p, q, r int32
	var s, t int32
	_ = p
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160398
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160399
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn3689(m, l1, 7)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160400
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160401
	if c < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c < n {
		g = d
		goto d
	}
c:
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
b:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+c<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160404
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160405
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	p = Fn1723(m, l2, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160402
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160403
	if c < 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o <= c {
		goto c
	}
	g = e
	goto d
}
func Fn2896(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var f, g, b, h, i, j, d, k, e, l, n, o, p, q, r, s int32
	var t, u, v int32
	var w, x, y, z, c int64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 == f {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = i + j<<3
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k&-2 != 426 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54663
	e = *(*int32)(unsafe.Add(a, _consts[31]))
	if e&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = e | 1
	Fn2850(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	if l1 == n {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[33]))
	if l1 == o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54664
	p = Fn2892(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = base.I64_extend_i32_s(p)
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54668
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(d)+116))
	z = m.T0[t].(func(*base.Module, int32, int32) int64)(m, l1, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = z
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54667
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54666
	y = Fn2897(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = y
	goto b
g:
	w = int64(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	x = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	c = w + x*12 + -1
	goto b
}
func Fn2912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, d, k, l, n, o, p, q, r, e, s int32
	var t, u, v, c, w, x int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	if l1 != i {
		goto c
	}
	c = l0
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
d:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, _consts[35]))
	if l1 == j {
		goto e
	}
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	if l1 == k {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	if l1 == l {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[38]))
	if l1 == n {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[39]))
	if l1 == o {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	if l1 == p {
		c = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54858
	q = Fn2913(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = q
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto d
	}
	u = Fn2914(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = u
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54862
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if e&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = e | 1
	Fn2849(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
g:
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	c = t
	goto a
b:
	return 0
}
func Fn3089(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var j, k, b, l, e, n, f, o, d, p, q, r, g, h, i, s int32
	var c, t, u, v int32
	var w, x, y, z int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53713
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53715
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
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = n << 3
	o = *(*int32)(unsafe.Add(a, uint32(e+f)+16))
	if uint32(o+-3803) < 4294967292 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = l1
	h = e
	i = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(h+i)+112))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53717
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	w = int64(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	x = int64(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	y = int64(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	z = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	m.G0 = b + 32
	return z + (x*60000000000 + w*3600000000000 + y*1000000000)
d:
	d = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	g = d
	h = r
	i = q << 3
	goto e
a:
	return 0
}
func Fn3120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, q, c, r, s, t, d int32
	var u, e, f, v, w, x, y int32
	_, _ = k, v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 51592
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	k = Fn4162(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51593
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51594
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	n = Fn1709(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51595
	p = Fn1709(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51596
	c = Fn22911(m, 82634848)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51597
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	s = Fn1702(m, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(s)
	e = 51599
	f = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	v = Fn3113(m, l0, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return l0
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51600
	d = Fn22911(m, 82635104)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = 51601
	f = d
	goto e
}
func Fn3422(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var o, p, b, l, d, g, h, n, c, q, e, i, j, k, r, s int32
	var t, u, v int32
	var f int64
	_ = q
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 881
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == o {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 0 {
		goto e
	}
	if d != 0 {
		goto f
	}
	j = -1
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return j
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
d:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 883
	k = Fn22911(m, 82573472)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 884
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn1610(m, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 885
	Fn22925(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = d + -1
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 882
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	n = h + g
	c = base.I32_div_s(n, int32(2))
	if n < -1 {
		goto c
	}
	if uint32(d) <= uint32(c) {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32((l0+19)&-8+c<<3)))
	if f == l1 {
		j = c
		goto b
	}
	q = base.B2i32(l1 < f)
	if l1 < f {
		goto h
	}
	e = c + 1
i:
	if l1 < f {
		goto j
	}
	i = g
k:
	if e <= i {
		g = i
		h = e
		goto g
	}
	j = e ^ -1
	goto b
h:
	e = h
	goto i
j:
	i = c + -1
	goto k
a:
	return 0
}
func Fn3425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, d, g, u, j, k, l, c, h, i, v, n, w, o int32
	var x, y, p, q, r, z, A, e, f int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l0 != l1 {
		goto e
	}
	e = d
	f = 1
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
e:
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != u {
		goto b
	}
	j = 1
	if g < j {
		e = d
		f = j
		goto a
	}
	k = 15
	l = -4
	c = 0
	h = (l1 + k) & l
	i = (l0 + k) & l
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 901
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v <= c {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 902
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= c {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	x = Fn3990(m, n, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x == 0 {
		r = c
		goto g
	}
	p = 4
	q = c + 1
	if g != q {
		c = q
		h = h + p
		i = i + p
		goto f
	}
	r = -1
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	e = z
	f = int32(uint32(r) >> 31)
	goto a
b:
	e = d
	f = 0
	goto a
c:
	Fn22930(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn3507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, q, f, r, s, t int32
	var d, u, v, e, w, x, y, z int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 65725884530689
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15304
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+164))
	f = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, l+n, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15305
	if l1 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15306
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15307
	e = Fn22911(m, 82650384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15309
	Fn22925(m, e)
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
func Fn3646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, l, d, g, h, n, c, e, q, f, i, j, k, r int32
	var s, t, u, v int32
	_ = q
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 876
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == o {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 0 {
		goto e
	}
	if d != 0 {
		goto f
	}
	j = -1
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return j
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
d:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 878
	k = Fn22911(m, 82573472)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 879
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn1610(m, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 880
	Fn22925(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = d + -1
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 877
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	n = h + g
	c = base.I32_div_s(n, int32(2))
	if n < -1 {
		goto c
	}
	if uint32(d) <= uint32(c) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32((l0+15)&-4+c<<2)))
	if e == l1 {
		j = c
		goto b
	}
	q = base.B2i32(l1 < e)
	if l1 < e {
		goto h
	}
	f = c + 1
i:
	if l1 < e {
		goto j
	}
	i = g
k:
	if f <= i {
		g = i
		h = f
		goto g
	}
	j = f ^ -1
	goto b
h:
	f = h
	goto i
j:
	i = c + -1
	goto k
a:
	return 0
}
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, d, l, n, o, p, q, e, r, h, f, c, s int32
	var t, i, u, v, w int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 213743342452737
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto b
	}
	l = Fn1943(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		i = g
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49767
	if l1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49768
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
	Fn22930(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return i
a:
	return 0
e:
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-317) < 418) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = l1
g:
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49769
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49770
	if f < 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= f {
		goto d
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c+12+f))))
	i = t
	goto c
f:
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = e
	goto g
}
func Fn4487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, d, l, n, g, c, o, p, q, r, e int32
	var s, t, u, v int32
	_, _ = h, l
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l2 < l1 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if k != 0 {
		goto f
	}
	if 57343 < l1 {
		goto c
	}
	if l2 < 55296 {
		goto c
	}
f:
	f = l2 + 1
	if f <= l1 {
		goto b
	}
	d = l1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4536
	l = Fn4488(m, l0, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = d + 1
	if f != g {
		d = g
		goto g
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return l0
d:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4541
	e = Fn22911(m, 82573472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4542
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4543
	Fn22925(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if o != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4538
	if c == 0 {
		goto d
	}
	Fn3665(m, c, l1, l2+1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4540
	if c == 0 {
		goto d
	}
	Fn3668(m, c, l1, l2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, g, r, d, e, s, t, u, h int32
	var v, i, f, w, x, y, z, A, j, B, C int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 166872364351489
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+116))
	g = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if 0 <= g {
		goto c
	}
	j = -1
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return j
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
c:
	if g <= l1 {
		i = l1
		goto e
	}
	d = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38855
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+116))
	h = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, d, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if d < h {
		d = h
		goto f
	}
	i = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38857
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+116))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, i, l2, l3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		j = z
		goto d
	}
b:
	return 0
}
func Fn5329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, h, b, i, j, k, l, n, o, c, p, q, d, r, s, e int32
	var g, t, u, v, w, x, y, z int32
	_, _ = u, w
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48498
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == f {
		c = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if l&-2 == 842 {
		c = l1
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48499
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l2 == 0 {
		e = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(d+-1) < 7076)&base.B2i32(uint32(d+-841) < 4294966458)&(base.B2i32(uint32(d+-964) < 4294967179)&base.B2i32(uint32(d+-3637) < 4294964629))&base.B2i32(uint32(d+-3983) < 4294966952)&(base.B2i32(uint32(d+-6483) < 4294964798)&base.B2i32(uint32(d+-7075) < 4294966706)) != 0 {
		e = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48500
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48501
	u = Fn1849(m, c, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48502
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn1849(m, c, e)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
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
func Fn5502(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, r, f, c, s, d, t, g, u, v int32
	var h, i, j, w, x, k, y int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17041
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = e | 1
	Fn5502(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17042
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	r = *(*int32)(unsafe.Add(a, _consts[46]))
	f = 0
	c = Fn5117(m, q, r, 1, 2, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17043
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn5127(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17044
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn5133(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17045
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	h = 0
	i = -1
	j = Fn5102(m, v, h, g, h, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17046
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn5103(m, c, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = 0
		*(*int32)(unsafe.Add(a, _consts[48])) = j
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(k)
		*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(k)
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5700(m *base.Module, l0 int32) {
	a := m.M
	var g, n, b, o, e, c, p, q, r, d, s, h, t, i, u, f int32
	var v, w, x, j, k, l, y, z, A, B, C, D int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 541745699880962
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126136
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126137
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126138
	d = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126141
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	i = t << 3
	u = *(*int32)(unsafe.Add(a, uint32(h+i)+16))
	if 4294967213 < uint32(u+-1490) {
		j = d
		k = h
		l = i
		goto e
	}
	f = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	j = f
	k = x
	l = w << 3
e:
	y = *(*int32)(unsafe.Add(a, uint32(k+l)+272))
	m.T0[y].(func(*base.Module, int32))(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126137
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		goto d
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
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
a:
	return
}
func Fn5795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, i, b, j, c, k, l, n, o, f, p, q, r, g, s, t int32
	var h, u, v, d, w, x int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41473
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = Fn12477(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41474
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41475
	n = Fn12493(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = 0
		goto b
	}
	if l3 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41476
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l2 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41477
	f = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if p&1 != 0 {
		goto e
	}
	Fn12095(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41478
	r = 0
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	s = Fn18273(m, l3, c, f, l2, r, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return d
c:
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41479
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = Fn12499(m, c, l1, h, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto b
}
func Fn5884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, n, c, o, p, e, q, r, s, f int32
	var t, u, g, v, w, x int32
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 168233
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168234
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = Fn5523(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168235
	l = Fn5523(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	c = l0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168236
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = Fn5540(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		f = d
		goto b
	}
	if c != l1 {
		goto g
	}
	f = 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return f
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 168240
	g = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168241
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168242
	Fn22925(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	return 0
d:
	f = d
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168237
	e = Fn5544(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168239
	r = Fn5523(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = e
		goto f
	}
	goto d
	goto d
}
func Fn5906(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, o, p, d, q, r, e, s, t int32
	var u, f, v, g, w int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105348
	c = Fn22911(m, 82921800)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if o&1 != 0 {
		goto e
	}
	Fn9614(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105350
	d = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn9642(m, c, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105351
	e = Fn22911(m, 82921800)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105352
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if t&1 != 0 {
		goto f
	}
	Fn9614(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105353
	f = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn9642(m, e, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = e
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = r
	goto b
a:
	return 0
}
func Fn5948(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188320
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82766352)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188321
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[56])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188322
	c = Fn22911(m, 82766352)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[58])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188324
	w = Fn25510(m, 82766352)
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
		A = *(*int32)(unsafe.Add(a, _consts[56]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[59])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6084(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157690
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82773888)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157691
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[60]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[61])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157692
	c = Fn22911(m, 82773888)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157693
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157694
	w = Fn25510(m, 82773888)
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
		A = *(*int32)(unsafe.Add(a, _consts[61]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[64])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6267(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, b, l, e, c, n, o, p, f, q, r, d, s, t, u int32
	var v, i, w, j, x, y, g, z, A int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 677810263818242
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157816
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157817
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o < p {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto f
	}
	g = 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
a:
	return 0
g:
	g = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157819
	d = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157822
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-6771) {
		j = d
		goto h
	}
	i = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
h:
	x = Fn6188(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157818
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	q = Fn6188(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
	goto c
}
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, c, n, o, p, d, q, e, r, g int32
	var s, t, u, v, w, x, y int32
	_ = t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75088
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75089
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[65]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75090
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75091
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75092
	p = *(*int32)(unsafe.Add(a, _consts[66]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75094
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75096
	if e == g {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[67]))
	t = Fn1572(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75097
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
func Fn7246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, e, d, r, f, s, g, h, i, j, k, l, t, u int32
	var v, w, n, o int32
	var c int64
	_ = p
	p = 0
	q = m.G0
	b = q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l1 != 0 {
		goto b
	}
	n = e
	o = l0
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 64
	return o
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201388
	d = Fn22911(m, 82817400)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201389
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn6602(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201390
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 864980643610624
	Fn7250(m, d, t, f, l, k, j, i, h, l1, g)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)))
		n = w
		o = d
		goto c
	}
a:
	return 0
}
func Fn7255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, e, o, f, p, q, r int32
	var s, t, u, v float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201350
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn7256(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201352
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+228))
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201353
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201354
	if e == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201355
	u = *(*float64)(unsafe.Add(a, uint32(e)+16))
	v = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 83039216)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201356
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
		*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_mul(base.F64_sub(v, u), float64(0.5))
		*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_sub(s, t)
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return f
	}
a:
	return 0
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
}
func Fn7264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, c, l, n, o, d, p, g, h, q, e, r int32
	var s, t, u, v int32
	var w, x float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 875546263158787
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203856
	c = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203858
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	h = Fn7255(m, g, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203859
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	e = Fn22911(m, 83102656)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203861
	w = *(*float64)(unsafe.Add(a, uint32(d)+24))
	x = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203863
	if h == 0 {
		goto a
	}
	s = Fn12188(m, h, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
a:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn7270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, c, l, n, o, d, p, g, h, q, e, r int32
	var s, t, u, v int32
	var w, x float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 875756716556291
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203905
	c = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203907
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	h = Fn7255(m, g, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203908
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	e = Fn22911(m, 83102656)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203909
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203910
	w = *(*float64)(unsafe.Add(a, uint32(d)+24))
	x = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203912
	if h == 0 {
		goto a
	}
	s = Fn12188(m, h, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
a:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn7316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, e, d, r, f, s, g, h, i, j, k, l, t, u int32
	var v, w, n, o int32
	var c int64
	_ = p
	p = 0
	q = m.G0
	b = q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l1 != 0 {
		goto b
	}
	n = e
	o = l0
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 64
	return o
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201385
	d = Fn22911(m, 82817400)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201386
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn6602(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201387
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 864980643610624
	Fn7250(m, d, t, f, l, k, j, i, h, g, l1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)))
		n = w
		o = d
		goto c
	}
a:
	return 0
}
func Fn7339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, b, l, e, c, n, o, p, q, d, r, f, g, s, i int32
	var t, u, v, j, w, x int32
	var y float64
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 884393895788546
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205916
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+228))
	d = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205917
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205918
	y = *(*float64)(unsafe.Add(a, uint32(d)+40))
	if base.F64_ne(y, float64(2.2250738585072014e-308)) == 0 {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205920
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	g = Fn7319(m, f, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	i = Fn6761(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205923
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if g == 0 {
		goto a
	}
	u = Fn12188(m, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	j = u
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return j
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
func Fn7559(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209683
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82832904)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[68]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[69])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209685
	c = Fn22911(m, 82832904)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209686
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[70]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[71])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209687
	w = Fn25510(m, 82832904)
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
		A = *(*int32)(unsafe.Add(a, _consts[69]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[72])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn7915(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134998
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134999
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135000
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135001
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135002
	e = Fn22911(m, 82646704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135003
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[2]))
		z = *(*int32)(unsafe.Add(a, _consts[3]))
		A = base.I32_div_s(l0-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn7982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, d, o, p, e, q, r, s int32
	var t, u, f, v, w, x, y, z int32
	_, _ = o, t
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 125071
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125072
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125073
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125074
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l1-l < 2 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125075
	o = Fn1586(m, c, 32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125074
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	e = d + 1
	q = Fn1709(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = base.I32_div_s(l1-q, int32(2))
	if e < s {
		d = e
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125076
	t = Fn1723(m, c, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125078
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	w = Fn7972(m, f)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return w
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
}
func Fn8041(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103297
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82849976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103298
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[74])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103299
	c = Fn22911(m, 82849976)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103300
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[76])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103301
	w = Fn25510(m, 82849976)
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
		A = *(*int32)(unsafe.Add(a, _consts[74]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[77])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8044(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103292
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82850256)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103293
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[78]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[79])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103294
	c = Fn22911(m, 82850256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103295
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[80]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[81])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103296
	w = Fn25510(m, 82850256)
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
		A = *(*int32)(unsafe.Add(a, _consts[79]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[82])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8162(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126582
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126584
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126585
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126586
	e = Fn22911(m, 82646704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[2]))
		z = *(*int32)(unsafe.Add(a, _consts[3]))
		A = base.I32_div_s(l0-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8390(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132807
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82867128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132808
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[83]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[84])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132809
	c = Fn22911(m, 82867128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132811
	w = Fn25510(m, 82867128)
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
		A = *(*int32)(unsafe.Add(a, _consts[84]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[87])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8401(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65439
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82867424)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65440
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[88]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[89])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65441
	c = Fn22911(m, 82867424)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65442
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[90]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[91])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65443
	w = Fn25510(m, 82867424)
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
		A = *(*int32)(unsafe.Add(a, _consts[89]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[92])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8584(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184476
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82874504)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184477
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[93]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184478
	c = Fn22911(m, 82874504)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184479
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184480
	w = Fn25510(m, 82874504)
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
		A = *(*int32)(unsafe.Add(a, _consts[94]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[97])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8589(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, r, s, t, d, e int32
	var u, g, f, v, w int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 821004473466881
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l0 == h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191156
	c = Fn1649(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch c + -11 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if c == -1 {
		f = c
		goto c
	}
	if 7 < uint32(c+-1) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191157
	l = Fn1649(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l + c<<8
b:
	f = d & 65535
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return f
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191161
	e = Fn1649(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e < 128 {
		goto h
	}
	g = e
i:
	f = g & 65535
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191159
	q = Fn1649(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191160
	s = Fn1649(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = s + q<<8
		goto b
	}
a:
	return 0
g:
	if c < 128 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191158
	o = Fn1649(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = c<<8 + o + 40960
	goto b
h:
	g = e + 57344
	goto i
}
func Fn8623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, c, n, o, p, d, q, e, r, g int32
	var s, t, u, v, w, x, y int32
	_ = t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84304
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84305
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84306
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84308
	p = *(*int32)(unsafe.Add(a, _consts[99]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84310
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84312
	if e == g {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[100]))
	t = Fn1572(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84313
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
func Fn8708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83833
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83834
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[101]))
	f = Fn15668(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83835
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83836
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83837
	p = *(*int32)(unsafe.Add(a, _consts[102]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83839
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83841
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 34)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83842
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
func Fn8857(m *base.Module) int32 {
	a := m.M
	var n, o, b, p, f, q, g, r, s, h, c, t, d, u, i, v int32
	var w, j, k, e, x, y, l, z int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47136
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = f | 1
	Fn8859(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[104]))
	if g != 0 {
		l = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47137
	r = *(*int32)(unsafe.Add(a, _consts[105]))
	s = *(*int32)(unsafe.Add(a, _consts[106]))
	h = 0
	c = Fn5117(m, r, s, 1, 2, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47138
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn5127(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = Fn5133(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	w = *(*int32)(unsafe.Add(a, _consts[107]))
	j = 0
	k = -1
	e = Fn5102(m, w, j, i, j, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47141
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn5103(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = e
	l = e
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return l
a:
	return 0
}
func Fn8863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, c, n, o, p, d, q, e, r, g int32
	var s, t, u, v, w, x, y int32
	_ = t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47310
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47311
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[108]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47312
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47313
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47314
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47316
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47318
	if e == g {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	t = Fn1572(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47319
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
func Fn8869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, f, l, c, n, o, p, d, q, e, r, g int32
	var s, t, u, v, w, x, y int32
	_ = t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47262
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47263
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[111]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47264
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47265
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47266
	p = *(*int32)(unsafe.Add(a, _consts[112]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47268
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47270
	if e == g {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	t = Fn1572(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47271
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
func Fn8974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85391
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85392
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[113]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85393
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85394
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85395
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85397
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85399
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 34)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85400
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
func Fn8980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83542
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83543
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[115]))
	f = Fn15668(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83544
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83545
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83546
	p = *(*int32)(unsafe.Add(a, _consts[116]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83548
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83550
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 34)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83551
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
func Fn8993(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82589
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82892840)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[117]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[118])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82591
	c = Fn22911(m, 82892840)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82592
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[119]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[120])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82593
	w = Fn25510(m, 82892840)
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
		A = *(*int32)(unsafe.Add(a, _consts[118]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[121])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, d, p, q, e, f, r, g, h, s, i int32
	var t, u, v, w, x int32
	var j int64
	_ = q
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 287702679289861
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = Fn22911(m, 82902816)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66987
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn9205(m, b, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66988
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	f = *(*int32)(unsafe.Add(a, _consts[122]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = f | 1
	Fn9064(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	if l1 != 0 {
		goto c
	}
	g = 89438516
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	s = 0
	i = *(*int32)(unsafe.Add(a, _consts[123]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66989
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	Fn8663(m, c, d, e, i, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 48
		return c
	}
a:
	return 0
c:
	g = 89438512
	goto d
}
func Fn9557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, i, j, k, l, e, c, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191275
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191276
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+212))
	m.T0[k].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191277
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191279
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+148))
	m.T0[p].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191281
	if l1 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+216))
	m.T0[u].(func(*base.Module, int32))(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn9607(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, n, e, g, o, p, h, c, q, r, s int32
	var t, u, v, w, d, x, y int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89086
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = f | 1
	Fn9604(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89087
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = Fn5754(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89089
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if e == p {
		goto e
	}
	c = Fn4159(m, e, g, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89090
	if c == 0 {
		d = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 476 {
		d = c
		goto b
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return d
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	d = w
	goto b
}
func Fn9609(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, n, e, g, o, p, h, c, q, r, s int32
	var t, u, v, w, d, x, y int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89091
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = f | 1
	Fn9604(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89092
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = Fn5754(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89094
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if e == p {
		goto e
	}
	c = Fn4159(m, e, g, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89095
	if c == 0 {
		d = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 476 {
		d = c
		goto b
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return d
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	d = w
	goto b
}
func Fn9772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, o, p int32
	var e, f int64
	_ = g
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 581362478219266
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 135357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135360
	d = Fn22911(m, 82922584)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135362
	n = Fn9684(m, l1, c, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 48
		return n
	}
a:
	return 0
}
func Fn10675(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185564
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82973648)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185565
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[126]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[127])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185566
	c = Fn22911(m, 82973648)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[128]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[129])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185568
	w = Fn25510(m, 82973648)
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
		A = *(*int32)(unsafe.Add(a, _consts[127]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[130])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10715(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162695
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82975600)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[131]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[132])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162697
	c = Fn22911(m, 82975600)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[133]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[134])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162699
	w = Fn25510(m, 82975600)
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
		A = *(*int32)(unsafe.Add(a, _consts[132]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[135])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, p, e, q, r, c, s, f, t, u int32
	var v, g, h, w, i, x, y, z, A int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 97491
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = Fn5765(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97492
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if o&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97493
	e = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	q = Fn25510(m, 83299800)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(f)
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97495
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if e == f {
		goto b
	}
	h = Fn18317(m, e, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97497
	if d == i {
		goto b
	}
	x = Fn17680(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return x
	}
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
}
func Fn10915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, n, o, c, p, e, q, r, s, t int32
	var g, f, u, v, w, x int32
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 75705
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == d {
		c = d
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if l&-2 == 1458 {
		c = l1
		goto c
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75706
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75707
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	e = Fn15667(m, l3, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75709
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[138]))
	s = Fn1736(m, e, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75710
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75711
	f = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 75712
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
func Fn11001(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191511
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 82991064)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191512
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[139]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[140])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191513
	c = Fn22911(m, 82991064)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191514
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[141]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[142])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191515
	w = Fn25510(m, 82991064)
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
		A = *(*int32)(unsafe.Add(a, _consts[140]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[143])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11753(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169633
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83028088)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169634
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[144]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[145])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169635
	c = Fn22911(m, 83028088)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[146]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[147])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169637
	w = Fn25510(m, 83028088)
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
		A = *(*int32)(unsafe.Add(a, _consts[145]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[148])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, g, h, q, r, s, t, u, v, i, d, w int32
	var j, e, k, l, x, y, c, z, A int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44508
	h = Fn1944(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44509
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	r = Fn1944(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != r {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44510
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 != 1552 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44511
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	e = i
	k = l1
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44513
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto c
	}
	x = Fn3499(m, e, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44511
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto c
	}
	e = j
	k = d
	goto f
}
func Fn11917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, g, h, q, r, s, t, u, v, i, d, w int32
	var j, e, k, l, x, y, c, z, A int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14880
	h = Fn1944(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14881
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	r = Fn1944(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != r {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14882
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 != 1550 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14883
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	e = i
	k = l1
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14885
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto c
	}
	x = Fn1714(m, e, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14883
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto c
	}
	e = j
	k = d
	goto f
}
func Fn11928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, g, h, q, r, s, t, u, v, i, d, w int32
	var j, e, k, l, x, y, c, z, A int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108076
	h = Fn1944(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108077
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	r = Fn1944(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != r {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108078
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 != 1556 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108079
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	e = i
	k = l1
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108081
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto c
	}
	x = Fn1714(m, e, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108079
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto c
	}
	e = j
	k = d
	goto f
}
func Fn11979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, g, h, q, r, s, t, u, v, i, d, w int32
	var j, e, k, l, x, y, c, z, A int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47767
	h = Fn1944(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	r = Fn1944(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != r {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47769
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 != 1554 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47770
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	e = i
	k = l1
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47772
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto c
	}
	x = Fn1714(m, e, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47770
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto c
	}
	e = j
	k = d
	goto f
}
func Fn12069(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49545
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83041288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49546
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[149]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[150])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49547
	c = Fn22911(m, 83041288)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49548
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[151]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[152])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49549
	w = Fn25510(m, 83041288)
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
		A = *(*int32)(unsafe.Add(a, _consts[150]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[153])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12106(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121799
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83043088)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121800
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[154]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[155])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121801
	c = Fn22911(m, 83043088)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121802
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[156]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[157])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121803
	w = Fn25510(m, 83043088)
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
		A = *(*int32)(unsafe.Add(a, _consts[155]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[158])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12300(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = r, t
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 401253024661507
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == i {
		goto b
	}
	f = Fn3545(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93425
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93426
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93428
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93429
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93430
	r = Fn1586(m, d, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93431
	t = Fn1572(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93432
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
func Fn12338(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27507
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83052592)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27508
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[159]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[160])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27509
	c = Fn22911(m, 83052592)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[161]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[162])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27511
	w = Fn25510(m, 83052592)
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
		A = *(*int32)(unsafe.Add(a, _consts[160]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[163])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12415(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 123075
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83056688)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123076
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[164]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[165])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 123077
	c = Fn22911(m, 83056688)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123078
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[166]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[167])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123079
	w = Fn25510(m, 83056688)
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
		A = *(*int32)(unsafe.Add(a, _consts[165]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[168])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12820(m *base.Module) {
	a := m.M
	var i, j, b, k, f, l, c, n, o, p, d, q, e, r, g, s int32
	var t, h, u, v, w, x, y, z int32
	_, _ = i, s
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185231
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = Fn20991(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185232
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185233
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185234
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185236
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185238
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 41)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185239
	h = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185240
	w = Fn15447(m, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, _consts[170])) = w
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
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
func Fn12877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, e, k, f, l, c, n, o, p, q, r int32
	var s, t, u int32
	var v, w, x, y int64
	g = 0
	h = m.G0
	b = h - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	base.MemoryFill(m, b+24, g, int32(40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25536
	if d != 0 {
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
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25537
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn13435(m, l1, e, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25538
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 83097176)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		v = *(*int64)(unsafe.Add(a, uint32(l0)+36))
		w = *(*int64)(unsafe.Add(a, uint32(l0)+44))
		x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		y = *(*int64)(unsafe.Add(a, uint32(l0)+28))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[2]))
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = base.I32_div_s(c-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+28)) = y
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = w
		*(*int64)(unsafe.Add(a, uint32(c)+36)) = v
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn12924(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, f, g, h, e, i, r, j, s, c, t, d, k, l int32
	var u, v, w, x, y, z, A, B, C, n, o, D int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		n = f
		o = g
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182561
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == h {
		goto b
	}
	i = Fn1573(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182562
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = Fn14033(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 182563
	c = Fn22911(m, 83065720)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182564
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182565
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	n = C
	o = c
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return o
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
func Fn12944(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184471
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83078368)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184472
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[171]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[172])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184473
	c = Fn22911(m, 83078368)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184474
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[173])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184475
	w = Fn25510(m, 83078368)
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
		A = *(*int32)(unsafe.Add(a, _consts[172]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[174])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, r, s int32
	var t, u, v, d, w, x, y, z, A, B, C, D, E, F int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 243348552024064
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn12181(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(c)
	n = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 56660
	o = Fn12395(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 56661
	u = Fn12395(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 56662
	z = Fn12186(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[2]))
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = base.I32_div_s(l0-D, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn13322(m *base.Module, l0 int32) {
	a := m.M
	var g, i, b, j, d, k, l, n, h, o, c, e, p, q, r, s int32
	var t, u, f, v, w, x int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 444769633304578
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-5089) {
		c = d
		goto c
	}
	h = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	c = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103557
	e = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103561
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13302(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103562
	Fn13300(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103563
	Fn13303(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103558
	f = Fn22911(m, 82587408)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103559
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103560
	Fn22925(m, f)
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
func Fn13357(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, g, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = r, t
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 109556025786371
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == i {
		goto b
	}
	f = Fn3483(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25509
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25510
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25512
	d = Fn1572(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25513
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25514
	r = Fn1586(m, d, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25515
	t = Fn1572(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25516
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
func Fn13388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, i, j, k, l, n, o, d, c, p, g, q, e, r int32
	var s, t, u, v, w, x int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32040
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == f {
		d = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-1) < 2 {
		d = l1
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32041
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 83098752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32042
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = *(*int32)(unsafe.Add(a, _consts[176]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = g | 1
	Fn13382(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32043
	e = Fn22911(m, 82646704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[2]))
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = base.I32_div_s(c-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13442(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32013
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83100760)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32014
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[177])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32015
	c = Fn22911(m, 83100760)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32016
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[178]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[179])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32017
	w = Fn25510(m, 83100760)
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
		A = *(*int32)(unsafe.Add(a, _consts[177]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[180])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13461(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18157
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83102912)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[181]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[182])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18159
	c = Fn22911(m, 83102912)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[183]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[184])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18161
	w = Fn25510(m, 83102912)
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
		A = *(*int32)(unsafe.Add(a, _consts[182]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[185])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13522(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49823
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83106696)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[186]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[187])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49825
	c = Fn22911(m, 83106696)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49826
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[188]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[189])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49827
	w = Fn25510(m, 83106696)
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
		A = *(*int32)(unsafe.Add(a, _consts[187]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[190])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, b, d, h, w, x, e, f, y int32
	var z, n, o, i, p, q, j, r, A, s, B, k, C, l, t, g float64
	var u float64
	c = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180727
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 == c {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	n = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	o = base.F64_sub(z, n)
	i = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	p = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	q = base.F64_sub(i, p)
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = base.F64_sub(j, n)
	A = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	s = base.F64_sub(A, p)
	B = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	k = base.F64_sub(B, j)
	C = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	l = base.F64_sub(C, i)
	t = base.F64_sub(base.F64_mul(k, s), base.F64_mul(l, o))
	g = base.F64_div(base.F64_sub(base.F64_mul(o, q), base.F64_mul(r, s)), t)
	if base.F64_le(g, float64(1)) == 0 {
		e = c
		f = d
		goto a
	}
	if base.F64_ge(g, float64(0)) == 0 {
		e = c
		f = d
		goto a
	}
	u = base.F64_div(base.F64_sub(base.F64_mul(k, q), base.F64_mul(l, r)), t)
	if base.F64_ge(u, float64(0)) == 0 {
		e = c
		f = d
		goto a
	}
	if base.F64_le(u, float64(1)) == 0 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180728
	h = Fn22911(m, 83102656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_add(i, base.F64_mul(l, g))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_add(j, base.F64_mul(k, g))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = h
	f = x
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return e
c:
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
}
func Fn13641(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, h, e, r, s, t, u, n, v, c, d, w, x int32
	var y int32
	var z, f, i, A, g, j, B, C, k, l float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 399011051732993
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == o {
		goto b
	}
	e = Fn3618(m, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-6267) {
		c = e
		goto d
	}
	n = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	c = n
d:
	z = *(*float64)(unsafe.Add(a, uint32(c)+32))
	f = *(*float64)(unsafe.Add(a, uint32(c)+16))
	i = base.F64_sub(z, f)
	A = *(*float64)(unsafe.Add(a, uint32(c)+24))
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	j = base.F64_sub(A, g)
	if base.F64_ne(j, float64(0)) != 0 {
		k = i
		l = j
		goto c
	}
	if base.F64_ne(i, float64(0)) != 0 {
		k = i
		l = j
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+64))
	C = *(*float64)(unsafe.Add(a, uint32(c)+56))
	k = base.F64_sub(B, f)
	l = base.F64_sub(C, g)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92905
	d = Fn22911(m, 83108672)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_add(f, k)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(g, l)
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return d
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
func Fn13814(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95844
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83117688)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[191]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[192])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95846
	c = Fn22911(m, 83117688)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[193]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[194])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95848
	w = Fn25510(m, 83117688)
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
		A = *(*int32)(unsafe.Add(a, _consts[192]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[195])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, g, q, r, s, t, u, v, h, w, x int32
	var y, z, A, B, f, C, i, j, k, d, D, E int32
	var e float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if l0 != 0 {
		goto c
	}
	d = l1
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return d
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105637
	c = Fn2179(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105638
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105639
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[196]))
	r = Fn1736(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105640
	t = *(*int32)(unsafe.Add(a, _consts[197]))
	u = Fn1736(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105641
	h = 1
	w = *(*int32)(unsafe.Add(a, _consts[198]))
	x = Fn1736(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105642
	z = *(*int32)(unsafe.Add(a, _consts[199]))
	A = Fn1736(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105643
	f = Fn14250(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		d = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	e = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto e
	}
	k = base.I32_trunc_sat_f64_s(e)
f:
	d = base.B2i32(k != 0)
	goto b
a:
	return 0
e:
	if base.F64_gt(e, float64(0)) != 0 {
		goto g
	}
	i = -2147483648
h:
	if base.F64_ne(e, e) != 0 {
		goto i
	}
	j = i
j:
	k = j
	goto f
g:
	i = 2147483647
	goto h
i:
	j = 0
	goto j
}
func Fn14350(m *base.Module, l0 int32) float64 {
	a := m.M
	var k, l, b, n, d, e, o, p, c, q, f, r, g, s, h, i int32
	var t, u, v int32
	var w, j float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101094
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[200]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[200])) = e | 1
	Fn14369(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101095
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	p = *(*int32)(unsafe.Add(a, _consts[201]))
	c = Fn14256(m, l0, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	j = float64(8)
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return j
a:
	return float64(0)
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101097
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = Fn1732(m, c, 44)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != -1 {
		goto f
	}
	h = c
	i = 101100
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	w = Fn14251(m, h, float64(0.055))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = base.F64_mul(w, float64(144))
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101098
	g = Fn1703(m, c, f+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = g
	i = 101099
	goto g
}
func Fn14491(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108863
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83149688)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[202]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[203])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108865
	c = Fn22911(m, 83149688)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108866
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[204]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[205])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108867
	w = Fn25510(m, 83149688)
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
		A = *(*int32)(unsafe.Add(a, _consts[203]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[206])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, k, l, n, e, o, p, q, f, r, s, h, i, t int32
	var g, u, v, w, x, y, d, z, A int32
	_ = l
	c = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 42084
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = Fn4163(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42085
	e = Fn14611(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42086
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42087
	p = Fn1708(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42089
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	r = Fn1711(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42090
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn14604(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42092
	g = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	u = Fn3917(m, g, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42093
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[207]))
	x = Fn2169(m, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = c
		goto b
	}
	d = 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return d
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
func Fn14659(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, b, k, e, c, l, n, o, p, i, q, f, d, r, s int32
	var t, g, u, v, w, x, y, z int32
	_ = s
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 583445537357826
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	c = Fn4067(m, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135845
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-6391) {
		g = c
		goto c
	}
	i = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		g = i
		goto c
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135846
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = Fn22911(m, 83165088)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135848
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if f == 0 {
		goto b
	}
	s = Fn4068(m, f, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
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
	return
c:
	if l2 == 0 {
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(g-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	goto d
}
func Fn15118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, b, h, c, i, j, k, l, d, n, f, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = s
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 396021754494978
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == e {
		goto b
	}
	c = Fn12972(m, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92207
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92208
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+180))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92210
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	f = Fn12225(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92211
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+148))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92212
	if l0 != 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		w = *(*int32)(unsafe.Add(a, _consts[3]))
		x = base.I32_div_s(l0-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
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
	return
}
func Fn15203(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103304
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83182152)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[208]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[209])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103306
	c = Fn22911(m, 83182152)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103307
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[210]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[211])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103308
	w = Fn25510(m, 83182152)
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
		A = *(*int32)(unsafe.Add(a, _consts[209]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[212])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15294(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, f, c, n, g, o, h, d, p, q, e, r, s, t int32
	var u, v, w, x, y, z, i, j, A int32
	_, _ = s, u
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104707
	g = Fn15294(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104708
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104709
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104710
	e = Fn1572(m, d, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104711
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104712
	s = Fn1586(m, e, 46)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104713
	u = Fn1572(m, e, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104714
	w = Fn1573(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = w
	j = y
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return i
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
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = z
	j = f
	goto d
a:
	return 0
}
func Fn15376(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, c, k, d, l, n, e, o, p, g, q, r, s int32
	var t, f, u, v, w, x, y, z, A int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12951
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 83188320)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12952
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82673568)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12953
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn4057(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	g = 2048
	q = base.I32_div_s(c-p, g)
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(l0-s, g)
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12954
	f = Fn22911(m, 82674944)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12955
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn4116(m, f)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[2]))
		y = *(*int32)(unsafe.Add(a, _consts[3]))
		z = base.I32_div_s(l0-y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15515(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var g, h, b, i, c, j, f, k, l, n, o, p, d, e, q, r int32
	var s, t, u int32
	var v float64
	_, _ = g, k
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109583
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83197928)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109584
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	v = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 470651106230272
	Fn15493(m, c, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l1, v)
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109585
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn22911(m, 83196312)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109586
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn15480(m, e, l0, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109588
	if d != 0 {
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
	Fn15516(m, d, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
	return c
}
func Fn15547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, b, o, e, c, p, q, r, d, s, h, t, i, u, f int32
	var v, w, x, j, k, l, y, z, A, B, C, D int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 631111084408834
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146943
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146944
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146945
	d = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146948
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	i = t << 3
	u = *(*int32)(unsafe.Add(a, uint32(h+i)+16))
	if 4294967279 < uint32(u+-5279) {
		j = d
		k = h
		l = i
		goto e
	}
	f = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	j = f
	k = x
	l = w << 3
e:
	y = *(*int32)(unsafe.Add(a, uint32(k+l)+104))
	m.T0[y].(func(*base.Module, int32, int32))(m, j, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146944
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		goto d
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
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
a:
	return
}
func Fn15669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, f, l, n, d, o, e, p, q, r, g int32
	var s, t, u int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 220808563654657
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51412
	if l1 < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k <= l1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	l = Fn1952(m, f, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		g = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51415
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51416
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o <= l1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+l1<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p <= l3 {
		g = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51418
	q = Fn15655(m, e, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = q
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return g
c:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
b:
	return 0
}
func Fn15765(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, t, b, i, j, k, l, u, v, e, c, d, n, w, x, y int32
	var z, o, A, B, p, q, f, r, C, g, D, E, s, F int32
	var G int64
	_ = x
	h = 0
	t = m.G0
	b = t - 192
	m.G0 = b
	i = -1
	j = h
	k = h
c:
	if i == 1 {
		c = j
		d = k
		goto d
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	e = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = u
	d = b + 176
d:
	if c != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 97153
	n = Fn15766(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 97154
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	x = Fn15767(m, l0, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 192
	return s
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	E = *(*int32)(unsafe.Add(a, _consts[213]))
	s = E
	goto g
e:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto i
a:
	B = int32(m.ExcTag)
	G = int64(m.ExcVals[0])
	m.ExcPending = 0
	if B == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(z)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if uint32(c) < 3 {
		goto j
	}
	Fn95(m, o, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
k:
	p = int32(G)
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C == b {
		goto m
	}
	g = 0
n:
	if g != 0 {
		goto o
	}
	Fn95(m, f, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = g
	j = q
	k = d
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = r
	goto n
}
func Fn15813(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134531
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83214608)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134532
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[214]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[215])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134533
	c = Fn22911(m, 83214608)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[216]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[217])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134535
	w = Fn25510(m, 83214608)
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
		A = *(*int32)(unsafe.Add(a, _consts[215]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[218])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, p, c, q, r, s, t, u, d int32
	var v, w, x, f, g, y, h, z, A int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186960
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == e {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-6797) {
		c = l1
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186961
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 == 0 {
		d = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-6797) {
		d = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186962
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186963
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186964
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186965
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = w - v - x + f
	if g != 0 {
		h = g
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = y - f
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return h
a:
	return 0
d:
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
func Fn15975(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, d, n, o, p, q, r, c, h, s int32
	var t, u, v, w, x, y, z, e, A, B int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 578381770915841
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == i {
		goto c
	}
	g = Fn15759(m, f, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134666
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134667
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto e
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134668
	h = 1
	s = Fn15976(m, b, c, 45)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134669
	u = Fn15976(m, b, c, 61)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134670
	w = Fn15976(m, b, c, 126)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134671
	y = Fn15976(m, b, c, 46)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return e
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
e:
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-1) < 2 {
		c = d
		goto d
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto d
}
func Fn16570(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126316
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83246544)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[219]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[220])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126318
	c = Fn22911(m, 83246544)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126319
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[221]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[222])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126320
	w = Fn25510(m, 83246544)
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
		A = *(*int32)(unsafe.Add(a, _consts[220]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[223])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84575
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84576
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[224]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84577
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84578
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84579
	p = *(*int32)(unsafe.Add(a, _consts[225]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84581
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84583
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 39)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84584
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
func Fn17120(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, c, p, f, q, r, g, d, e, s, t int32
	var u, v, w, x, h, y, z int32
	var A, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148692
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = Fn17107(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148694
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == p {
		goto b
	}
	q = Fn16969(m, c, l0, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148696
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn16975(m, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148697
	A = Fn17121(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148699
	if e == 0 {
		goto b
	}
	if q != 0 {
		goto d
	}
	i = float64(0)
e:
	u = Fn15501(m, e, base.F64_sub(base.F64_neg(A), i))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148700
	w = Fn17106(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		h = w
		goto f
	}
a:
	return 0
d:
	i = float64(5)
	goto e
}
func Fn17149(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, e, n, g, f, o, h, c, p, q, r, d int32
	var s, t, u, v, w, x, y, z int32
	var A float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 639464795799554
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	e = Fn17141(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148889
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == 0 {
		goto b
	}
	f = Fn16958(m, e, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148890
	if f == h {
		goto b
	}
	A = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148892
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+152))
	d = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148894
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32, float64) int32)(m, d, base.F64_neg(A))
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return w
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
}
func Fn17172(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, e, n, g, f, o, h, c, p, q, r, d int32
	var s, t, u, v, w, x, y, z int32
	var A float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 640525652721666
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	e = Fn17163(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149136
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == 0 {
		goto b
	}
	f = Fn16958(m, e, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149137
	if f == h {
		goto b
	}
	A = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149139
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+96))
	d = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149141
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32, float64) int32)(m, d, A)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return w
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
}
func Fn17195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, b, h, i, c, j, k, e, l, n, o, p, q, r, s int32
	var f, t, u, v, w, x, y, z, A, B int32
	var C float64
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150181
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == d {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	e = 2048
	l = base.I32_div_s(l0-k, e)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(l0-o, e)
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150183
	if l3 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150185
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	C = Fn17196(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn16956(m, f, C)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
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
	return
}
func Fn17247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, e, b, f, g, h, d, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	var y, z float64
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	d = 2048
	i = base.I32_div_s(l0-h, d)
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(l0-k, d)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 149991
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 644193554792448
	y = Fn17400(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 149992
	z = Fn17400(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn16955(m, l6, base.F64_mul(y, float64(0.5)), z)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[2]))
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = base.I32_div_s(l0-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
		x = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17273(m *base.Module, l0 int32) {
	a := m.M
	var g, n, b, o, e, c, p, q, r, d, s, h, t, i, u, f int32
	var v, w, x, j, k, l, y, z, A, B, C, D int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 647814212222978
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150832
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150833
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150834
	d = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150837
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	i = t << 3
	u = *(*int32)(unsafe.Add(a, uint32(h+i)+16))
	if 4294967247 < uint32(u+-6457) {
		j = d
		k = h
		l = i
		goto e
	}
	f = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	j = f
	k = x
	l = w << 3
e:
	y = *(*int32)(unsafe.Add(a, uint32(k+l)+108))
	m.T0[y].(func(*base.Module, int32))(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150833
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		goto d
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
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
a:
	return
}
func Fn17302(m *base.Module, l0 int32) float64 {
	a := m.M
	var o, p, b, q, r, s, c, f, t, g, u, h, i, d, v, j int32
	var e, w, k, x, y int32
	var l int64
	var z, n float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 650726200049668
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = Fn17303(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	n = float64(0)
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return n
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151510
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	f = Fn17304(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151512
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = 0
	h = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if c == u {
		goto b
	}
	i = 0
	d = Fn18014(m, c, f, h, i, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151514
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if d == 0 {
		goto b
	}
	e = Fn16958(m, d, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151515
	if e == k {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)+16))
	n = z
	goto d
a:
	return float64(0)
}
func Fn17304(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, j, b, k, c, l, n, o, d, p, q, e, h, r, i, s int32
	var t, u, f, v, w, x, y, z, A, B int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 650593056063490
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+196))
	d = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151480
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == q {
		goto b
	}
	h = Fn16831(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151482
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	i = Fn17680(m, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151483
	t = Fn25510(m, 83283184)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = Fn22907(m, t, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4))) = i
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return f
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
func Fn17384(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, g, d, p, e, q, r, f, h, s, t, c, u int32
	var i, v, w, x, j, y, z, k, A, B int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 643532129828866
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn17267(m, l0, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149835
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = *(*int32)(unsafe.Add(a, _consts[228]))
	if q != r {
		k = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149836
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149837
	h = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	s = Fn25510(m, 83196568)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn22907(m, s, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(i)
	j = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149838
	y = Fn15558(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = y
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return k
a:
	return 0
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
}
func Fn17549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, c, k, g, l, n, o, p, q, e, r, s, t int32
	var u, d, v, w, x, y, z, A, f, B, C, D, E, F int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108189
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn4163(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108190
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	if c == g {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 530 {
		e = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108191
	d = Fn4163(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 570 {
		f = d
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
c:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(l0-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return
a:
	return
}
func Fn17575(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104607
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83277352)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[229]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[230])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104609
	c = Fn22911(m, 83277352)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104610
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[231]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[232])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104611
	w = Fn25510(m, 83277352)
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
		A = *(*int32)(unsafe.Add(a, _consts[230]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[233])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17624(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 182202
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83281224)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182203
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[234]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[235])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 182204
	c = Fn22911(m, 83281224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[202]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[236])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182206
	w = Fn25510(m, 83281224)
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
		A = *(*int32)(unsafe.Add(a, _consts[235]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[237])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17651(m *base.Module) {
	a := m.M
	var f, g, b, h, d, i, j, k, l, e, n, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59399
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = Fn22911(m, 82686584)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59400
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn4392(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[238])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59401
	k = Fn25510(m, 83300312)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = Fn22907(m, k, 8)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[239]))
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = base.I32_div_s(e-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(o)
		c = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		*(*int32)(unsafe.Add(a, _consts[240])) = e
		t = *(*int32)(unsafe.Add(a, _consts[241]))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
		u = *(*int32)(unsafe.Add(a, _consts[242]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
		v = *(*int32)(unsafe.Add(a, _consts[243]))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
		w = *(*int32)(unsafe.Add(a, _consts[244]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
		x = *(*int32)(unsafe.Add(a, _consts[245]))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
		y = *(*int32)(unsafe.Add(a, _consts[246]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
		z = *(*int32)(unsafe.Add(a, _consts[247]))
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
		A = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, b, o, e, c, f, g, h, p, i, q, d, j, r, k int32
	var s, t, u int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 87401
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l3 == l {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87402
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
d:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
c:
	c = (l3 + 15) & -4
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87404
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87406
	if l1 == 0 {
		goto a
	}
	h = Fn17674(m, l1, g, l2, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if h != 0 {
		k = h
		goto f
	}
	i = f + -1
	if i != 0 {
		c = c + 4
		f = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87402
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q <= 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32((l3+15)&-4)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87403
	if d == j {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = r
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return k
b:
	return 0
}
func Fn17806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64) {
	a := m.M
	var h, i, b, j, c, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w int32
	var f, g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 88937
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88938
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = float64(2)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l5, f)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l4, f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88939
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88940
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88941
	g = base.F64_convert_i32_s(l3 + -4)
	e = Fn13684(m, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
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
func Fn17807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64) {
	a := m.M
	var h, i, b, j, c, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w int32
	var f, g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 88944
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88945
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = float64(2)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l5, f)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l4, f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88946
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88947
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88948
	g = base.F64_convert_i32_s(l3 + -4)
	e = Fn13622(m, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88950
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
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
func Fn18119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, i, b, j, k, d, l, n, o, p, h, q, r, s, e, t int32
	var f, u, v, w, x, c, y, z int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71204
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l2 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[248]))
	d = Fn15668(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[249]))
	o = Fn18113(m, d, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71207
	h = 1
	q = *(*int32)(unsafe.Add(a, _consts[250]))
	r = Fn18113(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = h
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71208
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71210
	e = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[251]))
	f = Fn17676(m, e, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71211
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[250]))
	w = Fn1736(m, f, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = h
		goto c
	}
d:
	c = 0
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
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
func Fn18129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, f, n, g, o, c, p, d, q, h, r int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89449
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = Fn18078(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89450
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89451
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = Fn18001(m, l1, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89452
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89453
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	g = Fn17680(m, l3, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89454
	c = Fn18079(m, l0, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = c
d:
	r = Fn12318(m, h, g, l2, l4)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return r
	}
a:
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89455
	d = Fn12279(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	h = d
	goto d
}
func Fn18175(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, n, o, p, e, f, q, r, s, g, h int32
	var t, u, v, i, w, x int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194222716092417
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == j {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[252]))
	o = Fn1736(m, d, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45224
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[253]))
	r = Fn1736(m, f, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45227
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45229
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[254]))
	u = Fn1736(m, h, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto c
	}
	i = 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return i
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
c:
	i = 1
	goto d
b:
	return 0
}
func Fn18244(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, f, n, g, e, h, d, o, p, q, c, r, s, t int32
	var u, v, w, x, y, z, A, i, j, B int32
	_, _, _, _ = k, s, u, w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if n != 0 {
		goto b
	}
	g = 8
c:
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == -1 {
		i = f
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49642
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	d = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49643
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49644
	q = *(*int32)(unsafe.Add(a, _consts[256]))
	c = Fn1572(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49645
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49646
	s = Fn1626(m, c, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49647
	u = Fn1586(m, c, 41)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49648
	w = Fn1572(m, c, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 49649
	y = Fn1573(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = A
	j = y
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return j
b:
	g = 1508
	goto c
e:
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
func Fn18248(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137568
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83302824)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137569
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[257]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[258])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137570
	c = Fn22911(m, 83302824)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[259]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[260])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137572
	w = Fn25510(m, 83302824)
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
		A = *(*int32)(unsafe.Add(a, _consts[258]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[261])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18322(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93590
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83308376)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93591
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[262]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[263])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93592
	c = Fn22911(m, 83308376)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[264]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[265])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93594
	w = Fn25510(m, 83308376)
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
		A = *(*int32)(unsafe.Add(a, _consts[263]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[266])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18534(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169513
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83316336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169514
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[267])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169515
	c = Fn22911(m, 83316336)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169516
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[268])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169517
	w = Fn25510(m, 83316336)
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
		A = *(*int32)(unsafe.Add(a, _consts[267]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[269])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18537(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209281
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83316616)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209282
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[270]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[271])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209283
	c = Fn22911(m, 83316616)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[272]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[273])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209285
	w = Fn25510(m, 83316616)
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
		A = *(*int32)(unsafe.Add(a, _consts[271]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[274])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, e, l, n, o, c, p, f, q, r, s, d int32
	var t, g, u, v, w, x, y, z int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189640
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn18712(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189641
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189642
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	c = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189644
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+192))
	d = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189646
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+120))
	m.T0[w].(func(*base.Module, int32, int32))(m, d, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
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
func Fn18777(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var r, s, c, t, p, u, d, v, w, x, y, z, A, B, C, g int32
	var D, E, h, F, G int32
	var H, I, b, q, J, i, j, K, L, N, O, e, P, k, l, Q float64
	var R, S, T, f float64
	var n, o int64
	r = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 810992904699906
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	if l1 != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 188825
	H = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	I = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	d = Fn22911(m, 83332304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	b = base.F64_add(l2, float64(-1.5707963267948966))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 188826
	q = float64(16)
	w = Fn13622(m, q, q)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(d-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	C = m.G0
	g = C - 16
	m.G0 = g
	n = int64(uint64(base.I64_reinterpret_f64(b))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		goto e
	}
	if uint64(n) < 1044816030 {
		e = float64(1)
		goto a
	}
	J = Fn25648(m, b, float64(0))
	a = m.M
	e = J
a:
	m.G0 = g + 16
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(base.F64_add(I, float64(-8)), base.F64_mul(e, float64(-8)))
	E = m.G0
	h = E - 16
	m.G0 = h
	o = int64(uint64(base.I64_reinterpret_f64(b))>>32) & 2147483647
	if 1072243195 < uint64(o) {
		goto f
	}
	if uint64(o) < 1045430272 {
		f = b
		goto b
	}
	P = Fn25647(m, b, float64(0), 0)
	a = m.M
	f = P
b:
	m.G0 = h + 16
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(base.F64_mul(f, float64(8)), base.F64_add(H, float64(-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = c + 32
	return d
c:
	return 0
e:
	if 2146435071 < uint64(n) {
		goto g
	}
	D = Fn25643(m, b, g)
	a = m.M
	i = *(*float64)(unsafe.Add(a, uint32(g)+8))
	j = *(*float64)(unsafe.Add(a, uint32(g)))
	switch D & 3 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	}
	K = Fn25648(m, j, i)
	a = m.M
	e = K
	goto a
g:
	e = base.F64_sub(b, b)
	goto a
j:
	O = Fn25647(m, j, i, 1)
	a = m.M
	e = O
	goto a
i:
	N = Fn25648(m, j, i)
	a = m.M
	e = base.F64_neg(N)
	goto a
h:
	L = Fn25647(m, j, i, 1)
	a = m.M
	e = base.F64_neg(L)
	goto a
f:
	if 2146435071 < uint64(o) {
		goto k
	}
	F = Fn25643(m, b, h)
	a = m.M
	k = *(*float64)(unsafe.Add(a, uint32(h)+8))
	l = *(*float64)(unsafe.Add(a, uint32(h)))
	switch F & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	Q = Fn25647(m, l, k, 1)
	a = m.M
	f = Q
	goto b
k:
	f = base.F64_sub(b, b)
	goto b
n:
	T = Fn25648(m, l, k)
	a = m.M
	f = base.F64_neg(T)
	goto b
m:
	S = Fn25647(m, l, k, 1)
	a = m.M
	f = base.F64_neg(S)
	goto b
l:
	R = Fn25648(m, l, k)
	a = m.M
	f = R
	goto b
}
func Fn19095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, l, n, c, o, d, p, q, r, s, f int32
	var t, u, v, w int32
	var x, y, z, A, g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 735921171333121
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+152))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)+8))
	y = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171347
	if c == 0 {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(d)+32))
	A = *(*float64)(unsafe.Add(a, uint32(d)+24))
	p = Fn13583(m, c, base.F64_add(z, y), base.F64_add(x, A))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171351
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	t = Fn13587(m, f, float64(50), float64(40))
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	g = float64(10)
	r = Fn13583(m, c, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto d
}
func Fn19324(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, h, c, o, p, d, q, r, s, e int32
	var t, i, u, v, w, x, y, z int32
	_, _, _ = j, r, u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 663963289255939
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154592
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154594
	d = Fn1572(m, c, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154595
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154596
	r = Fn1586(m, d, 91)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154597
	e = Fn1572(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154599
	if e == i {
		goto b
	}
	u = Fn1586(m, e, 93)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 154600
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return w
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
}
func Fn19520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, f, n, c, o, p, q, r, s, t, g, d int32
	var h, i, u, v, w, x int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19183
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[275]))
	if f&e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[275])) = f | 1
	Fn19510(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	if l1 < 1 {
		goto e
	}
	c = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19184
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19185
	o = Fn1709(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= c {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19186
	q = Fn1702(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 32 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19187
	s = Fn1702(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 9 {
		d = c
		goto c
	}
g:
	g = c + 1
	if l1 != g {
		c = g
		goto f
	}
	d = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19189
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	i = d
h:
	u = Fn1703(m, l0, i)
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19189
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = 0
	if l0 == h {
		goto b
	}
	i = h
	goto h
}
func Fn19544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, e, i, j, k, l, f, n, d, o, p, q, r, c int32
	var s, t, u, v, w, x, y, z, A int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30312
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, _consts[276]))
	Fn19533(m, j, l2, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30313
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30314
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l <= 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30315
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = *(*int32)(unsafe.Add(a, _consts[276]))
	d = Fn19534(m, n, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+116))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30319
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto d
	}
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
d:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+144))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return y
c:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, e, i, j, k, l, f, n, d, o, p, q, r, c int32
	var s, t, u, v, w, x, y, z, A int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30320
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, _consts[277]))
	Fn19533(m, j, l2, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30321
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30322
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l <= 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = *(*int32)(unsafe.Add(a, _consts[277]))
	d = Fn19534(m, n, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30325
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+140))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto d
	}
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
d:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+144))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return y
c:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, b, n, o, p, q, r, h, i, d, s, t, c, u, j int32
	var v, w, e, x, y, k, z, f, A, B, C, D int32
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12592
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12593
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	o = Fn1708(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = Fn1709(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 1 {
		e = l0
		goto d
	}
	h = 0
	i = l0
	d = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12596
	s = Fn1702(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn19493(m, i, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		k = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = d + 1
	v = Fn1709(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j < v {
		i = c
		d = j
		goto e
	}
	e = c
d:
	x = int32(*(*int8)(unsafe.Add(a, uint32(e)+28)))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(y)
	k = x
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return k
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12597
	f = Fn22911(m, 82591976)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12598
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12599
	Fn22925(m, f)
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
func Fn19781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, d, o, p, q, r, h, s, f, i, t, j int32
	var e, u, v, w, x, y, z, c, A, B int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 763198508630017
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = Fn19756(m, g, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177697
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-1775) < 2 {
		c = d
		goto b
	}
	h = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177699
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	i = Fn19755(m, f, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177700
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	e = Fn19756(m, j, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177701
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto e
	}
	c = 0
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return c
a:
	return 0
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
e:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-1775) < 2 {
		c = e
		goto b
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto b
}
func Fn19805(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15384
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83385784)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15385
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[278]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[279])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15386
	c = Fn22911(m, 83385784)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[280]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[281])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15388
	w = Fn25510(m, 83385784)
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
		A = *(*int32)(unsafe.Add(a, _consts[279]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[282])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20333(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, h, c, o, p, d, q, r, s, e int32
	var t, i, u, v, w, x, y, z int32
	_, _, _ = j, r, u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 207756158042115
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48373
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48374
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48375
	d = Fn1572(m, c, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48376
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48377
	r = Fn1586(m, d, 123)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48378
	e = Fn1572(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48380
	if e == i {
		goto b
	}
	u = Fn1586(m, e, 125)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48381
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return w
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
}
func Fn20592(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, d, r, e, s, f, t, g, u, h int32
	var v, i, j, k, w, x int32
	var y, z, A, B int64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 441355134304257
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto b
	}
	p = Fn4342(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	k = 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102762
	d = Fn20582(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102763
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102765
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	y = Fn2379(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102766
	f = Fn20583(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102767
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102769
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	z = Fn2379(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102771
	h = 1000
	A = Fn20602(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	B = base.I64_div_s(y-z, A)
	i = base.I32_wrap_i64(B) + 1
	if h < i {
		goto e
	}
	j = i
f:
	k = j
	goto d
a:
	return 0
e:
	j = h
	goto f
}
func Fn20702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, k, b, l, c, n, f, g, o, p, q, h, r, i, d, s int32
	var t, u, v int32
	var j int64
	_ = s
	e = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 332370339168261
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn22911(m, 83413384)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77388
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[283])))
	if p&1 != 0 {
		goto c
	}
	Fn18259(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77389
	h = *(*int32)(unsafe.Add(a, _consts[284]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn20462(m, c, l3, f, g, base.B2i32(l4|o != 0), l5, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77391
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	s = Fn4068(m, d, l2, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
	return c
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
func Fn20708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77973
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77974
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[285]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77975
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77976
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77977
	p = *(*int32)(unsafe.Add(a, _consts[286]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77979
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77981
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 39)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77982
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
func Fn20775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, k, b, l, c, n, f, g, o, p, q, h, r, i, d, s int32
	var t, u, v int32
	var j int64
	_ = s
	e = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 333152023216133
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77569
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn22911(m, 83415704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77570
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[283])))
	if p&1 != 0 {
		goto c
	}
	Fn18259(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77571
	h = *(*int32)(unsafe.Add(a, _consts[287]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn20462(m, c, l3, f, g, base.B2i32(l4|o != 0), l5, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77573
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	s = Fn4068(m, d, l2, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
	return c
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
func Fn20837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78536
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78537
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[288]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78538
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78539
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78540
	p = *(*int32)(unsafe.Add(a, _consts[289]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78542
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78544
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 34)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78545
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
func Fn20839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, o, c, p, f, q, d, g, r int32
	var s, t, u, v, w, x int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 78547
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == e {
		c = e
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if l&-2 == 1466 {
		c = l1
		goto c
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78548
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78549
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	p = *(*int32)(unsafe.Add(a, _consts[288]))
	f = Fn15667(m, l3, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78551
	d = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 78552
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
func Fn20850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78865
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78866
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[290]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78867
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78868
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78869
	p = *(*int32)(unsafe.Add(a, _consts[291]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78871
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78873
	if e == g {
		goto b
	}
	s = Fn1586(m, e, 34)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78874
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
func Fn20870(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var g, i, b, j, d, c, k, e, l, n, h, o, f, p, q, r int32
	var s, t, u, v int32
	var w float64
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 176241
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83418160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176242
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e = Fn22911(m, 82593744)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176243
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn2314(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176244
	h = *(*int32)(unsafe.Add(a, _consts[292]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[292])) = h | 1
	Fn20574(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[293]))
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176247
	if d != 0 {
		goto c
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
	return float64(0)
c:
	w = Fn20590(m, d, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return w
}
func Fn21000(m *base.Module) {
	a := m.M
	var h, i, b, j, d, k, l, f, n, o, p, c, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, g, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104480
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22911(m, 83433584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104481
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[294]))
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(d-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[295])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104482
	c = Fn22911(m, 83433584)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[296]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[297])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104484
	w = Fn25510(m, 83433584)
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
		A = *(*int32)(unsafe.Add(a, _consts[295]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = base.I32_div_s(e-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
		g = (e + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
		*(*int32)(unsafe.Add(a, _consts[298])) = e
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21603(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, d, n, g, o, p, q, r, e, f, c, s, t int32
	var h, u, v, w, x, y int32
	var i int64
	_, _ = q, v
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 405569466793987
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[299]))
	g = Fn21519(m, d, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94431
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = Fn21517(m, g, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94432
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	c = Fn22911(m, 83460344)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4812096201845374976
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	h = *(*int32)(unsafe.Add(a, _consts[300]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94433
	Fn21609(m, c, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 94435
	if f == 0 {
		goto b
	}
	v = Fn3413(m, f, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn21749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, d, j, c, k, l, n, o, p, f, q, e, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193904
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l2 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193905
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193906
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193907
	c = Fn21567(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193908
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193909
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-3908) < 26 {
		e = c
		goto e
	}
	f = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	e = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193910
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn21562(m, e, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193911
	Fn21410(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
a:
	return
}
func Fn21774(m *base.Module) {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, r, d int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93986
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82491528)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93987
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[301]))
	l = Fn21396(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93988
	s = *(*int32)(unsafe.Add(a, _consts[302]))
	t = Fn21396(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93989
	z = *(*int32)(unsafe.Add(a, _consts[303]))
	A = Fn21396(m, z)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[2]))
		E = *(*int32)(unsafe.Add(a, _consts[3]))
		F = base.I32_div_s(c-E, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
		*(*int32)(unsafe.Add(a, _consts[304])) = c
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
		G = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, b, l, e, h, n, c, o, i, f, j, p, q, d, r int32
	var s, t, u, v, w, x int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 203679
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203681
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	h = Fn21917(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203682
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	c = Fn22616(m, l1, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203683
	if c == i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203684
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(j)
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203686
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == j {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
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
func Fn22239(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, i, b, j, k, l, n, o, d, p, q, e, r, s int32
	var t, u, v, w int32
	var f, x int64
	var y float32
	g = 0
	f = 0
	h = m.G0
	c = h - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 907784287682565
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	b = Fn22911(m, 83509648)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9187343244130779135
	*(*float32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	e = 2048
	r = base.I32_div_s(b-q, e)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4575657221408423937
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(b-u, e)
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = c + 48
	return b
}
func Fn22261(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, b, l, c, n, d, o, p, e, q, r, s, t, h, u int32
	var f, v, w, x, i, y, j, z, A int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 908849439571970
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211609
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = Fn4123(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211610
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211611
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto d
	}
	j = -1
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return j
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211612
	e = Fn4138(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-8245) < 32 {
		f = e
		goto f
	}
	h = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	f = h
f:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+112))
	i = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	j = i
	goto e
}
func Fn22455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, o, f, p, q, g, r, s, d int32
	var t, h, u, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198646
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[305]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[305])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198647
	c = Fn22911(m, 83499616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198648
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = *(*int32)(unsafe.Add(a, _consts[306]))
	f = Fn22523(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	q = *(*int32)(unsafe.Add(a, _consts[307]))
	g = Fn22523(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198650
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22552(m, c, f, g, 5, float32(3.7), 0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198651
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83498336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198652
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = 3
	Fn22541(m, d, h, h, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn22467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, o, f, p, q, g, r, s, d int32
	var t, h, u, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198744
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[305]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[305])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198745
	c = Fn22911(m, 83499616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198746
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = *(*int32)(unsafe.Add(a, _consts[308]))
	f = Fn22523(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198747
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	q = *(*int32)(unsafe.Add(a, _consts[309]))
	g = Fn22523(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198748
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22552(m, c, f, g, 5, float32(-3.3), 0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198749
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83498336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198750
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = 2
	Fn22541(m, d, h, h, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn22468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, o, f, p, q, g, r, s, d int32
	var t, h, u, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198751
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[305]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[305])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198752
	c = Fn22911(m, 83499616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198753
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = *(*int32)(unsafe.Add(a, _consts[309]))
	f = Fn22523(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198754
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	q = *(*int32)(unsafe.Add(a, _consts[309]))
	g = Fn22523(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198755
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22552(m, c, f, g, 5, float32(5.2), 0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198756
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83498336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198757
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = 3
	Fn22541(m, d, h, h, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn22469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, p, f, q, r, g, s, h, t int32
	var d, u, i, v, w int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199014
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, _consts[305]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[305])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199015
	c = Fn22911(m, 83499616)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199016
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	p = *(*int32)(unsafe.Add(a, _consts[306]))
	f = Fn22523(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199017
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	r = *(*int32)(unsafe.Add(a, _consts[310]))
	g = Fn22523(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199018
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = 1
	Fn22552(m, c, f, g, 5, float32(-2), h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199019
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83498336)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199020
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = 3
	Fn22541(m, d, i, i, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn22870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, c, k, l, d, n, o, e, p, f, q, r, s int32
	var t, g, u, v, w, x int32
	_ = s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 200206
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200207
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200208
	d = Fn1572(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200210
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[311]))
	e = Fn1572(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200212
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200214
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[312]))
	s = Fn1572(m, f, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200215
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200216
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1605(m, l0, g)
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
func Fn23598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, d, p, e, f, g, h, q, r, i int32
	var s, t, u, v int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37048
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, _consts[313]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[313])) = c | 1
	Fn23481(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37049
	o = *(*int32)(unsafe.Add(a, _consts[314]))
	d = 2
	Fn23484(m, o, l2, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37050
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37051
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e <= 0 {
		goto b
	}
	f = (l2 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37052
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37053
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	q = Fn23492(m, g, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37054
	if q != 0 {
		goto e
	}
	i = 89435048
f:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return s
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
d:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 89435044
	goto f
}
func Fn23601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, d, p, e, f, g, h, q, r, i int32
	var s, t, u, v int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37055
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, _consts[313]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[313])) = c | 1
	Fn23481(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37056
	o = *(*int32)(unsafe.Add(a, _consts[315]))
	d = 2
	Fn23484(m, o, l2, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37057
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37058
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e <= 0 {
		goto b
	}
	f = (l2 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37059
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37060
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	q = Fn23493(m, g, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37061
	if q != 0 {
		goto e
	}
	i = 89435048
f:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return s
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
d:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 89435044
	goto f
}
func Fn23761(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var o, p, b, q, c, r, s, d, t, u, v, w, x, y, z, A int32
	var e, h, f, i, j, k, g, B, C, D, l, n, E int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33361
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	e = 86400
	h = base.I64_div_s(l1, e)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33362
	f = 86400
	i = 0
	j = base.I64_rem_s(l1, f)
	if j != i {
		goto c
	}
	k = i
d:
	g = (f^l1)>>63&k + j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33363
	c = Fn24671(m, h-base.I64_extend_i32_u(base.B2i32(e^l1 < 0)&base.B2i32(h*e != l1)))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33365
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= 0 {
		goto b
	}
	d = (c + 19) & -8
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33366
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= 1 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33367
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= 2 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33368
	l = 3600
	n = base.I64_div_s(g, l)
	v = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(g-n*l)), int32(60))
	E = base.I64_rem_s(g, int64(60))
	w = Fn23735(m, l0, B, C, D, n, base.I64_extend16_s(base.I64_extend_i32_u(v)), E, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
c:
	k = f
	goto d
a:
	return 0
b:
	Fn22930(m)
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
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, e, n, o, f, p, q, r, c, s, t, u int32
	var g, v, h, d, w, x, y, z, A, B int32
	_, _ = i, z
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39763
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = int32(*(*uint8)(unsafe.Add(a, _consts[316])))
	if n&e != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39764
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[317]))
	Fn24093(m, l2, f, f, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39765
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39766
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r <= 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-2533) {
		h = c
		goto e
	}
	g = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
e:
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39770
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto f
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
a:
	return 0
f:
	Fn3626(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	B = *(*int32)(unsafe.Add(a, _consts[318]))
	m.G0 = b + 32
	return B
d:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24406(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, c, k, l, n, d, o, g, p, q, r, s, e int32
	var t, u, v, f, w, x, y, z int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 115233972551681
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = Fn1709(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26832
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Fn1702(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if g&-33 == 74 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26833
	q = Fn24408(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26834
	s = *(*int32)(unsafe.Add(a, _consts[319]))
	e = Fn24397(m, l0, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	Fn22925(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26837
	v = *(*int32)(unsafe.Add(a, _consts[320]))
	f = Fn24397(m, l0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	Fn22925(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24676(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, b, C, l, f, D, E, c, F, G, H, I, J, d, K int32
	var L, g, N, O, n, o, h, p, q, r, s, P, Q, R int32
	var e, S, T, t, i, U, V, u, j, v, k, W, X, w, x, y int64
	var z, Y int64
	_, _ = D, I
	A = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 32837
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if l0 == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 32838
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l <= 0 {
		goto b
	}
	f = (l0 + 19) & -8
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 32839
	if uint32(l) <= 7 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	S = *(*int64)(unsafe.Add(a, uint32(f)+56))
	T = *(*int64)(unsafe.Add(a, uint32(f)+48))
	t = S + (T ^ -1) + 10
	if t < 7 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 32841
	i = base.I64_div_u_s(t, int64(7))
	D = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 141063905869824
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	U = Fn24679(m, e)
	a = m.M
	if U == 4 {
		j = 53
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32845
	V = Fn24679(m, e+-1)
	a = m.M
	if V == 3 {
		goto f
	}
	u = 52
g:
	j = u
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = c + 16
	H = base.B2i32(uint64(j) < uint64(i))
	if uint64(j) < uint64(i) {
		goto h
	}
	v = i
i:
	y = e + base.I64_extend_i32_u(H)
	z = v
j:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 32843
	g = Fn22907(m, 82492808, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	O = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(O-16)+12)) = b
	if n < 1 {
		goto k
	}
	o = b
	h = (g + 19) & -8
	p = n
l:
	q = (o + 7) & -8
	Y = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	r = 8
	s = p + -1
	if s != 0 {
		o = q + r
		h = h + r
		p = s
		goto l
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 48
	return g
b:
	Fn22930(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 32842
	k = e + -1
	I = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 141063905869824
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	W = Fn24679(m, k)
	a = m.M
	if W == 4 {
		x = 53
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32845
	X = Fn24679(m, k+-1)
	a = m.M
	if X == 3 {
		goto n
	}
	w = 52
o:
	x = w
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = d + 16
	y = k
	z = x
	goto j
f:
	u = 53
	goto g
h:
	v = 1
	goto i
n:
	w = 53
	goto o
a:
	return 0
}
func Fn24779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, d, c, h, l, n, o, p, q, r, e, s, t int32
	var f, u, g, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 113011
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l0 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113012
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	c = 0
	h = d
e:
	if l2 <= c {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l-n <= c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113013
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = Fn24758(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113014
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113015
	q = Fn24758(m, l1, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113016
	e = o - q
	s = Fn24758(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		g = e
		goto c
	}
	if e != 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113012
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		c = c + 1
		h = f
		goto e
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return g
d:
	g = 0
	goto c
a:
	return 0
}
func Fn24792(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, f, k, d, l, c, n, o, p, e, q, r, s int32
	var g, t, u, v, w int32
	_, _ = h, r
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111539
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f = *(*int32)(unsafe.Add(a, _consts[321]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[321])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111540
	d = Fn1696(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111541
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111542
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111543
	p = *(*int32)(unsafe.Add(a, _consts[322]))
	e = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111545
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = Fn1572(m, e, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111546
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111548
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == 0 {
		goto b
	}
	Fn1794(m, d, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn25151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, S, d, r, h, i, b, s, t, e, c, T, u, U, v int32
	var V, w, W, x, X, y, Y, z, Z, A, aa, j, B, C, f, k int32
	var l, g, n, D, E, F, ab, o, G, H, I, J, K, L, N, O int32
	var P, Q, R int32
	if l1 != 0 {
		p = l0 & 65535
		q = int32(uint32(l0) >> 16)
		if l2 == 0 {
			Q = p
			R = q
		} else {
			S = base.I32_rem_u_s(l2, int32(5552))
			d = l1
			r = l2
			h = p
			i = q
			b = S
			for {
				if uint32(b) < 8 {
					f = d
					k = h
					l = i
					g = 0
				} else {
					s = h
					t = i
					e = 0
					for {
						c = d + e
						T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
						u = s + T
						U = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
						v = u + U
						V = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
						w = v + V
						W = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
						x = w + W
						X = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
						y = x + X
						Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
						z = y + Y
						Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
						A = z + Z
						aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
						j = A + aa
						B = u + t + v + w + x + y + z + A + j
						C = e + 8
						if uint32(e+15) < uint32(b) {
							s = j
							t = B
							e = C
							continue
						}
						break
						break
					}
					f = d + C
					k = j
					l = B
					g = b & 8184
				}
				if uint32(b) <= uint32(g) {
					I = f
					J = k
					K = l
				} else {
					n = f
					D = k
					E = l
					F = b - g
					for {
						ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
						o = D + ab
						G = o + E
						H = F + -1
						if H != 0 {
							n = n + 1
							D = o
							E = G
							F = H
							continue
						}
						break
						break
					}
					I = f + (b - g)
					J = o
					K = G
				}
				L = r - b
				N = 65521
				O = base.I32_rem_u_s(K, N)
				P = base.I32_rem_u_s(J, N)
				if L != 0 {
					d = I
					r = L
					h = P
					i = O
					b = 5552
					continue
				}
				break
				break
			}
			Q = P
			R = O
		}
		return R<<16 | Q
	}
	return 1
}
func Fn25613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, f, b, q, g, ag, i, r, s, t, C, D, E, ah, F, ai int32
	var G, H, k, I, J, u, l, K, L, aj, N, O, d, P, h, j int32
	var v, w, x, Q, R, S, ak, T, U, V, y, z, W, X, Y, n int32
	var Z, aa, A, o, ab, ac, al, B, ad, c, p, ae, e int32
	_ = ag
	af = m.G0
	f = af - 16
	m.G0 = f
	if l3 != 0 {
		goto j
	}
	b = 98526576
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != 0 {
		goto l
	}
	if q < 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = -3
a:
	m.G0 = f + 16
	return e
j:
	b = l3
	goto k
l:
	if q < 1 {
		goto n
	}
	if l0 == 0 {
		goto o
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(q)
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = -3
	goto a
m:
	g = f + 12
	ag = 68806271
	if b != 0 {
		goto p
	}
	i = 98526572
q:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == 0 {
		goto r
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[323])))
	H = int32(uint32(G) >> 3)
	if 7 < uint32(H+-16|(r>>26+H)) {
		goto e
	}
	k = 0
	I = r
	J = G
	u = 68806272
s:
	l = J&255 + -128 | I<<6
	if l < 0 {
		goto t
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if g == K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
u:
	d = 1 - k
d:
	if 4 < uint32(d) {
		e = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P < 65536 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P&1023 | 56320
	e = d
	goto a
p:
	i = b
	goto q
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	d = -2
	goto d
h:
	d = N
	goto d
e:
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[324])) = 25
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	N = -1
	goto h
r:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[323])))
	t = base.I32_extend8_s(s)
	if t < 0 {
		goto v
	}
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
w:
	d = base.B2i32(t != 0)
	goto d
v:
	C = *(*int32)(unsafe.Add(a, _consts[325]))
	if C != 0 {
		E = C
		goto x
	}
	D = 89449904
	*(*int32)(unsafe.Add(a, _consts[325])) = D
	E = D
x:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if ah != 0 {
		goto y
	}
	if g == 0 {
		N = 1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t & 57343
	d = 1
	goto d
y:
	F = s + -194
	if 50 < uint32(F) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[326])))
	O = ai
	goto g
t:
	if k == 0 {
		O = l
		goto g
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if L < -64 {
		k = k + -1
		I = l
		J = L
		u = u + 1
		goto s
	}
	goto e
n:
	h = f + 8
	if b != 0 {
		goto z
	}
	j = 98526572
A:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 != 0 {
		goto B
	}
	if v != 0 {
		goto b
	}
	c = 0
c:
	if 4 < uint32(c) {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p < 65536 {
		ae = p
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p&1023 | 56320
	ae = int32(uint32(p)>>10) + 55232
C:
	if l0 == 0 {
		e = c
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ae)
	e = c
	goto a
z:
	j = b
	goto A
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	c = -2
	goto c
f:
	c = B
	goto c
b:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[324])) = 25
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	B = -1
	goto f
B:
	if l2 == 0 {
		B = -2
		goto f
	}
	if v == 0 {
		goto D
	}
	y = l1
	z = v
	W = l2
E:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Y = int32(uint32(X) >> 3)
	if 7 < uint32(Y+-16|(z>>26+Y)) {
		goto b
	}
	n = W + -1
	Z = z
	aa = X
	A = y + 1
F:
	o = aa&255 + -128 | Z<<6
	if o < 0 {
		goto G
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if h == ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o
H:
	c = l2 - n
	goto c
D:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	x = base.I32_extend8_s(w)
	if x < 0 {
		goto I
	}
	if h == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w
J:
	c = base.B2i32(x != 0)
	goto c
I:
	Q = *(*int32)(unsafe.Add(a, _consts[325]))
	if Q != 0 {
		S = Q
		goto K
	}
	R = 89449904
	*(*int32)(unsafe.Add(a, _consts[325])) = R
	S = R
K:
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if ak != 0 {
		goto L
	}
	if h == 0 {
		B = 1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x & 57343
	c = 1
	goto c
L:
	T = w + -194
	if 50 < uint32(T) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[326])))
	V = l2 + -1
	if V == 0 {
		ad = U
		goto i
	}
	y = l1 + 1
	z = U
	W = V
	goto E
G:
	if n == 0 {
		ad = o
		goto i
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if ac < -64 {
		n = n + -1
		Z = o
		aa = ac
		A = A + 1
		goto F
	}
	goto b
	goto b
}
func Fn25640(m *base.Module, l0 float64, l1 int32) float64 {
	var a, c, f, g, h, i int64
	var b, j, k, d, l, n, o int32
	var e float64
	if base.F64_ne(l0, l0) != 0 {
		e = l0
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	if 9218868437227405312 <= uint64(a&9223372036854775807) {
		e = l0
		goto a
	}
	c = a & int64(-9223372036854775807-1)
	f = a << 1
	g = int64(uint64(f) >> 53)
	if g == 0 {
		goto b
	}
	b = base.I32_wrap_i64(g)
c:
	if l1 < 0 {
		goto d
	}
	if l1 <= 2046-b {
		goto e
	}
	return base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), l0)
f:
	return base.F64_reinterpret_i64(a - base.I64_extend_i32_u(d)<<52)
a:
	return e
b:
	b = 11 - base.I32_wrap_i64(base.I64_clz(f))
	goto c
d:
	k = 0
	d = k - l1
	if k-b < l1 {
		goto f
	}
	if -52-b <= l1 {
		goto g
	}
	return base.F64_reinterpret_i64(c)
e:
	j = b + l1
	if !(0 < j) {
		return base.F64_reinterpret_i64(a<<(uint(base.I64_extend_i32_u(l1))%64) | c)
	}
	if !(0 < b) {
		return base.F64_reinterpret_i64(a<<(uint(base.I64_extend_i32_u(1-b))%64)&4503599627370495 | base.I64_extend_i32_u(j)<<52 | c)
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(l1)<<52 + a)
g:
	if 0 < b {
		goto h
	}
	h = 0
i:
	l = 1 - (l1 + b)
	if d < l {
		goto j
	}
	n = l
k:
	o = n + -1
	i = 1
	e = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(h|a&4503599627370495)>>(uint(base.I64_extend_i32_u(o))%64))+i)>>(uint(i)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(a) == base.I64_extend_i32_u(o&63)))^-1)), l0)
	goto a
h:
	h = 4503599627370496
	goto i
j:
	n = d
	goto k
}
