package p157

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p156"
	"math"
	"unsafe"
)

func Fn141(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, b, h, e, i, j, k, l, n, o, p, f, q int32
	c = 0
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if e != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174455
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+228)))
	Fn135(m, l0, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(k)
	f = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 16
	return
a:
	if e < 8 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174456
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+228)))
	Fn137(m, l0, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+229)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(o)
		p = *(*int32)(unsafe.Add(a, uint32(l0)+232))
		f = p + -8
		goto c
	}
b:
	return
}
func Fn441(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, c, k, l, d, n, o, e, p, q, f, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120703
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	k = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if k&c != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	if l0 == 0 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120704
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = Fn441(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120705
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = Fn441(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = n + p + 1
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return f
a:
	return 0
}
func Fn464(m *base.Module, l0 int32) {
	a := m.M
	var d, h, b, e, c, i, f, j, k, l, g, n int32
	_ = j
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 115034
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l0 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115035
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if i&16 == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115036
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	j = Fn445(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = l
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146597
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if h&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146598
	c = Fn24916(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146599
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn24891(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = Fn920(m, l0, c, l1, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
}
func Fn1340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, d, e, f, g, c, k, l, n, h int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	switch l1 + e {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113235
	c = Fn22911(m, 82591976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113236
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113237
	Fn22925(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return h
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		h = g
		goto c
	}
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto b
	}
	h = f
	goto c
a:
	return 0
}
func Fn1566(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var d, c, e, a, b, f, g, h, i float64
	var j int64
	if l2&2147483648 != 0 {
		j = l1 + 4602678819172646912
		c = base.F64_reinterpret_i64(j)
		e = base.F64_mul(c, l0)
		a = base.F64_add(e, c)
		if base.F64_lt(base.F64_abs(a), float64(1)) == 0 {
			i = a
		} else {
			if base.F64_lt(a, float64(0)) != 0 {
				b = float64(-1)
			} else {
				b = float64(1)
			}
			f = base.F64_add(a, b)
			g = base.F64_sub(base.F64_add(f, base.F64_add(base.F64_add(e, base.F64_sub(c, a)), base.F64_add(a, base.F64_sub(b, f)))), b)
			if base.F64_eq(g, float64(0)) != 0 {
				h = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
			} else {
				h = g
			}
			i = h
		}
		return base.F64_mul(i, float64(2.2250738585072014e-308))
	}
	d = base.F64_reinterpret_i64(l1 + -4544132024016830464)
	return base.F64_mul(base.F64_add(base.F64_mul(d, l0), d), float64(5.486124068793689e+303))
}
func Fn1599(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n int32
	var e int64
	_, _ = f, l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91058
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82570904)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1095216660480
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	j = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91060
	d = Fn22911(m, 82570904)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = 1095216660735
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
		l = 0
		*(*int32)(unsafe.Add(a, _consts[3])) = d
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 56538
	i = Fn22907(m, 82491528, 8192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 16
	return
}
func Fn1610(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_, _ = c, s
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2495375998976
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 82586640)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	o = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 582
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn1624(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, d, e, f, c, j, k, l, n, o, p, g, q int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e < 1 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94938
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	m.T0[n].(func(*base.Module, int32, int32, int32, int32))(m, c, f, j, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = p
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
c:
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
	return
}
func Fn1649(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, e, c, i, d, j, k, f, l, n int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i <= c {
		f = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29092
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29093
	if c < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j <= c {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+12+c))))
	f = k
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
a:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn1710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q int32
	_, _ = d, h
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 45921790328832
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = c | 1
	Fn1700(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10693
	h = Fn4163(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10694
	j = Fn1701(m, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
		q = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn1753(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, d, o, e, p, f, g, q int32
	var r int64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50999
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	Fn1749(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51001
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = Fn22924(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51003
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	o = Fn25564(m, r)
	a = m.M
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	f = l - o
	if e < f {
		goto c
	}
	g = e
d:
	return g
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = f
	goto d
}
func Fn1844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, h, d, i, c, j, k, l, n int32
	_ = f
	e = l2
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3108
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1838(m, l0, l1, l1+d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3109
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3110
	if l1 < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= l1 {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+l1<<1))) = uint16(e)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return l0
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1889(m *base.Module) {
	a := m.M
	var e, f, b, g, d, h, i, j, c, k, l, n, o, p int32
	_, _ = e, j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20882
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = Fn22911(m, 82582520)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(i)
	j = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20884
	c = Fn22911(m, 82582520)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20885
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	n = Fn25522(m, 83717320)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[10])) = n
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn2162(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, i, j, d, k, l, n int32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l1 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11
	g = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&1 != 0 {
		goto c
	}
	Fn2616(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn2161(m, l0, l1, j, h, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
b:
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
	return
}
func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, b, f, g, d, h, i, j, k int32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l1 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l2 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	d = Fn2516(m, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn2161(m, l0, l1, 0, g, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
b:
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
	return
}
func Fn2189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1765231558658
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn5098(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 413
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn5061(m, c, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 415
	if d == e {
		goto b
	}
	k = Fn5022(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 430
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn5098(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 432
	if c == 0 {
		goto b
	}
	d = Fn5061(m, c, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 434
	if d == e {
		goto b
	}
	k = Fn5020(m, d, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 441
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82664296)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 442
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3867(m, c, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 443
	d = Fn3870(m, c, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 445
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	l = Fn3869(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn2452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, f, d, k, l, n, e, o int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36370
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn2453(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36371
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = 1
	d = Fn2453(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c|d == 0 {
		e = f
		goto b
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = Fn1736(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = f
		goto b
	}
c:
	e = 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return e
a:
	return 0
}
func Fn2669(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160501
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82571160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160502
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = Fn3430(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return p
	}
a:
	return 0
}
func Fn2740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 20935
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82618504)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20936
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn4153(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20937
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn2804(m, c, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20938
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn2741(m, l0, l1, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn2753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, e, f, g, l, n, o, p, h, c, d, q, r int32
	var s int32
	_, _ = i, q
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 != 0 {
		goto c
	}
	e = 21222
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 0 {
		c = f
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		c = g
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21221
	l = Fn25510(m, 82617128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn22907(m, l, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = o
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = Fn2742(m, l0, c, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		goto d
	}
	c = h
	d = 21223
	goto a
b:
	return
}
func Fn3071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k int32
	var l, n int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53181
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	l = Fn3072(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53183
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53184
	h = Fn2857(m, l, n)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return h
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3093(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_, _ = e, l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52544
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82645600)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52545
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52546
	d = Fn22911(m, 82645600)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52547
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3393(m, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		*(*int32)(unsafe.Add(a, _consts[14])) = d
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn3096(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, c, w, d, x, e, y, f, g, n, o, h, p int32
	var z, i, j, q, r, k, l, s, A, B, C, D, E int32
	_, _, _ = t, y, z
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52538
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	c = Fn1944(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52540
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 < d {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	e = d<<2 + x
	if e != 0 {
		goto e
	}
d:
	if d != 0 {
		l = d
		goto a
	}
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	g = f & 2147483647
	if g != 0 {
		goto f
	}
	n = f | 2
g:
	*(*int32)(unsafe.Add(a, _consts[15])) = n
	o = 1
	if uint32(o) < uint32(g) {
		goto h
	}
	h = o
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	s = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52541
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52542
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	B = Fn1741(m, A)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return B ^ s
	}
b:
	return 0
c:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = l
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p != 0 {
		l = p
		goto a
	}
	z = 0
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	j = i & 2147483647
	if j != 0 {
		goto k
	}
	q = i | 2
l:
	*(*int32)(unsafe.Add(a, _consts[15])) = q
	r = 1
	if uint32(r) < uint32(j) {
		goto m
	}
	k = r
n:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	l = k
	goto a
f:
	n = f + 1
	goto g
h:
	h = g
	goto i
k:
	q = i + 1
	goto l
m:
	k = j
	goto n
}
func Fn3189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	var o, p int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 53199
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn22911(m, 82631776)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h + l1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn3210(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, e, c, h, i, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) < 4 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53312
	c = Fn22911(m, 82587408)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn1605(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53314
	Fn22925(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[17])))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return n
a:
	return 0
}
func Fn3388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 390476951715840
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[19]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = c | 1
	Fn3387(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn3443(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	_, _, _ = c, f, h
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if 9 < l2 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193026
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193027
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	f = Fn1626(m, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193029
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
d:
	h = Fn1751(m, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193029
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	goto d
a:
	return
}
func Fn3466(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, f, c, l, g, h, d, n, i, e, o, p int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 11686606012417
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2722
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < 1 {
		goto d
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32((c+15)&-4)))
	if h == g {
		e = g
		goto a
	}
	d = h
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto f
	}
	e = d
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return e
d:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = 0
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		d = i
		goto e
	}
	goto g
b:
	return 0
}
func Fn3478(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, c, i, j, k, l, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15389
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	Fn3480(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15391
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return n
}
func Fn3480(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, e, c, h, i, j, d, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 66138201391105
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == i {
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15400
	d = Fn22911(m, 82650384)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15402
	Fn22925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn3529(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, e, c, h, i, j, d, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 251912716812289
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == i {
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 58654
	d = Fn22911(m, 82650384)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58655
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58656
	Fn22925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn3536(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2777
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+104))
	c = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2779
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+116))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return p
}
func Fn3589(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, x, b, f, c, g, h, i, d, j, k, l, n, o, p, q int32
	var r, s, t, u, y, v, w, z int32
	e = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39500814221313
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		Fn22909(m)
		a = m.M
		z = m.ExcPending
		if z != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if g < 1 {
			v = e
			w = f
		} else {
			h = g
			i = 0
			d = (c + 15) & -4
			for {
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9199
				j = *(*int32)(unsafe.Add(a, uint32(d)))
				k = 1431655765
				l = int32(uint32(j)>>1)&k + j&k
				n = 858993459
				o = int32(uint32(l)>>2)&n + l&n
				p = 117901063
				q = int32(uint32(o)>>4)&p + o&p
				r = 983055
				s = int32(uint32(q)>>8)&r + q&r
				t = int32(uint32(s)>>16) + s&31 + i
				u = h + -1
				if u != 0 {
					h = u
					i = t
					d = d + 4
					continue
				}
				break
				break
			}
			y = *(*int32)(unsafe.Add(a, uint32(b)+12))
			v = t
			w = y
		}
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return v
	}
}
func Fn3606(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, e, c, i, d, j, k, f, l, n int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == i {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19523
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19524
	if c < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j <= c {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+c<<2)))
	f = k
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
a:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn3618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3261
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn3619(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3262
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3263
	if l1 < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h <= l1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return i
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87099
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn3680(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87100
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87101
	if l1 < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h <= l1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return i
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3691(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n int32
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 86650
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn4153(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86651
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 86652
	d = Fn4275(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 86653
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	Fn3692(m, l0, d, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn3912(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, e, d, k, f, g, h, l int32
	var n, c float32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 11639361372161
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		Fn22909(m)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*float32)(unsafe.Add(a, uint32(l0)+28))
		k = *(*int32)(unsafe.Add(a, uint32(d)+8))
		c = base.F32_mul(n, base.F32_convert_i32_s(k))
		if base.F32_lt(base.F32_abs(c), float32(2.1474836e+09)) == 0 {
			if base.F32_gt(c, float32(0)) != 0 {
				f = 2147483647
			} else {
				f = -2147483648
			}
			if base.F32_ne(c, c) != 0 {
				g = 0
			} else {
				g = f
			}
			h = g
		} else {
			h = base.I32_trunc_sat_f32_s(c)
		}
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		m.G0 = b + 32
		return
	}
}
func Fn3941(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, e, c, h, i, j, d, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 243546120519681
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h == i {
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56706
	d = Fn22911(m, 82650384)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56707
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56708
	Fn22925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn3974(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, e, d, k, f, g, h, l int32
	var n, c float32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 230755707912193
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		Fn22909(m)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*float32)(unsafe.Add(a, uint32(l0)+16))
		k = *(*int32)(unsafe.Add(a, uint32(d)+8))
		c = base.F32_mul(n, base.F32_convert_i32_s(k))
		if base.F32_lt(base.F32_abs(c), float32(2.1474836e+09)) == 0 {
			if base.F32_gt(c, float32(0)) != 0 {
				f = 2147483647
			} else {
				f = -2147483648
			}
			if base.F32_ne(c, c) != 0 {
				g = 0
			} else {
				g = f
			}
			h = g
		} else {
			h = base.I32_trunc_sat_f32_s(c)
		}
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
		m.G0 = b + 32
		return
	}
}
func Fn4002(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, e, d, k, f, g, h, l int32
	var n, c float32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 55667071123457
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		Fn22909(m)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*float32)(unsafe.Add(a, uint32(l0)+28))
		k = *(*int32)(unsafe.Add(a, uint32(d)+8))
		c = base.F32_mul(n, base.F32_convert_i32_s(k))
		if base.F32_lt(base.F32_abs(c), float32(2.1474836e+09)) == 0 {
			if base.F32_gt(c, float32(0)) != 0 {
				f = 2147483647
			} else {
				f = -2147483648
			}
			if base.F32_ne(c, c) != 0 {
				g = 0
			} else {
				g = f
			}
			h = g
		} else {
			h = base.I32_trunc_sat_f32_s(c)
		}
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		m.G0 = b + 32
		return
	}
}
func Fn4006(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, f, c, l, g, h, d, n, i, e, o, p int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 55705725829121
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12971
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < 1 {
		goto d
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32((c+15)&-4)))
	if h == g {
		e = g
		goto a
	}
	d = h
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto f
	}
	e = d
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return e
d:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = 0
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		d = i
		goto e
	}
	goto g
b:
	return 0
}
func Fn4026(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, e, c, h, i, j, d, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 249318556565505
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h == i {
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 58050
	d = Fn22911(m, 82650384)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58052
	Fn22925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn4092(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, e, c, h, i, j, d, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 172825189023745
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h == i {
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40240
	d = Fn22911(m, 82650384)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40241
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40242
	Fn22925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn4135(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, e, c, h, i, j, d, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 667811579953153
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(h < i) {
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 155488
	d = Fn22911(m, 82650384)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155490
	Fn22925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn4359(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, e, n, d, o, p int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 672536043978753
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+224))
	e = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156588
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = Fn22911(m, 82684760)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn4394(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, e, d, k, f, g, h, l int32
	var n, c float32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34510062223361
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		Fn22909(m)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*float32)(unsafe.Add(a, uint32(l0)+28))
		k = *(*int32)(unsafe.Add(a, uint32(d)+8))
		c = base.F32_mul(n, base.F32_convert_i32_s(k))
		if base.F32_lt(base.F32_abs(c), float32(2.1474836e+09)) == 0 {
			if base.F32_gt(c, float32(0)) != 0 {
				f = 2147483647
			} else {
				f = -2147483648
			}
			if base.F32_ne(c, c) != 0 {
				g = 0
			} else {
				g = f
			}
			h = g
		} else {
			h = base.I32_trunc_sat_f32_s(c)
		}
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		m.G0 = b + 32
		return
	}
}
func Fn4497(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9451
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82690712)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9452
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4486(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9453
	d = Fn4488(m, c, 32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	l = Fn4488(m, d, 9)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn4507(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9456
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82690712)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4486(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9458
	d = Fn4487(m, c, 0, 31)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9460
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	l = Fn4488(m, d, 127)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn4513(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9441
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn4491(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9443
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn4487(m, c, 33, 64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9445
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn4487(m, d, 91, 96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9447
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = Fn4487(m, e, 123, 126)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
}
func Fn4516(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9476
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82693280)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9477
	Fn4466(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9479
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
a:
	return 0
b:
	Fn3665(m, d, 0, 2048)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn4619(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9405
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82690712)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4486(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9407
	d = Fn4487(m, c, 9, 13)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	l = Fn4488(m, d, 32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn4657(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, k, b, l, e, f, g, h, i, j, n, c, o int32
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l0&1 == d {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[21]))
	if e != 0 {
		c = e
		goto a
	}
	g = 82704568
	h = 89436460
	i = 14886
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = Fn22911(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	c = j
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 16
	return c
b:
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	if f != 0 {
		c = f
		goto a
	}
	g = 82704824
	h = 89436464
	i = 14887
	goto c
d:
	return 0
}
func Fn4689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9136
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+128))
	m.T0[n].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn4693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9297
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+128))
	m.T0[n].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn4741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38446
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Fn4814(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38447
	if l1 != 0 {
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
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38448
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn1573(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	m.G0 = b + 32
	return
}
func Fn4746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, i, c, j, k, l, n, o, p, q int32
	_ = f
	d = l1
	e = l2
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4468
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn4466(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4469
	c = Fn22911(m, 82654536)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4470
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3661(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, d, i, j, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3889
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	Fn5002(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3890
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3891
	d = l1 << 1
	if d < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i <= d {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return j
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38499
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82654536)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3661(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38501
	Fn3663(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 166507292131328
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18266495909888
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn4668(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38770
	h = Fn1919(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn1917(m, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(j)
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2372
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = Fn5097(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2373
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn5068(m, b, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2374
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return c
}
func Fn5350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160374
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82743896)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160375
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = Fn22911(m, 82744152)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = base.I32_div_s(c-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn5358(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var e, f, b, c, g, d, h, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 822512006987777
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191507
	if c < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(h <= c) {
		*(*float64)(unsafe.Add(a, uint32((d+19)&-8+c<<3))) = l1
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 32
		return 1
	}
c:
	Fn22930(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn5485(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if g != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134079
	Fn5486(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134080
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	j = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134081
	Fn1770(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
c:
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
	return
}
func Fn5544(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, i, c, j, d, e, k, g, l, n int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 450872781832193
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		g = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104978
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g = k
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return g
a:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn5545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 415623985233921
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = Fn3625(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96771
	d = Fn22911(m, 82573472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96772
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96773
	Fn22925(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	return
}
func Fn5778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73023033966593
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 73018738999297
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == e {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17004
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto a
	}
	Fn17633(m, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 48
	return
a:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn5828(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, e, c, j, k, d, l, n, o, p, f, g, q int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 451031695622145
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if j == 0 {
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105017
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == k {
		goto a
	}
	l = Fn17649(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
	g = l
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return g
a:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = e
	g = p
	goto d
b:
	return 0
}
func Fn5845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, b, h, c, d, f, i, j, k, l int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137762
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137763
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137765
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto a
	}
	i = Fn1714(m, c, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return i
a:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn5928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, c, f, k, l, g, n, h, o, d int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452620833521665
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == i {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c == f {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = k
d:
	if c == h {
		goto e
	}
	d = 0
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l != g {
		h = g
		goto d
	}
	d = 1
	goto a
f:
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = base.B2i32(o == f)
	goto a
}
func Fn5978(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68842
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68843
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[24])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6049(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106051
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82771296)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106052
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if i&1 != 0 {
		goto b
	}
	Fn12513(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106053
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn6063(m, c, l0, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105980
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn6048(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105981
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105982
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6139(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72365
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[29])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6156(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 73553
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[31])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6163(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74247
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74248
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[34])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6167(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74394
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74395
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[37])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, e, o, f, d, p, q, r, g, s int32
	var t, u, v, w int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 158024
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 82797184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158026
	if l1 != 0 {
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
	e = Fn6753(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158027
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	g = 2048
	s = base.I32_div_s(c-r, g)
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(d)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = base.I32_div_s(c-u, g)
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
}
func Fn6249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, d, h, c, i, j, k, l, n, o, e, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l2 == f {
		goto b
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(h)
b:
	if l1 == 0 {
		e = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157971
	c = Fn6243(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = o
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return
d:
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
	return
}
func Fn6719(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190415
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82648584)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190416
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3962(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto c
	}
	j = Fn3472(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return c
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6766(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64) {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i, j float64
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 819677328572416
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190847
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 819660148703232
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn13485(m, l0, i, j)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l4
		*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l3
		*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn6873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201471
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82645600)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201472
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201473
	Fn6874(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194052
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn6999(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194053
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194054
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+120))
	m.T0[k].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
}
func Fn7010(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k int32
	var l float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 782766379630593
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	d = Fn13616(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182254
	if e != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return base.F64_add(l, float64(-6))
	}
a:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn7053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, b, g, c, h, i, j, k, e, l, n int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 187898
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187900
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = Fn9669(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		e = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187901
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn6079(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return e
b:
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
}
func Fn7136(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	_ = l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202157
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202158
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3617(m, c, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202160
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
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
	l = Fn3413(m, c, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return c
}
func Fn7149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, e, l, n int32
	var o, p float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 880232072478721
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto b
	}
	c = Fn6611(m, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204946
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.F64_eq(o, float64(2.2250738585072014e-308)) != 0 {
		e = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 204948
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	j = Fn1980(m, p)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return e
b:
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
}
func Fn7175(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	_ = l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202295
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202296
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3617(m, c, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202298
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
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
	l = Fn3413(m, c, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return c
}
func Fn7226(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k int32
	var l float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 834026814308353
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	d = Fn13616(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194188
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194189
	if e != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return base.F64_add(l, float64(-6))
	}
a:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn7370(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k int32
	var l float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 825806246903809
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	d = Fn13616(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192275
	if e != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return base.F64_add(l, float64(-6))
	}
a:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn7389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, p, q int32
	var d float64
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 900972469551104
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4617315517961601024
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209775
	d = float64(0)
	j = Fn13749(m, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 16
	return
}
func Fn7634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169241
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82835864)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if i&1 != 0 {
		goto b
	}
	Fn6631(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169243
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn7635(m, c, l1, l2, k, d, l0, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn7682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, d, p, q int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190454
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+232))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190455
	n = Fn12186(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = n
		goto d
	}
a:
	return 0
}
func Fn7683(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l0 != c {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190456
	d = Fn22911(m, 82587408)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190458
	Fn22925(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190459
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3705(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
a:
	return 0
}
func Fn7818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124085
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82839008)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124086
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(c-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l4
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
}
func Fn7829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, e, f, g, b, h, c, i, j, k, l, n, o int32
	_ = f
	d = l2
	e = l3
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 587560116027392
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = *(*int32)(unsafe.Add(a, _consts[40]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = c | 1
	Fn7830(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 16
	return
b:
	return
}
func Fn7852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, e, j, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130667
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 82841920)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130670
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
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
a:
	return 0
b:
	k = Fn4159(m, d, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return k
}
func Fn7970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, d, c, j, k, l, n, o, p, q, e, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 565681552621569
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 0 {
		goto b
	}
	d = 60476
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn1709(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131709
	l = Fn1709(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = base.I32_rem_s(l1-l, int32(26))
	e = o + 65
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return e
b:
	d = 60472
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131710
	p = Fn1702(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = p
		goto e
	}
a:
	return 0
}
func Fn8048(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79007
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79008
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[44])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8050(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79181
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[47])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8083(m *base.Module, l0 int32, l1 float64, l2 int32) float64 {
	a := m.M
	var f, g, b, h, i, j int32
	var c, d, k, l, e float64
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 589720484577280
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = base.F64_convert_i32_s(l2)
	d = base.F64_mul(l1, c)
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137306
	if l0 == 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = base.F64_add(base.F64_mul(base.F64_div(l1, float64(5)), c), k)
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return e
a:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137307
	if l0 == 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = base.F64_add(base.F64_div(d, float64(5)), l)
	goto c
d:
	return float64(0)
}
func Fn8268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, d, j, e, c, f, g, k, l, n int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 565672962686977
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j != 0 {
		goto b
	}
	e = 89437728
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131707
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = base.I32_rem_s(l1, f)
	if g|f <= -1 {
		goto e
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+g<<1))))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return k
b:
	e = 89437724
	goto c
e:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
}
func Fn8292(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80472
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80473
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[50])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8347(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64496
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[53])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8353(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 63032
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[56])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8484(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 63076
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[59])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8509(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 69375
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 69376
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[60])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8733(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, o, e, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 257431749787649
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn5691(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59939
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-1567) < 2 {
		e = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return e
c:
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
}
func Fn8837(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 84241
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[61]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = e | 1
	Fn8838(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 84242
	c = Fn22911(m, 82679816)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 84243
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4241(m, c, l0, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn9091(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68051
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68052
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[65])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9102(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 67688
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 67689
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[68])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9379(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, c, d, h, e, k, l, n, o, p, f, g, q int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 69196218105857
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h != 0 {
		f = c
		g = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto c
	}
	f = c
	g = 0
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = *(*int32)(unsafe.Add(a, _consts[69]))
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	n = Fn17683(m, e, k, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		f = p
		g = n
		goto a
	}
d:
	return 0
}
func Fn9491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 170455
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+100))
	c = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return p
}
func Fn9633(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 103983
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	c = Fn22911(m, 82921216)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103984
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = Fn1980(m, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[4]))
		n = *(*int32)(unsafe.Add(a, _consts[5]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn9854(m *base.Module, l0 int32, l1 float64, l2 int32) float64 {
	a := m.M
	var n, o, c, e, p, f, q int32
	var g, b, d, h, i, j, k, l float64
	n = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 582225766645760
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if l2 == n {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	if base.F64_ne(g, float64(0)) != 0 {
		goto d
	}
	b = float64(30)
	d = base.F64_mul(l1, float64(0.25))
	if base.F64_ne(b, b) != 0 {
		i = b
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), b), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto a
	}
	j = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	l = j
	f = p
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = c + 16
	return l
c:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = float64(3)
	l = base.F64_add(base.F64_add(g, k), k)
	f = e
	goto f
b:
	j = i
	goto e
a:
	if base.F64_ge(b, d) != 0 {
		goto h
	}
	h = d
i:
	i = h
	goto b
h:
	h = b
	goto i
g:
	return float64(0)
}
func Fn9983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e, b, f, d, g, h, i, j int32
	var k float64
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185526
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l3 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185527
	if l2 == 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185528
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = Fn13819(m, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185529
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn13818(m, l2, l1, l0, k, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return
b:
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
}
func Fn10078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 5614
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82943656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5615
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if i&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5616
	d = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn5498(m, c, l2, d, l3, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn10091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, j, k, l, n, e, o int32
	var f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 173806
	d = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = float64(0)
	Fn13485(m, d, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = d
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn10061(m, c, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = l
		goto c
	}
a:
	return 0
}
func Fn10153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, e, i, j, k, c, d, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 69859
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if i&e != 0 {
		goto c
	}
	Fn10151(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 69861
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto b
	}
	d = Fn5061(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 69863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = Fn5022(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10179(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64686
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64687
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64688
	n = *(*int32)(unsafe.Add(a, _consts[77]))
	o = Fn5098(m, n)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = o
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l, n, o int32
	_, _ = e, j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99501
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 82958664)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99503
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = Fn3413(m, d, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99504
	l = Fn8460(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn10307(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163268
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163269
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4622945017495814144
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10332(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4626322717216342016
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163221
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163222
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10370(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, p int32
	var q, d, e float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 702119778713601
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+132))
	q = m.T0[l].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.G0 = b + 32
	d = base.F64_add(q, float64(12))
	if p != 0 {
		goto c
	}
	e = d
d:
	return e
a:
	return float64(0)
c:
	e = base.F64_add(d, float64(15))
	goto d
}
func Fn10456(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, e, f, i, c, j, k, l, d int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch i + -2 {
	case 0:
		goto c
	default:
	case 2:
		d = e
		goto a
	case 6:
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 159017
	c = Fn22911(m, 82591976)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159018
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159019
	Fn22925(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return d
c:
	d = 2
	goto a
d:
	d = 3
	goto a
b:
	return 0
}
func Fn10485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 58828
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 83102656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58829
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2&1 != 0 {
		d = float64(51.96152422706631)
	} else {
		d = float64(0)
	}
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(l2), float64(60)), float64(1.5))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(l1), float64(103.92304845413263)), d)
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return c
}
func Fn10486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, c, s, h, t, u, f, v, w, g, x, y int32
	var b, z, i, j, A, B, C, D, d, E, k, l, F, G, H, I float64
	var e, p float64
	var n, o int64
	_ = q
	q = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 58884
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	h = Fn22911(m, 83102656)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 58885
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	b = base.F64_mul(base.F64_convert_i32_s(l1*60+30), float64(0.017453292519943295))
	u = m.G0
	f = u - 16
	m.G0 = f
	n = int64(uint64(base.I64_reinterpret_f64(b))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			d = base.F64_sub(b, b)
		} else {
			v = Fn25643(m, b, f)
			a = m.M
			i = *(*float64)(unsafe.Add(a, uint32(f)+8))
			j = *(*float64)(unsafe.Add(a, uint32(f)))
			switch v & 3 {
			default:
				A = Fn25647(m, j, i, 1)
				a = m.M
				d = A
			case 1:
				B = Fn25648(m, j, i)
				a = m.M
				d = B
			case 2:
				C = Fn25647(m, j, i, 1)
				a = m.M
				d = base.F64_neg(C)
			case 3:
				D = Fn25648(m, j, i)
				a = m.M
				d = base.F64_neg(D)
			}
		}
	} else {
		if uint64(n) < 1045430272 {
			d = b
		} else {
			z = Fn25647(m, b, float64(0), 0)
			a = m.M
			d = z
		}
	}
	m.G0 = f + 16
	w = m.G0
	g = w - 16
	m.G0 = g
	o = int64(uint64(base.I64_reinterpret_f64(b))>>32) & 2147483647
	if 1072243195 < uint64(o) {
		if 2146435071 < uint64(o) {
			e = base.F64_sub(b, b)
		} else {
			x = Fn25643(m, b, g)
			a = m.M
			k = *(*float64)(unsafe.Add(a, uint32(g)+8))
			l = *(*float64)(unsafe.Add(a, uint32(g)))
			switch x & 3 {
			default:
				F = Fn25648(m, l, k)
				a = m.M
				e = F
			case 1:
				G = Fn25647(m, l, k, 1)
				a = m.M
				e = base.F64_neg(G)
			case 2:
				H = Fn25648(m, l, k)
				a = m.M
				e = base.F64_neg(H)
			case 3:
				I = Fn25647(m, l, k, 1)
				a = m.M
				e = I
			}
		}
	} else {
		if uint64(o) < 1044816030 {
			e = float64(1)
		} else {
			E = Fn25648(m, b, float64(0))
			a = m.M
			e = E
		}
	}
	m.G0 = g + 16
	p = float64(60)
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_mul(d, p)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_mul(e, p)
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = c + 32
	return h
}
func Fn10541(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44311177592833
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+116))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10318
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		o = *(*int32)(unsafe.Add(a, uint32(d)+20))
		m.G0 = b + 32
		return o + k*10
	}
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
a:
	return 0
}
func Fn10655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, e, n, o, p int32
	_, _ = f, k
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 58039
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58040
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l1 < 1 {
		goto b
	}
	d = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58041
	k = Fn1586(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = d + -1
	if e != 0 {
		d = e
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58042
	n = Fn1573(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
}
func Fn10669(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_, _ = e, l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18153
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82686584)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18154
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4392(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18155
	d = Fn22911(m, 82646704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18156
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		*(*int32)(unsafe.Add(a, _consts[80])) = d
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10817(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, j, k, e, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75701
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[81]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = d | 1
	Fn10830(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75702
	j = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if j&1 != 0 {
		goto c
	}
	Fn16780(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75703
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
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
func Fn10826(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, g, d, u, e, f, h int32
	var i, j, v, k, w, x, y int32
	var z int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75555
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	p = Fn25510(m, 82575928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = t - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = u
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn3469(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, _consts[86])) = w
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10828(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75615
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82575928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75616
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn3469(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75617
	n = Fn11354(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[89])) = n
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10834(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75881
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75882
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[90])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11301(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = l
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156822
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn12062(m, float64(3))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156823
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156824
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+192))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
}
func Fn11469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 86468
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l2 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	i = *(*int32)(unsafe.Add(a, _consts[91]))
	c = Fn390(m, l2, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86470
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn11768(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86471
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = Fn10689(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
}
func Fn11701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	var k, l, n, o int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169658
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 != 0 {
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
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169659
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83024872)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn11700(m, c, l*k, n*o)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn11718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 732459427692546
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, _consts[92]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = c | 1
	Fn11694(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170540
	if l1 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170541
	j = Fn11703(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	if j < l {
		goto d
	}
	d = l1
e:
	return d
d:
	d = l2
	goto e
}
func Fn11778(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106093
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	d = Fn2906(m, l0, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106095
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn11777(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106097
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	j = Fn11779(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return j
b:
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
}
func Fn11840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k, l, n, o int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 430493162012674
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100234
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+100))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return k
a:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn11881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, o, e, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191057325195265
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn3618(m, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967283 < uint32(l+-1559) {
		e = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return e
c:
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
}
func Fn11886(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, o, e, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521756922085377
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn3478(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121482
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967283 < uint32(l+-1559) {
		e = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return e
c:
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
}
func Fn11966(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if g == 34 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44366
	h = *(*int32)(unsafe.Add(a, _consts[93]))
	c = Fn11971(m, l0, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44368
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44369
	k = Fn11967(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
a:
	return 0
}
func Fn11968(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, d, h, c, i, j, k, l, n, o, p, e, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h != 0 {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44429
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44430
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = p
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q + -1
	m.G0 = b + 32
	return
a:
	return
}
func Fn12010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j int32
	var k, l, n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125082
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125083
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	l = Fn12014(m, l0, k)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125084
	n = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	c = Fn22911(m, 83102656)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125085
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = n
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = l
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn12012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i, j, k, l, n, o float64
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 398195007946752
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l1 == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92713
	if l2 == 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92714
	if l3 == 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	l = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92715
	n = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	Fn12016(m, l0, j, i, l, k, n, o)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return
a:
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn12102(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, e, j, k, c, l, d, n, o, p, f, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28728
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if j&e != 0 {
		goto a
	}
	Fn12103(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28729
	c = Fn22911(m, 82682920)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28730
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		d = 0
		n = *(*int32)(unsafe.Add(a, _consts[0]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		f = 2048
		q = base.I32_div_s(c-p, f)
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
		r = *(*int32)(unsafe.Add(a, _consts[95]))
		s = *(*int32)(unsafe.Add(a, _consts[4]))
		t = *(*int32)(unsafe.Add(a, _consts[5]))
		u = base.I32_div_s(c-t, f)
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(d)
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = *(*int32)(unsafe.Add(a, _consts[5]))
		y = base.I32_div_s(l0-x, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn12172(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = b
	*(*int32)(unsafe.Add(a, _consts[97])) = b
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	*(*int32)(unsafe.Add(a, _consts[100])) = b
	*(*int32)(unsafe.Add(a, _consts[101])) = b
	*(*int32)(unsafe.Add(a, _consts[102])) = b
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	*(*int32)(unsafe.Add(a, _consts[106])) = b
	*(*int32)(unsafe.Add(a, _consts[107])) = b
	*(*int32)(unsafe.Add(a, _consts[108])) = b
	*(*int32)(unsafe.Add(a, _consts[109])) = b
	*(*int32)(unsafe.Add(a, _consts[110])) = b
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	*(*int32)(unsafe.Add(a, _consts[112])) = b
	Fn25600(m, 83045744, 16)
	a = m.M
	return
}
func Fn12246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, d, e, c, k, l, n, f, o, p, g, h, q, r int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3733
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 == i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3736
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto c
	}
	c = l1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 2170 {
		g = c
		h = d
		goto e
	}
	f = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = f
	h = p
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = b + 32
	return q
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
	c = e
	goto d
b:
	return 0
}
func Fn12266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, f, k, l, c, n, d, e, o int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3758
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3759
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	k = Fn12263(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3760
	c = Fn22911(m, 83047504)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3761
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		d = 255
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
		e = (d - k) & d
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn12284(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l int32
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 381904196993025
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 381887017123840
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	g = *(*int32)(unsafe.Add(a, _consts[113]))
	c = Fn12283(m, d, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88920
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = b + 48
	return l
}
func Fn12312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, e, c, j, d, k, l, n, f, g, o int32
	_ = k
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l2 == h {
		f = l0
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93500
	c = Fn12302(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93501
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93503
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	k = Fn3830(m, d, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = c
	g = n
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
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
func Fn12323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p, q, r int32
	var s int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+180))
	c = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22047
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22048
	q = Fn12228(m, l<<16&16711680|n<<24|o<<8&65280|p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return q
}
func Fn12381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1065353216
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82359
	i = Fn12382(m, l1, float32(1))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 16
	return
}
func Fn12508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&16382 != 5790) & (base.B2i32(uint32(a+-1932) < 6351) & base.B2i32(uint32(a+-1951) < 4294967279) & (base.B2i32(uint32(a+-1959) < 4294967290) & base.B2i32(uint32(a+-1981) < 4294967276)) & (base.B2i32(uint32(a+-4273) < 4294965010) & base.B2i32(uint32(a+-5788) < 4294965783))) & (base.B2i32(uint32(a+-6557) < 4294966533) & base.B2i32(uint32(a+-6871) < 4294966984)) & (base.B2i32(uint32(a+-7203) < 4294966966) & base.B2i32(uint32(a+-7249) < 4294967252)) & (base.B2i32(uint32(a+-7453) < 4294967094) & base.B2i32(uint32(a+-7799) < 4294966952)) & (base.B2i32(uint32(a+-7805) < 4294967294) & base.B2i32(uint32(a+-7963) < 4294967140)) & (base.B2i32(uint32(a+-8211) < 4294967054) & base.B2i32(uint32(a+-8279) < 4294967230)) & 1
}
func Fn12602(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l, n int32
	var o, p float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 803687165329409
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187125
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+140))
	o = m.T0[j].(func(*base.Module, int32, int32, float64) float64)(m, c, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	m.G0 = b + 32
	return base.F64_sub(o, p)
a:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn12603(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l, n int32
	var o, p float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 803700050231297
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187128
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+188))
	o = m.T0[j].(func(*base.Module, int32, int32, float64) float64)(m, c, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	m.G0 = b + 32
	return base.F64_add(o, p)
a:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn12648(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, e, j, k, l, n int32
	var o float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 823220676591618
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	e = Fn15060(m, c, d, o)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191672
	k = Fn13745(m, e, float64(1), float64(0))
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
a:
	return 0
}
func Fn12894(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181015
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83060856)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181016
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = Fn3469(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return p
	}
a:
	return 0
}
func Fn13054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j int32
	var k float64
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 175177
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l3 == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175178
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l2 == 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175179
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	Fn13818(m, l2, l1, d, k, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn13132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p, q int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185796
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+180))
	c = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185799
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(c)+8))
		l = *(*int32)(unsafe.Add(a, uint32(c)+20))
		n = *(*int32)(unsafe.Add(a, uint32(c)+12))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return k<<16&16711680 | l<<24 | n<<8&65280 | o
	}
b:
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
}
func Fn13156(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103720
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83086968)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103721
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13138(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103722
	d = Fn13139(m, c, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103724
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	l = Fn13140(m, d, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn13180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156577
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	Fn1660(m, l0, int32(uint32(l1)>>24))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156579
	Fn1660(m, l0, int32(uint32(l1)>>16))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156580
	Fn1660(m, l0, int32(uint32(l1)>>8))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156581
	Fn1660(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13217(m *base.Module, l0 int32, l1 float64, l2 float64) {
	c := m.M
	var j, d, e, f, k, g, h, i int32
	var a, b float64
	j = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	if base.F64_gt(l1, base.F64_convert_i32_s(j)) == 0 {
	} else {
		a = base.F64_add(l1, float64(1))
		if base.F64_lt(base.F64_abs(a), float64(2.147483648e+09)) == 0 {
			if base.F64_gt(a, float64(0)) != 0 {
				d = 2147483647
			} else {
				d = -2147483648
			}
			if base.F64_ne(a, a) != 0 {
				e = 0
			} else {
				e = d
			}
			f = e
		} else {
			f = base.I32_trunc_sat_f64_s(a)
		}
		*(*int32)(unsafe.Add(c, uint32(l0)+44)) = f
	}
	k = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	if base.F64_gt(l2, base.F64_convert_i32_s(k)) == 0 {
	} else {
		b = base.F64_add(l2, float64(1))
		if base.F64_lt(base.F64_abs(b), float64(2.147483648e+09)) == 0 {
			if base.F64_gt(b, float64(0)) != 0 {
				g = 2147483647
			} else {
				g = -2147483648
			}
			if base.F64_ne(b, b) != 0 {
				h = 0
			} else {
				h = g
			}
			i = h
		} else {
			i = base.I32_trunc_sat_f64_s(b)
		}
		*(*int32)(unsafe.Add(c, uint32(l0)+48)) = i
	}
	return
}
func Fn13273(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var e, g, b, h, c, i, j, d, f, k, l, n, o, p int32
	_, _ = i, l
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 798318456209410
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	i = Fn3413(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185874
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = Fn1980(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185876
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	l = Fn3413(m, d, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn13380(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28694
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82571160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = Fn3430(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return p
	}
a:
	return 0
}
func Fn13382(m *base.Module) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_, _ = f, l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28704
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[114]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = e | 1
	Fn13382(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28705
	c = Fn22911(m, 83099008)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28706
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4058(m, c, 16, float32(0.75), 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		*(*int32)(unsafe.Add(a, _consts[115])) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, d, c, i, j, k, l, n, o, p, q, e, f int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l1 != 0 {
		goto a
	}
	e = d
	f = l0
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28710
	c = Fn22911(m, 83100184)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(c-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		e = q
		f = c
		goto b
	}
	return 0
}
func Fn13583(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var g, h, b, d, c, i, j, k, e, f int32
	var l, n float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if base.F64_ne(l1, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto a
	}
	e = d
	f = l0
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
a:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41817
	c = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41818
	l = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn13485(m, c, base.F64_add(l1, l), base.F64_add(l2, n))
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = k
		f = c
		goto b
	}
c:
	return 0
}
func Fn13584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, e, n, o, p int32
	var c, d, f, g, h, q, r float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41819
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	d = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(c, c) != 0 {
		g = c
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto a
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41820
	q = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	r = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = Fn22911(m, 83101624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41821
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13485(m, e, h, base.F64_add(r, q))
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return e
	}
b:
	return 0
c:
	h = g
	goto e
a:
	if base.F64_ge(c, d) != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto c
f:
	f = c
	goto g
}
func Fn13586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, e, n, o, p int32
	var c, d, f, g, h, q, r float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41827
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	d = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	if base.F64_ne(c, c) != 0 {
		g = c
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto a
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41828
	q = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = Fn22911(m, 83101624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41829
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13485(m, e, base.F64_add(r, q), h)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return e
	}
b:
	return 0
c:
	h = g
	goto e
a:
	if base.F64_ge(c, d) != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto c
f:
	f = c
	goto g
}
func Fn13587(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var k, l, b, f, c, n, o, p, g, h int32
	var d, e, i, j float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_gt(e, l1) == k {
		goto b
	}
	if base.F64_gt(d, l2) != 0 {
		g = l0
		h = f
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41830
	c = Fn22911(m, 83101624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41831
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if base.F64_lt(e, l1) != 0 {
		goto d
	}
	i = e
e:
	if base.F64_lt(d, l2) != 0 {
		goto f
	}
	j = d
g:
	Fn13485(m, c, i, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = c
	h = p
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return g
a:
	return 0
d:
	i = l1
	goto e
f:
	j = l2
	goto g
}
func Fn13682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l int32
	var n, o, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181981
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	n = Fn13680(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181982
	o = Fn13681(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181983
	c = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181984
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = float64(1)
	Fn13485(m, c, base.F64_add(o, d), base.F64_add(n, d))
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l int32
	var n, o float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179739
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn13706(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179741
	d = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179742
	n = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	Fn13485(m, d, n, o)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return d
}
func Fn13741(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n int32
	var o float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 698348797427713
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+152))
	d = m.T0[j].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162598
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		o = *(*float64)(unsafe.Add(a, uint32(d)+8))
		m.G0 = b + 32
		return base.F64_add(o, float64(6))
	}
b:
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
	return float64(0)
}
func Fn13821(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n int32
	var o, p float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 834207202934785
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+140))
	o = m.T0[j].(func(*base.Module, int32, int32, float64) float64)(m, c, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194230
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		p = *(*float64)(unsafe.Add(a, uint32(d)+8))
		m.G0 = b + 32
		return base.F64_add(o, p)
	}
b:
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
	return float64(0)
}
func Fn13822(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n int32
	var o, p float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 834220087836673
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+188))
	o = m.T0[j].(func(*base.Module, int32, int32, float64) float64)(m, c, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194233
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		p = *(*float64)(unsafe.Add(a, uint32(d)+16))
		m.G0 = b + 32
		return base.F64_sub(o, p)
	}
b:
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
	return float64(0)
}
func Fn13873(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l, n int32
	_, _ = e, j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92363
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 83102656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92366
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	j = Fn3413(m, d, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92367
	Fn13871(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
}
func Fn13913(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o int32
	_ = l
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 123924
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123925
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+184))
	c = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123926
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn13914(m, l0, c, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7575
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83121368)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if i&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7577
	d = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn5500(m, c, l2, d, l3, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, c, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 166164
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 166165
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = Fn1709(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l3 <= g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 166166
	i = Fn1703(m, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 166167
	k = Fn1706(m, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto d
	}
a:
	return 0
}
func Fn13988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 166170
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 166171
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = l3 + l2
	h = Fn1709(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c <= h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 166172
	j = Fn1703(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return d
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 166173
	l = Fn1706(m, l1, l2, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto d
	}
a:
	return 0
}
func Fn14032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, e, f, k, l, n, o int32
	var p float32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 254176164577283
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn14033(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59182
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c != 0 {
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
	p = *(*float32)(unsafe.Add(a, uint32(l0)+36))
	l = Fn14034(m, c, l1, l3, p, f, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn14044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, e, f, k, l, n, o int32
	var p float32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 254141804838915
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn14045(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59174
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c != 0 {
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
	p = *(*float32)(unsafe.Add(a, uint32(l0)+36))
	l = Fn14034(m, c, l1, l3, p, f, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn14105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_ = k
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 143131
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83131256)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143132
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn14101(m, c, l1, l2, l3, l0, l4, l5, l6)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143134
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
a:
	return 0
b:
	k = Fn3413(m, d, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn14232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, h, c, i, j, k, d, l, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40859
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if i&c != 0 {
		goto a
	}
	Fn9366(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40860
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn5500(m, l0, l1, d, k, l3)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(l0-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l2
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn14262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105665
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83139064)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105667
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3617(m, d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105668
	Fn14261(m, c, l0, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn14270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114450
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < 2 {
		goto a
	}
	if c+-1 == l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = Fn14269(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114452
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = Fn1573(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return j
c:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn14420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, d, i, j, s, t, e, u, v int32
	var f, g, c float64
	var k, l, n, h, o int64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 491713625849857
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == p {
		goto c
	}
	i = 1
	j = Fn14409(m, d, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		e = i
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_lt(f, float64(1)) != 0 {
		e = i
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114488
	k = 65535
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	g = base.F64_floor(f)
	if base.F64_ge(base.F64_sub(f, g), float64(0.5)) != 0 {
		goto d
	}
	c = g
e:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	h = base.I64_trunc_sat_f64_s(c)
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	if k < h {
		goto h
	}
	o = h
i:
	e = base.I32_wrap_i64(o)
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return e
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
a:
	return 0
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto j
	}
	l = int64(-9223372036854775807 - 1)
k:
	if base.F64_ne(c, c) != 0 {
		goto l
	}
	n = l
m:
	h = n
	goto g
d:
	c = base.F64_add(g, float64(1))
	goto e
j:
	l = 9223372036854775807
	goto k
l:
	n = 0
	goto m
h:
	o = k
	goto i
}
func Fn14434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, h, d, i, e, j, k, f, l, n int32
	c = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108631
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108632
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = Fn14408(m, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108633
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn14244(m, d, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = j
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return f
b:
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
}
func Fn14461(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, e, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108891
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108893
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[118]))
	c = Fn14408(m, d, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn1709(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = c
		goto d
	}
c:
	e = 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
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
func Fn14543(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, c, k, l, n, e, d, f, o, g, p, q int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189554086641665
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = Fn1702(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 10 {
		goto c
	}
	g = e + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
b:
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
	return
c:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(d)
	f = e + d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + d
	g = f
	goto d
}
func Fn14631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9733
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn22911(m, 83156272)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return c
}
func Fn14663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, d, c, h, i, j, k, e, l int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l1 == f {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 98209
	c = Fn22911(m, 83442056)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98210
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21184(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98212
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto c
	}
	Fn5778(m, l0, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = k
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return
c:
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
	return
}
func Fn14864(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o, p, q int32
	_, _, _ = d, j, l
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176910
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176912
	j = Fn1586(m, c, 83)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176913
	l = Fn1626(m, c, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176914
	o = Fn1573(m, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
}
func Fn14935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 131092
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn14725(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131093
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = Fn14931(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 131096
	Fn13485(m, d, base.F64_convert_i32_s(j), base.F64_convert_i32_s(l))
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn15058(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54260
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83172048)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54262
	d = Fn22911(m, 83172048)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, c, k, l, e, n, o int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7596
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l2 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7597
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = *(*int32)(unsafe.Add(a, _consts[119]))
	i = Fn1736(m, l2, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		e = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7598
	c = Fn22911(m, 83173864)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn9313(m, c, l1, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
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
func Fn15088(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o, p, q int32
	_, _, _ = d, j, l
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54292
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54293
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54294
	j = Fn1586(m, c, 32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54295
	l = Fn1586(m, c, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54296
	o = Fn1573(m, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
}
func Fn15177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j int32
	var k, l, n, o, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185634
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	c = Fn22911(m, 83101624)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185635
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = float64(10)
	Fn13485(m, c, k, base.F64_add(base.F64_add(base.F64_add(l, base.F64_add(n, o)), d), d))
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn15356(m *base.Module, l0 int32) {
	a := m.M
	var e, h, b, i, f, j, c, k, l, d, n, o, p, g, q, r int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 430110909923329
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	k = Fn1709(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k <= f {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100145
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = Fn1702(m, d, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
c:
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(g)
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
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
	return
}
func Fn15504(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l, n, o int32
	var p, q float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 808295665238017
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto b
	}
	p = Fn15477(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188198
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+100))
	q = m.T0[k].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return base.F64_add(p, q)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn15611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 111905372897280
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82687688)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26056
	l = Fn3469(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		q = *(*int32)(unsafe.Add(a, _consts[5]))
		r = base.I32_div_s(l0-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn15626(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25813
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[120]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = e | 1
	Fn15623(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25814
	c = Fn22911(m, 83202184)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25815
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn15622(m, c, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn15629(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25821
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[120]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = e | 1
	Fn15623(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25822
	c = Fn22911(m, 83202184)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25823
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn15622(m, c, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn15699(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, d, n, o int32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 681353611837441
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158641
	g = Fn21045(m, l0, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 91 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158642
	i = Fn21045(m, l0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 91 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158643
	k = Fn21045(m, l0, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = base.B2i32(k == 58)
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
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
func Fn15700(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, d, n, o int32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 681409446412289
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158654
	g = Fn21045(m, l0, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 40 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158655
	i = Fn21045(m, l0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 63 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158656
	k = Fn21045(m, l0, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = base.B2i32(k == 35)
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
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
func Fn15815(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, d, c, k, l, n, o int32
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 159845
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if h&1 != 0 {
		goto b
	}
	Fn12398(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159847
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto c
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
c:
	l = Fn12363(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn16076(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k int32
	var e, l float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168306
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83039216)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168307
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
a:
	return 0
b:
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168308
	l = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_sub(e, l)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return c
}
func Fn16087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, c, e, i, j, k, l int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182025
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182027
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto b
	}
	e = Fn13012(m, l1, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182028
	Fn16079(m, c, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return
b:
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
	return
}
func Fn16098(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, e, i, f int32
	var c, j, k, l, d, n, o, p float64
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 778299613642752
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l0 == g {
		goto d
	}
	c = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	if base.F64_ne(c, j) != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_ne(c, k) != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	if base.F64_eq(c, l) != 0 {
		goto b
	}
a:
	d = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	if base.F64_ne(d, n) != 0 {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	if base.F64_ne(d, o) != 0 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	if base.F64_eq(d, p) != 0 {
		goto b
	}
c:
	f = 0
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return f
b:
	f = 1
	goto e
d:
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn16109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, d, e, f, g, c, j int32
	var k, l, n, o, p, q, r, s float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181275
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 == 0 {
		goto b
	}
	e = 0
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_lt(k, l) == e {
		c = e
		goto a
	}
	f = 0
	n = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	o = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(n, o) == f {
		c = f
		goto a
	}
	g = 0
	p = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	q = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	if base.F64_lt(p, q) == g {
		c = g
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	s = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	c = base.F64_gt(r, s)
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn16158(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, d, i, j int32
	var k float64
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 780283888533504
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[126]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = c | 1
	Fn16080(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181675
	if l0 == 0 {
		goto b
	}
	d = 16
e:
	k = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return k
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181676
	if l0 == 0 {
		goto b
	}
	d = 8
	goto e
}
func Fn16184(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, d, i, j, k, c, l, n, e, f, o int32
	var p float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189123
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189124
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if 4294967293 < uint32(k+-7605) {
		e = l1
		f = d
		goto d
	}
	c = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = c
	f = n
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	p = *(*float64)(unsafe.Add(a, uint32(e)+32))
	m.G0 = b + 32
	return p
a:
	return float64(0)
}
func Fn16188(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, d, i, j, k, c, l, n, e, f, o int32
	var p float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189125
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189126
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if 4294967293 < uint32(k+-7605) {
		e = l1
		f = d
		goto d
	}
	c = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189126
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = c
	f = n
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	p = *(*float64)(unsafe.Add(a, uint32(e)+24))
	m.G0 = b + 32
	return base.F64_neg(p)
a:
	return float64(0)
}
func Fn16299(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, e, l, n, f, o, p int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179263
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn16285(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179265
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = Fn13631(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179266
	l = Fn16286(m, e, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return f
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
func Fn16300(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, e, l, n, f, o, p int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179267
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn16285(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179269
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = Fn13636(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179270
	l = Fn16286(m, e, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return f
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
func Fn16322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22213
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[127]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = e | 1
	Fn16323(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22214
	c = Fn22911(m, 82576512)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22215
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1710(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22216
	Fn16324(m, l0, c)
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
func Fn16325(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, e, j, c, k, l, f, n int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22218
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[127]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = e | 1
	Fn16323(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	if l0 == 0 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22219
	c = Fn22911(m, 83235008)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22220
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn16324(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = c
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return f
a:
	return 0
}
func Fn16584(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104449
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82840616)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104451
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = Fn1709(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104452
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn7802(m, c, j+2, 3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn16616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, o, e, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 248438088269825
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn3383(m, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967293 < uint32(l+-6319) {
		e = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return e
c:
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
}
func Fn16807(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59466
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59467
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[128])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16813(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61999
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62000
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[131])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16827(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61981
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61982
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[134])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16889(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61792
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61793
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[137])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16985(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, l, e, f, g, n, o int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149596
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn16984(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149598
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn7838(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149600
	f = 1
	if e < f {
		goto c
	}
	g = e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return g
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = f
	goto d
}
func Fn16986(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, l, e, f, g, n, o int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149601
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn16984(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn7838(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149605
	f = 3
	if e < f {
		goto c
	}
	g = e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return g
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = f
	goto d
}
func Fn17020(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, l, e, f, g, n, o int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148301
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn17019(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148303
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn7838(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148304
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148305
	f = 1
	if e < f {
		goto c
	}
	g = e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return g
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = f
	goto d
}
func Fn17126(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, l, e, f, g, n, o int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148717
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn17125(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148719
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn7838(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148720
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148721
	f = 1
	if e < f {
		goto c
	}
	g = e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return g
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = f
	goto d
}
func Fn17222(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, e, i, j, k, l, n int32
	var o float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 648428392546307
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = Fn17223(m, l0, d, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150976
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
	k = Fn15545(m, c, base.F64_sub(float64(-3), o))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return k
}
func Fn17236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 150453
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+180))
	c = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+112))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return p
}
func Fn17256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o int32
	var p, q, r float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 646542901903361
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	p = Fn15477(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150537
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = Fn15477(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 150539
	r = Fn17257(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn16970(m, base.F64_sub(p, q), r)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return k
b:
	Fn22909(m)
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
func Fn17265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l int32
	_ = i
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 == e {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150763
	if l1 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150764
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn17007(m, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150766
	if l0 == 0 {
		goto c
	}
	i = Fn3472(m, l0, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return
c:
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
	return
}
func Fn17282(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, e, i, j, k, l, n int32
	var o float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 648441277448195
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = Fn17223(m, l0, d, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150979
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
	k = Fn15527(m, c, base.F64_add(o, float64(9)))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return k
}
func Fn17380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n int32
	var d, o, p int64
	e = 0
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 611826681249797
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83262824)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 48
	return c
}
func Fn17570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	var p float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104564
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	c = Fn12180(m, p)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104565
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104566
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+192))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn17739(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, d, e, n, o, p int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188974266056704
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188523294490624
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	i = *(*int32)(unsafe.Add(a, _consts[140]))
	j = *(*int32)(unsafe.Add(a, _consts[141]))
	c = Fn17684(m, l0, i, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	if c != 0 {
		goto b
	}
	d = 44001
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if c != 0 {
		goto d
	}
	e = 82791248
e:
	n = Fn22911(m, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
b:
	d = 44000
	goto c
d:
	e = 82791504
	goto e
}
func Fn17855(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, b, l, e, f, n, o, p, q int32
	var c, d, g, h, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799460917510145
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == j {
		goto c
	}
	f = Fn18430(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	c = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186141
	d = Fn17503(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		h = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	i = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return i
c:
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
	return float64(0)
d:
	i = h
	goto e
b:
	if base.F64_ge(c, d) != 0 {
		goto f
	}
	g = d
g:
	h = g
	goto d
f:
	g = c
	goto g
}
func Fn17862(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, b, l, e, f, n, o, p, q int32
	var c, d, g, h, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799641306136577
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == j {
		goto c
	}
	f = Fn18545(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	c = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186183
	d = Fn17503(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		h = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	i = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return i
c:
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
	return float64(0)
d:
	i = h
	goto e
b:
	if base.F64_ge(c, d) != 0 {
		goto f
	}
	g = d
g:
	h = g
	goto d
f:
	g = c
	goto g
}
func Fn17908(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, b, l, e, f, n, o, p, q int32
	var c, d, g, h, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799821694763009
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == j {
		goto c
	}
	f = Fn18564(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	c = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186225
	d = Fn17503(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		h = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	i = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return i
c:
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
	return float64(0)
d:
	i = h
	goto e
b:
	if base.F64_ge(c, d) != 0 {
		goto f
	}
	g = d
g:
	h = g
	goto d
f:
	g = c
	goto g
}
func Fn17979(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n int32
	var o float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 762249320857601
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+152))
	d = m.T0[j].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177476
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		o = *(*float64)(unsafe.Add(a, uint32(d)+16))
		m.G0 = b + 32
		return base.F64_add(o, float64(2))
	}
b:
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
	return float64(0)
}
func Fn17981(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var i, j, b, k, l, n, e, o, p int32
	var c, d, f, g, h, q float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177482
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = Fn17503(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177483
	d = Fn17978(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		g = c
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	h = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177484
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto e
	}
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
c:
	h = g
	goto d
b:
	if base.F64_ge(c, d) != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto c
f:
	f = c
	goto g
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	q = *(*float64)(unsafe.Add(a, uint32(e)+24))
	m.G0 = b + 32
	return base.F64_add(q, base.F64_add(h, float64(4)))
}
func Fn17996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p, q int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87399
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 83255328)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87400
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = Fn17797(m, b, l1, d, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
}
func Fn18022(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q int32
	_, _ = d, k
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96897
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn5507(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96899
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = Fn5548(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[142]))
	if h != j {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96900
	k = Fn5533(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96901
	n = Fn5533(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64) {
	a := m.M
	var d, e, f, b, g, c, h, i, j, k, l, n int32
	_ = e
	d = l3
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 209585814110208
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[143]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = c | 1
	Fn18163(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return
b:
	return
}
func Fn18185(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, p, q, d, r int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if l0 == c {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88823
	g = *(*int32)(unsafe.Add(a, _consts[144]))
	h = Fn1952(m, l0, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88824
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	k = Fn2169(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88826
	n = Fn1709(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn1706(m, l0, 2, n+-2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 16
	return d
c:
	d = l0
	goto b
a:
	return 0
}
func Fn18206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k, l, n, o, p, q float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18401
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83101624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18402
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18403
	l = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn13485(m, c, base.F64_add(base.F64_add(k, l), n), base.F64_add(base.F64_add(o, p), q))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return c
}
func Fn18448(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, d, c, i, j, k, l, n, e, f, o int32
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 611444429160448
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 609490219040769
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	if c == g {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i < j {
		e = d
		f = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142364
	k = Fn18441(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = n
	f = base.B2i32(0 < k)
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 48
	return f
b:
	Fn22909(m)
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
func Fn18452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 142135
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn18437(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142137
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+116))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 142138
	Fn18453(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
a:
	return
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
func Fn19020(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n int32
	var o float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 487311284371457
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+152))
	d = m.T0[j].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113462
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		o = *(*float64)(unsafe.Add(a, uint32(d)+16))
		m.G0 = b + 32
		return base.F64_add(o, float64(10))
	}
b:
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
	return float64(0)
}
func Fn19195(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9628
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[146]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = e | 1
	Fn19193(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9629
	c = Fn19196(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto c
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
c:
	l = Fn1708(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn19242(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var y, z, b, A, B, C, n, o, p, d, D, e, q, h, i, j int32
	var c, r, s, f, k, l, t, u, E, v, w, x, F int32
	var G int64
	var H float64
	var g float32
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 127045
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	G = Fn19240(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 127046
	if l5 != 0 {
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
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 127047
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	if l6 != 0 {
		goto c
	}
	n = 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	p = 16
	if o < p {
		goto e
	}
	d = p
f:
	D = m.G0
	e = D - 320
	m.G0 = e
	q = 16
	if d < q {
		goto g
	}
	h = q
h:
	if d < 1 {
		goto i
	}
	i = (l5 + 19) & -8
	j = n
	c = e
	r = h
j:
	H = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_demote_f64(H)
	s = 16
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	g = float32(255)
	*(*float32)(unsafe.Add(a, uint32(c+s))) = base.F32_div(base.F32_convert_i32_u(int32(uint32(f)>>24)), g)
	k = 255
	*(*float32)(unsafe.Add(a, uint32(c+12))) = base.F32_div(base.F32_convert_i32_u(f&k), g)
	l = 8
	*(*float32)(unsafe.Add(a, uint32(c+l))) = base.F32_div(base.F32_convert_i32_u(int32(uint32(f)>>(uint(l)%32))&k), g)
	t = 4
	*(*float32)(unsafe.Add(a, uint32(c+t))) = base.F32_div(base.F32_convert_i32_u(int32(uint32(f)>>(uint(s)%32))&k), g)
	u = r + -1
	if u != 0 {
		i = i + l
		j = j + t
		c = c + 20
		r = u
		goto j
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(G))+4))
	v = 2
	if l7 == v {
		goto k
	}
	w = 0
l:
	if l7 == 1 {
		goto m
	}
	x = w
n:
	Fn25244(m, E, base.F32_demote_f64(l1), base.F32_demote_f64(l2), base.F32_demote_f64(l3), base.F32_demote_f64(l4), x, e, h, 0)
	a = m.M
	m.G0 = e + 320
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return
c:
	n = (l6 + 15) & -4
	goto d
e:
	d = o
	goto f
g:
	h = d
	goto h
k:
	w = v
	goto l
m:
	x = 1
	goto n
}
func Fn19293(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, e, i, j, k, l, n, o, p, d, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 79538499354624
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = 1
	e = *(*int32)(unsafe.Add(a, _consts[147]))
	if e&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = e | 1
	Fn19297(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18520
	j = Fn19298(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18521
	l = Fn19299(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18522
	o = Fn19300(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn19451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 80534931767296
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn19379(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18752
	g = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn19382(m, l0, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18753
	Fn19379(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18754
	j = Fn19368(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
		q = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn19477(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, i, d, g, j, c, k, l, n, o, p, e, q, r int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46995532152833
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g != 0 {
		goto d
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-4387) {
		e = c
		goto a
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = o
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = j
	goto e
b:
	return 0
}
func Fn19478(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, i, d, g, j, c, k, l, n, o, p, e, q, r int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47008417054721
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g != 0 {
		goto d
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10946
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-4093) {
		e = c
		goto a
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = o
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = j
	goto e
b:
	return 0
}
func Fn19479(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, i, d, g, j, c, k, l, n, o, p, e, q, r int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47021301956609
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g != 0 {
		goto d
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10949
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-4095) {
		e = c
		goto a
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = o
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = j
	goto e
b:
	return 0
}
func Fn19480(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, c, k, b, e, f, l, n, o, p, i, q, r, s, d int32
	var t, u, v, w, x, g, y, z int32
	h = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 47034186858497
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	if b == h {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10952
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	if d == 0 {
		g = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-4387) {
		g = d
		goto a
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = w
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = c + 32
	return g
c:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(b-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f != 0 {
		goto f
	}
	i = b
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + -1
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = s
	goto e
f:
	i = f
	goto g
b:
	return 0
}
func Fn19481(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, c, k, b, e, f, l, n, o, p, i, q, r, s, d int32
	var t, u, v, w, x, g, y, z int32
	h = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 47047071760385
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	if b == h {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10955
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	if d == 0 {
		g = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-4093) {
		g = d
		goto a
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = w
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = c + 32
	return g
c:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(b-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f != 0 {
		goto f
	}
	i = b
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + -1
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = s
	goto e
f:
	i = f
	goto g
b:
	return 0
}
func Fn19482(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, c, k, b, e, f, l, n, o, p, i, q, r, s, d int32
	var t, u, v, w, x, g, y, z int32
	h = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 47059956662273
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	if b == h {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10958
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	if d == 0 {
		g = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-4095) {
		g = d
		goto a
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = w
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = c + 32
	return g
c:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(b-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f != 0 {
		goto f
	}
	i = b
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + -1
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = s
	goto e
f:
	i = f
	goto g
b:
	return 0
}
func Fn19516(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19414
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[149]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = d | 1
	Fn19510(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19415
	if l0 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = Fn1732(m, l0, 33)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn1703(m, l0, j+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return l
}
func Fn19589(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, l, n, o, p, e, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 58810987184128
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = 1
	d = *(*int32)(unsafe.Add(a, _consts[150]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = d | 1
	Fn19590(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13694
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	k = Fn1736(m, j, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13695
	n = *(*int32)(unsafe.Add(a, _consts[151]))
	o = Fn1736(m, n, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = base.B2i32(o != 0)
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn19697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 < 2 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 29284
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29285
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = Fn1702(m, l0, l1+-2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 92 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29286
	i = Fn1702(m, l0, l1+-1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 110 {
		c = 1
		goto d
	}
b:
	c = 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return c
c:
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
}
func Fn19757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10895
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83381616)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10896
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21080(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10897
	Fn19758(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10898
	d = Fn22911(m, 83381872)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10899
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21080(m, d)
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
func Fn19760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, b, h, i, j, c, k, l, n, f, d, o, p int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73551314944002
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l0 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17126
	i = Fn3917(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		d = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17127
	c = Fn19675(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		d = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn3917(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	f = l1
e:
	d = f
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return d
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
d:
	f = c
	goto e
}
func Fn19941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, c, i, j int32
	_ = e
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13766
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13767
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 65979287601152
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	c = Fn22911(m, 83387520)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 48
		return c
	}
b:
	return 0
}
func Fn20092(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, d, i, j, c, k, l, n, o, p, e, f, q int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15374
	c = Fn19924(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15376
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	l = Fn1709(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = base.B2i32(0 < l)
	f = o
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return e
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
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = base.B2i32(p != 0)
	f = d
	goto e
a:
	return 0
}
func Fn20318(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521572238491649
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121440
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+116))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return base.B2i32(h < l)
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
b:
	return 0
}
func Fn20331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n, o, p int32
	_ = l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 250911989432321
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto c
	}
	d = Fn3606(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58421
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if 4294967293 < uint32(k+-3725) {
		goto b
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return 1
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
}
func Fn20433(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, c, i, j, k, d, l, n, o, f, p, q int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74955769249793
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+136))
	d = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17453
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = Fn19309(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return f
b:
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
}
func Fn20582(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, o, e, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 443408128671745
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn4347(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103240
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967293 < uint32(l+-5107) {
		e = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return e
c:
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
}
func Fn20583(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, o, e, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 443421013573633
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn4346(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103243
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967293 < uint32(l+-5107) {
		e = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return e
c:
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
}
func Fn20617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, d, j int32
	var k, l float64
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 164364
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l0 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164365
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	k = Fn20620(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164366
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164367
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = Fn20620(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	if base.F64_lt(k, l) != 0 {
		goto c
	}
	d = l1
d:
	return d
b:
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
c:
	d = l0
	goto d
}
func Fn20634(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77384
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77385
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[154])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20668(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 78515
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 78516
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[156])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20669(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 78553
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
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
	s = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = u - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = v
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 78554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[159])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20675(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, g, d, u, e, f, h int32
	var i, j, v, k, w, x, y int32
	var z int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 78885
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	p = Fn25510(m, 82575928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	z = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = z
	t = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = t - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = u
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 78886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn3469(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, _consts[162])) = w
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, c, h, i, j, k, l, e, n int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77352
	c = Fn22911(m, 82593744)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77353
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn2313(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = c
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77354
	j = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if j&1 != 0 {
		goto d
	}
	Fn2381(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[164]))
	e = l
	goto c
a:
	return 0
}
func Fn20916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, o int32
	var e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180444
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 == f {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180445
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = Fn20867(m, l0, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180446
	e = float64(0)
	k = Fn13749(m, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto d
	}
a:
	return 0
}
func Fn21100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, d, g, c, h, k, l, n, e, f int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = l0 + -48
	if uint32(g) < 10 {
		c = g
		goto a
	}
	if 25 < uint32(l0+-97) {
		goto c
	}
	c = l0 + -87
a:
	if c < l1 {
		goto d
	}
	h = -1
e:
	e = d
	f = h
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return f
f:
	if l0 < 128 {
		e = d
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29144
	k = Fn1921(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	e = n
	f = k
	goto b
c:
	if 25 < uint32(l0+-65) {
		goto f
	}
	c = l0 + -55
	goto a
d:
	h = c
	goto e
g:
	return 0
}
func Fn21187(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41996
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82571160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41997
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = Fn3430(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return p
	}
a:
	return 0
}
func Fn21284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o int32
	var e float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 97961
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn21282(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn13616(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97965
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = float64(20)
	k = Fn13583(m, d, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21321(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41481
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[165]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = d | 1
	Fn21320(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41482
	if l0 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = *(*int32)(unsafe.Add(a, _consts[166]))
	k = Fn1952(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return k
}
func Fn21514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 242115896410112
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[167]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = c | 1
	Fn21513(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 56373
	if l1 < 1 {
		goto c
	}
	d = l1
d:
	i = Fn22907(m, 82491528, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[4]))
		n = *(*int32)(unsafe.Add(a, _consts[5]))
		o = base.I32_div_s(l0-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 16
		return
	}
b:
	return
c:
	d = 128
	goto d
}
func Fn21577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, d, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190171
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn21576(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(i == 4) == 0 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190173
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if l&-2 == 3902 {
		d = c
		goto a
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return d
b:
	return 0
}
func Fn21590(m *base.Module, l0 int32, l1 float32) {
	a := m.M
	var f, g, b, h, c, i, d, j, k, e, l, n, o, p, q int32
	_, _ = f, o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 403907314450433
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn21524(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	e = Fn21519(m, d, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94046
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = Fn21517(m, e, n)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21592(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, d, i, c, j, k, e, l, n, o, p, q int32
	_, _ = f, o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 403971738959873
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21593(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94059
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[170]))
	e = Fn21519(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94061
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = Fn21517(m, e, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
}
func Fn21595(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, d, i, c, j, k, e, l, n, o, p, q int32
	_, _ = f, o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 403993213796353
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21596(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94064
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[171]))
	e = Fn21519(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94066
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = Fn21517(m, e, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
}
func Fn21688(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193239
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83464136)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193240
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193241
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn21689(m, c, b, j, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn21713(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	_, _ = e, l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 210308
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 83466016)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, _consts[172]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = d | 1
	Fn21713(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210310
	j = *(*int32)(unsafe.Add(a, _consts[173]))
	Fn21690(m, c, 8, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		*(*int32)(unsafe.Add(a, _consts[174])) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 391696722427905
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91200
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 823757547503616
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	h = Fn21741(m, c, l1, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 48
	return h
a:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn21755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190296
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190297
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn1632(m, l1, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
d:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190298
	Fn1664(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	return
}
func Fn21874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	_ = g
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 898704726818817
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == d {
		goto b
	}
	g = Fn3486(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209247
	if l1 != 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		l = base.I32_div_s(l1-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l0
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(l1)+48)) = o
		m.G0 = b + 32
		return
	}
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
a:
	return
}
func Fn21885(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, c, d, i, j, k, l, n, o int32
	_ = k
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 203634
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	Fn21883(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203635
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 82675720)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203637
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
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
	return
b:
	k = Fn3486(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o + 1
	m.G0 = b + 32
	return
}
func Fn21920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 898717611720705
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == d {
		goto b
	}
	Fn3582(m, c, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209250
	if l2 != 0 {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[4]))
		j = *(*int32)(unsafe.Add(a, _consts[5]))
		k = base.I32_div_s(l2-j, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l2)+44)) = l0
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(l2)+48)) = n
		m.G0 = b + 32
		return
	}
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn22219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, c, h, i, j, k, l, n int32
	_ = e
	d = l1
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 893602305671168
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[175]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = c | 1
	Fn22220(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return
b:
	return
}
func Fn22495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, e, j, c, k, l, n int32
	var f float32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199189
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[176]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = e | 1
	Fn22516(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199190
	c = Fn22911(m, 83490080)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199191
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = float32(0)
	Fn22236(m, c, 0, float32(1), f, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn22510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, e, j, c, k, l, n int32
	var f float32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199192
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[176]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = e | 1
	Fn22516(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199193
	c = Fn22911(m, 83490080)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199194
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = float32(0)
	Fn22236(m, c, 0, float32(2), f, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn22693(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var e, f, b, d, g, c, h int32
	var i float32
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209079
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209080
	g = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 907810057486337
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c != g {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		i = *(*float32)(unsafe.Add(a, uint32(c)+20))
		m.G0 = b + 48
		return base.F32_div(float32(1), i)
	}
a:
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float32(0)
}
func Fn22861(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var g, h, b, d, i, c, j, k, l, n, e, o int32
	var p, f float32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = d
	f = float32(0)
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
a:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209688
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209690
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = Fn22004(m, c, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = n
		f = base.F32_mul(p, base.F32_convert_i32_s(l*3+-2))
		goto c
	}
d:
	return float32(0)
}
func Fn23056(m *base.Module) {
	a := m.M
	var e, f, b, g, h, c, i, d, j, k, l, n int32
	_, _ = e, l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15246
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[177]))
	c = Fn22908(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[177]))
	if d == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), d)
b:
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(82645600-j) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15247
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		*(*int32)(unsafe.Add(a, _consts[178])) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn23099(m *base.Module, l0 int32) {
	a := m.M
	var N, O, P, k, b, Q, p, R, q, r, S, s, T, t, c, d int32
	var U, V, u, W, X, v, w, Y, Z, aa, l, e, ab, x, ac, y int32
	var z, ad, A, ae, B, f, g, af, ag, C, ah, D, n, ai, aj, E int32
	var ak, al, am, an, F, ao, ap, aq, o, h, ar, G, as, H, I, at int32
	var J, au, K, i, j, av, aw, L, ax, ay int32
	var az, aA int64
	_, _, _, _, _, _, _, _, _ = N, T, U, Y, ae, af, ao, au, av
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[179]))
	P = *(*int32)(unsafe.Add(a, _consts[180]))
	k = O
	b = P
i:
	if uint32(k) <= uint32(b) {
		q = k
		goto j
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	p = *(*int32)(unsafe.Add(a, _consts[179]))
	R = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p - R
	q = p
j:
	r = 0
	S = *(*int32)(unsafe.Add(a, _consts[181]))
	s = S + -1
	*(*int32)(unsafe.Add(a, _consts[181])) = s
	if s == r {
		u = r
		goto c
	}
	T = 0
	t = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = t + 4
	c = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, _consts[180])) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l0+8 <= d {
		goto d
	}
	if d == l0 {
		goto d
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = V - d
	k = q
	b = c
	goto i
a:
	return
k:
	if u != 0 {
		goto a
	}
	Fn23135(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[180]))
	v = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if v == l0 {
		goto a
	}
	w = l0 + 8
	if w < v {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[179]))
	aa = *(*int32)(unsafe.Add(a, _consts[180]))
	l = Z
	e = aa
l:
	if uint32(l) <= uint32(e) {
		y = l
		goto m
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	x = *(*int32)(unsafe.Add(a, _consts[179]))
	ac = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x - ac
	y = x
m:
	z = 0
	ad = *(*int32)(unsafe.Add(a, _consts[181]))
	A = ad + -1
	*(*int32)(unsafe.Add(a, _consts[181])) = A
	if A == z {
		C = z
		goto e
	}
	ae = 0
	B = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = B + 4
	f = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, _consts[180])) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l0+8 <= g {
		goto f
	}
	if g == l0 {
		goto f
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = ag - g
	l = y
	e = f
	goto l
c:
	goto k
n:
	*(*int32)(unsafe.Add(a, _consts[179])) = c + d
	u = 1
	goto c
d:
	goto n
b:
	return
o:
	if C != 0 {
		goto a
	}
	ah = 0
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[184])) = uint8(D)
	az = *(*int64)(unsafe.Add(a, _consts[185]))
	aA = base.I64_div_s(az, int64(2048))
	n = base.I32_wrap_i64(aA) + D
	if n == ah {
		goto p
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, aj, ai, n)
p:
	E = n << 1
	if E == 0 {
		goto q
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[186]))
	base.MemoryFill(m, al, ak, E)
q:
	Fn23135(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[180]))
	F = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if F == l0 {
		goto a
	}
	if w < F {
		goto a
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[179]))
	aq = *(*int32)(unsafe.Add(a, _consts[180]))
	o = ap
	h = aq
r:
	if uint32(o) <= uint32(h) {
		H = o
		goto s
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	G = *(*int32)(unsafe.Add(a, _consts[179]))
	as = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G - as
	H = G
s:
	I = 0
	at = *(*int32)(unsafe.Add(a, _consts[181]))
	J = at + -1
	*(*int32)(unsafe.Add(a, _consts[181])) = J
	if J == I {
		L = I
		goto g
	}
	au = 0
	K = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = K + 4
	i = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, _consts[180])) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if l0+8 <= j {
		goto h
	}
	if j == l0 {
		goto h
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = aw - j
	o = H
	h = i
	goto r
e:
	goto o
t:
	*(*int32)(unsafe.Add(a, _consts[179])) = f + g
	C = 1
	goto e
f:
	goto t
u:
	if L != 0 {
		goto a
	}
	Fn22926(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	Fn25570(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
g:
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[179])) = i + j
	L = 1
	goto g
h:
	goto v
}
func Fn23169(m *base.Module) {
	a := m.M
	var g, h, K, i, j, o, L, p, q, r, N, s, t, u, O, b int32
	var v, P, Q, R, w, S, d, x, T, U, e, V, y, z, c, W int32
	var X, A, Y, f, Z, B, C, aa, D, ab, E, k, F, l, G, ac int32
	var n, H, I, ad, J int32
	_, _ = L, U
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[188])) = h
	*(*int32)(unsafe.Add(a, _consts[189])) = g
	*(*int32)(unsafe.Add(a, _consts[190])) = g
	if h < 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[191]))
	i = g
	j = K
f:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if o == 0 {
		goto g
	}
	L = 0
	*(*int32)(unsafe.Add(a, _consts[190])) = o
	*(*int32)(unsafe.Add(a, _consts[188])) = i
h:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[190]))
	if r == q {
		s = q
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	s = N
i:
	if s == 0 {
		goto j
	}
k:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[190]))
	if u == t {
		b = t
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	b = O
l:
	if b != 0 {
		goto m
	}
	x = 0
n:
	T = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, uint32(T))) = x
	U = 0
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, _consts[185]))
	y = e + V
	if uint32(b) < uint32(e) {
		goto o
	}
	if uint32(b) < uint32(y) {
		goto c
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 < z {
		goto c
	}
	c = z<<2 + e
	if c == 0 {
		goto c
	}
	if uint32(c) < uint32(e) {
		f = c
		goto a
	}
	if uint32(y) <= uint32(c) {
		f = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < W {
		f = c
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = X << 1
	if A == 0 {
		f = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+8))
	f = Y
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(f-e)>>2) | -2147483648
c:
	Z = 0
	B = *(*int32)(unsafe.Add(a, _consts[190]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == Z {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = B
	n = C
e:
	*(*int32)(unsafe.Add(a, _consts[190])) = n
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[190]))
	if I == H {
		J = H
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ad
q:
	if J != 0 {
		goto k
	}
j:
	return
d:
	goto h
g:
	p = i + 1
	if h != p {
		i = p
		j = j + 4
		goto f
	}
	goto d
m:
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(b) < uint32(v) {
		d = b
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[185]))
	if uint32(v+P) <= uint32(b) {
		d = b
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < Q {
		d = b
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = R << 1
	if w == 0 {
		d = b
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = S
b:
	x = d
	goto n
p:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = aa
	D = *(*int32)(unsafe.Add(a, _consts[188]))
	ab = *(*int32)(unsafe.Add(a, _consts[191]))
	E = *(*int32)(unsafe.Add(a, _consts[187]))
	k = D<<2 + ab + 4
	F = D
r:
	l = F + 1
	if E <= l {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == 0 {
		k = k + 4
		F = l
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = l
	n = G
	goto e
s:
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = E
	n = ac
	goto e
}
func Fn23183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, k, w, l, h, n, i, o, p, f, b, q, x, y, z, r int32
	var A, d, j, B, s, c, t, C, D, E, u, F, e, v int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if k != 0 {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
		if w&1 != 0 {
			l = -1
		} else {
			l = k
		}
		h = l
	} else {
		h = -1
	}
	if g == 0 {
	} else {
		n = int32(*(*int16)(unsafe.Add(a, uint32(g))))
		if n < 1 {
		} else {
			i = g + 2
			o = n<<16 + 65536
			for {
				p = int32(*(*int16)(unsafe.Add(a, uint32(i))))
				f = l1 + p
				b = *(*int32)(unsafe.Add(a, uint32(f)))
				if b != 0 {
					q = *(*int32)(unsafe.Add(a, _consts[5]))
					if uint32(b) < uint32(q) {
						d = b
					} else {
						x = *(*int32)(unsafe.Add(a, _consts[185]))
						if uint32(q+x) <= uint32(b) {
							d = b
						} else {
							y = *(*int32)(unsafe.Add(a, uint32(b)))
							if -1 < y {
								d = b
							} else {
								z = *(*int32)(unsafe.Add(a, uint32(b)+4))
								r = z << 1
								if r == 0 {
									d = b
								} else {
									A = *(*int32)(unsafe.Add(a, uint32(r)+8))
									d = A
								}
							}
						}
					}
					j = d
				} else {
					j = 0
				}
				*(*int32)(unsafe.Add(a, uint32(f))) = j
				if h != p {
				} else {
					if b == 0 {
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(f)+4))
						*(*int32)(unsafe.Add(a, uint32(f)+4)) = B + (j - b)
					}
				}
				s = o + -65536
				if 65536 < s {
					i = i + 2
					o = s
					continue
				}
				break
				break
			}
		}
	}
	if h < 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if c != 0 {
			t = *(*int32)(unsafe.Add(a, _consts[5]))
			if uint32(c) < uint32(t) {
				e = c
			} else {
				C = *(*int32)(unsafe.Add(a, _consts[185]))
				if uint32(t+C) <= uint32(c) {
					e = c
				} else {
					D = *(*int32)(unsafe.Add(a, uint32(c)))
					if -1 < D {
						e = c
					} else {
						E = *(*int32)(unsafe.Add(a, uint32(c)+4))
						u = E << 1
						if u == 0 {
							e = c
						} else {
							F = *(*int32)(unsafe.Add(a, uint32(u)+8))
							e = F
						}
					}
				}
			}
			v = e
		} else {
			v = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	}
	return
}
func Fn23186(m *base.Module) {
	a := m.M
	var c, d, f, e, h, b, g, i int32
	var j, k, l, n int64
	c = 0
	j = *(*int64)(unsafe.Add(a, _consts[185]))
	*(*uint32)(unsafe.Add(a, _consts[183])) = uint32(j)
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[180])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	k = *(*int64)(unsafe.Add(a, _consts[185]))
	*(*uint32)(unsafe.Add(a, uint32(d)+4)) = uint32(k)
	f = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, _consts[182])) = f
	e = *(*int32)(unsafe.Add(a, _consts[180]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, _consts[179])) = e + h
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	b = 1
	*(*uint8)(unsafe.Add(a, _consts[184])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[193])) = b
	*(*int32)(unsafe.Add(a, _consts[181])) = b
	*(*int32)(unsafe.Add(a, _consts[194])) = c
	l = *(*int64)(unsafe.Add(a, _consts[185]))
	n = base.I64_div_s(l, int64(2048))
	g = base.I32_wrap_i64(n) + b
	if g == c {
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[4]))
		base.MemoryFill(m, i, int32(1), g)
	}
	return
}
func Fn23652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 159961761972226
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = *(*int32)(unsafe.Add(a, _consts[195]))
	if e&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = e | 1
	Fn23481(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37245
	c = Fn22911(m, 83684440)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37246
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[4]))
		n = *(*int32)(unsafe.Add(a, _consts[5]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return c
	}
b:
	return 0
}
func Fn23673(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var f, g, b, d, c, h, i, j, k int32
	var l, e, n int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 < 64 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	e = l + int64(uint64(l1)>>6)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	n = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if e <= n {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19557
	c = Fn22911(m, 83668464)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19558
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[196]))
	Fn23829(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19559
	Fn22925(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return
a:
	return
}
func Fn23752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q, r int32
	_ = p
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33246
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83643472)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33247
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33249
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	p = Fn4068(m, l1, l2, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
}
func Fn23883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, e, n, o, p int32
	_, _ = f, k
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 35562
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l1 < 1 {
		goto b
	}
	d = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35564
	k = Fn24295(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = d + -1
	if e != 0 {
		d = e
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35565
	n = Fn1573(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
}
func Fn23935(m *base.Module, l0 float64) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l int32
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if base.F64_ne(l0, l0) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32524
	if base.F64_eq(base.F64_abs(l0), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		goto c
	}
	if base.F64_gt(l0, float64(0)) == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[198]))
	c = g
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return c
b:
	k = *(*int32)(unsafe.Add(a, _consts[197]))
	c = k
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32525
	i = Fn23874(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	c = i
	goto a
d:
	h = *(*int32)(unsafe.Add(a, _consts[199]))
	c = h
	goto a
e:
	return 0
}
func Fn23956(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k int32
	var l float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32325
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32326
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= l1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32((l0+15)&-4+l1<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn24358(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return l
b:
	Fn22930(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	return float64(0)
}
func Fn24103(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, e, i, j, k, l, n, o, p, d, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 162611756793856
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = 1
	e = *(*int32)(unsafe.Add(a, _consts[200]))
	if e&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[200])) = e | 1
	Fn23996(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37862
	j = Fn1928(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37863
	l = Fn1927(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37864
	o = Fn1929(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = base.B2i32(o != 0)
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn24207(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, e, l, n, c, o int32
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 129257040773120
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	d = *(*int32)(unsafe.Add(a, _consts[201]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[201])) = d | 1
	Fn24220(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	if l0 == 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = j + k<<3
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 4294967293 < uint32(l+-2475) {
		c = 1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = base.B2i32(base.B2i32(uint32(n+-1) < 2) != 0)
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 16
	return c
c:
	return 0
}
func Fn24326(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_, _ = d, j
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28608
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28609
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28610
	Fn23451(m, c, l0, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28611
	j = Fn1586(m, c, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28612
	l = Fn1573(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
}
func Fn24336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k, l, n int32
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 144452635066370
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 144177757159424
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	e = Fn24119(m, l1, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33635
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
	k = Fn3917(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 48
	return k
}
func Fn24396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l int32
	_, _ = e, j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26538
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 83711368)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26540
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	j = Fn3413(m, d, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
}
func Fn24446(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, e, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 35033
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 83698008)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35034
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn24445(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35036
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
	Fn3923(m, d, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn24448(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35029
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35031
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
a:
	return 0
b:
	e = Fn4076(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3617(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn24467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k, l, n int32
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150418344640514
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 144177757159424
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	e = Fn24119(m, l1, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35024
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
	k = Fn3917(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 48
	return k
}
func Fn24521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	var o int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 23557
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83531968)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23558
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l4 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	o = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn24620(m *base.Module) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33646
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 83684952)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33647
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn22907(m, h, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(c-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, _consts[202])) = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn24683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n int64
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34932
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn24665(m, f, l2, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34933
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34934
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	n = Fn23797(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34935
	j = Fn1980(m, base.F64_div(base.F64_convert_i64_s(n), float64(1000)))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return j
}
func Fn24726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o, p, q int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120430
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83712912)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120431
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = Fn25510(m, 82571160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn22907(m, i, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(c-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn25089(m *base.Module) {
	a := m.M
	var y, d, z, h, i, j, f, A, b, k, g, B, e, C, l, c int32
	var n, o, D, p, q, r, s, t int32
	var u, v, w, x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	z = Fn24(m, d+12, d+8)
	a = m.M
	if z != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto c
	}
	t = 89449856
d:
	*(*int32)(unsafe.Add(a, _consts[204])) = t
	m.G0 = d + 16
	return
b:
	Fn36(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = h + 1
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = Fn84(m, j+16, 4)
	a = m.M
	if f == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(j)<<5 | 4
	b = f + 16
f:
	if b == 0 {
		goto a
	}
	u = base.I64_extend_i32_u(i) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(u)>>32)) != 0 {
		goto g
	}
	k = base.I32_wrap_i64(u)
	g = Fn83(m, k)
	a = m.M
	if g != 0 {
		goto h
	}
	l = 0
i:
	c = l
j:
	if c != 0 {
		goto k
	}
	if b == 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	n = base.I32_wrap_i64(v)
	o = int32(1) << (uint(n) % 32)
	Fn86(m, b-o, int32(int64(o)+int64(base.I32_wrap_i64(int64(uint64(v)>>5)))), n)
	a = m.M
a:
	Fn36(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = Fn23(m, c, b)
	a = m.M
	if D == 0 {
		t = c
		goto d
	}
	if b == 0 {
		goto l
	}
	w = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	p = base.I32_wrap_i64(w)
	q = int32(1) << (uint(p) % 32)
	Fn86(m, b-q, int32(int64(q)+int64(base.I32_wrap_i64(int64(uint64(w)>>5)))), p)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	x = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	r = base.I32_wrap_i64(x)
	s = int32(1) << (uint(r) % 32)
	Fn86(m, c-s, int32(int64(s)+int64(base.I32_wrap_i64(int64(uint64(x)>>5)))), r)
	a = m.M
m:
	goto b
e:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[203])) = 48
	b = A
	goto f
h:
	e = 0
n:
	if k == e {
		l = g
		goto i
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e))) = uint8(C)
	e = e + 1
	goto n
g:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[203])) = 48
	c = B
	goto j
}
func Fn25226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.M
	var f, g, c, h, d, i, b, a, j, k, l, n, o, p int32
	if l3 != 255 {
		goto b
	}
	f = l1 << 2
	if f != 0 {
		base.MemoryCopy(m, l0, l2, f)
		return
	}
a:
	return
b:
	if l1 < 1 {
		goto a
	}
	g = 255 - l3
	c = l0
	h = l1
	d = l2
c:
	i = *(*int32)(unsafe.Add(e, uint32(c)))
	b = 8
	a = 16711935
	j = *(*int32)(unsafe.Add(e, uint32(d)))
	k = int32(uint32(i)>>(uint(b)%32))&a*g + int32(uint32(j)>>(uint(b)%32))&a*l3
	l = 8388736
	n = i&a*g + j&a*l3
	*(*int32)(unsafe.Add(e, uint32(c))) = (k+int32(uint32(k)>>(uint(b)%32))&a+l)&-16711936 | int32(uint32(n+int32(uint32(n)>>(uint(b)%32))&a+l)>>(uint(b)%32))&a
	o = 4
	p = h + -1
	if p != 0 {
		c = c + o
		h = p
		d = d + o
		goto c
	}
	goto a
	goto a
}
func Fn25307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, h, t, u, i, v, d, b, w, x, j, y, z, k, l int32
	var c, n, o, p, e, q, r, f int32
	g = -1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s <= l1 {
		f = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		if 1 < h {
			f = g
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			i = t + u
			v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			if h != 0 {
				k = i + l1<<2
				l = *(*int32)(unsafe.Add(a, uint32(k)+4))
				c = 16711935
				n = 8
				o = 24
				p = *(*int32)(unsafe.Add(a, uint32(k)))
				e = base.I32_rotr(p&c, n) | base.I32_rotr(p, o)&c
				q = base.I32_rotr(l&c, n) | base.I32_rotr(l, o)&c
			} else {
				d = 1
				b = i + l1<<(uint(d)%32)
				w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
				x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
				j = 9
				y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
				z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				e = y<<(uint(d)%32) | z<<(uint(j)%32)
				q = w<<(uint(d)%32) | x<<(uint(j)%32)
			}
			if e == q {
				r = -1
			} else {
				r = e + v
			}
			f = r
		}
	}
	return f
}
func Fn25419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, d, b, q, r, s, t, e, g, u, c, h, i, j, v, k int32
	var l, n, f int32
	var o int64
	p = m.G0
	d = p - 16
	m.G0 = d
	b = Fn25429(m, l0, l1, l2, l3, d+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if b != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if r != 8 {
			s = *(*int32)(unsafe.Add(a, uint32(l1)))
			t = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = s * t << 2
			g = Fn84(m, e+16, 4)
			a = m.M
			if g == 0 {
				u = 0
				*(*int32)(unsafe.Add(a, _consts[203])) = 48
				c = u
			} else {
				*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(e)<<5 | 4
				c = g + 16
			}
			if c == 0 {
				*(*int32)(unsafe.Add(a, _consts[205])) = 68771575
				f = c
			} else {
				if e < 1 {
				} else {
					h = c
					i = b
					j = e
					for {
						v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
						*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(v)
						k = j + -1
						if k != 0 {
							h = h + 1
							i = i + 2
							j = k
							continue
						}
						break
						break
					}
				}
				if b == 0 {
				} else {
					o = *(*int64)(unsafe.Add(a, uint32(b+-8)))
					l = base.I32_wrap_i64(o)
					n = int32(1) << (uint(l) % 32)
					Fn86(m, b-n, int32(int64(n)+int64(base.I32_wrap_i64(int64(uint64(o)>>5)))), l)
					a = m.M
				}
				f = c
			}
		} else {
			f = b
		}
	} else {
		f = 0
	}
	m.G0 = d + 16
	return f
}
func Fn25533(m *base.Module, l0 int32) int64 {
	b := m.M
	var S, f, g, j, y, h, z, k, c, l, n, A, B, C, o, D int32
	var a, T, E, d, e, p, q, F, G, H, I, r, J, K, s, t int32
	var u, U, v, L, N, V int32
	var O, i, w, P, Q, x, R, W, X, Y int64
	S = m.G0
	f = S - 16
	m.G0 = f
	O = int64(*(*int32)(unsafe.Add(b, uint32(l0)+20)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(g) < 12 {
		i = O
		k = g
		goto e
	}
	j = 12
	y = base.I32_div_s(g, j)
	h = g - y*j
	if h < 0 {
		goto f
	}
	z = h
g:
	i = base.I64_extend_i32_s(y+h>>31) + O
	k = z
e:
	c = f + 12
	if 136 < uint64(i+-2) {
		goto h
	}
	l = base.I32_wrap_i64(i)
	n = (l + -68) >> 2
	if l&3 != 0 {
		goto i
	}
	A = n + -1
	if c == 0 {
		o = A
		goto a
	}
	B = A
	C = 1
j:
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	o = B
a:
	R = base.I64_extend_i32_s(l*31536000 + o*86400 + 2087447296)
k:
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	v = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[206])))
	if U != 0 {
		goto l
	}
	L = v
m:
	if 1 < k {
		goto n
	}
	N = v
o:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	W = int64(*(*int32)(unsafe.Add(b, uint32(l0)+8)))
	X = int64(*(*int32)(unsafe.Add(b, uint32(l0)+4)))
	Y = int64(*(*int32)(unsafe.Add(b, uint32(l0))))
	m.G0 = f + 16
	return Y + (R + base.I64_extend_i32_s(N) + base.I64_extend_i32_s(V+-1)*86400 + W*3600 + X*60)
f:
	z = h + j
	goto g
h:
	w = i + -100
	P = 400
	Q = base.I64_div_s(w, P)
	x = w - Q*P
	D = base.I32_wrap_i64(x)
	if x < 0 {
		goto p
	}
	a = D
q:
	if a != 0 {
		goto r
	}
	p = 1
	q = 0
s:
	F = 0
	if c != 0 {
		r = p
		J = q
		K = F
		goto b
	}
	s = p
	t = q
	u = F
c:
	R = w*31536000 + base.I64_extend_i32_s(u+(t*24+(base.I32_wrap_i64(x>>63)+base.I32_wrap_i64(Q))*97)-s)*86400 + 946771200
	goto k
i:
	if c == 0 {
		o = n
		goto a
	}
	B = n
	C = 0
	goto j
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	s = r
	t = J
	u = K
	goto c
t:
	G = int32(uint32(d) >> 2)
	H = 0
	I = base.B2i32(d&3 == H)
	if c == H {
		s = I
		t = e
		u = G
		goto c
	}
	r = I
	J = e
	K = G
	goto b
r:
	if a < 200 {
		goto u
	}
	if uint32(a) < 300 {
		goto v
	}
	d = a + -300
	e = 3
d:
	if d != 0 {
		goto t
	}
	p = 0
	q = e
	goto s
p:
	a = D + 400
	goto q
u:
	T = base.B2i32(99 < a)
	if 99 < a {
		goto w
	}
	E = a
x:
	d = E
	e = T
	goto d
v:
	d = a + -200
	e = 2
	goto d
w:
	E = a + -100
	goto x
l:
	L = v + 86400
	goto m
n:
	N = L
	goto o
}
