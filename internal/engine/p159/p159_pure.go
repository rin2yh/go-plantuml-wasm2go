package p159

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p158"
	"math"
	"unsafe"
)

func Fn39(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if l1 < 1024 {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if uint32(l1) <= 4294965304 {
				g = -2960
				if uint32(g) < uint32(l1) {
					h = l1
				} else {
					h = g
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			} else {
				a = d
				b = l1 + 969
			}
		}
	} else {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if 2047 <= uint32(l1) {
			e = 3069
			if uint32(l1) < uint32(e) {
				f = l1
			} else {
				f = e
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f + -2046
		} else {
			a = c
			b = l1 + -1023
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, d, i, j, k, l int32
	e = l1
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c + 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 749020821585921
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174396
	if c < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(i <= c) {
		*(*uint8)(unsafe.Add(a, uint32(d+c)+12)) = uint8(e)
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return
	}
c:
	Fn22930(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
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
func Fn145(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if c < 9 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174457
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+228)))
	Fn135(m, l0, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(d)
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	if c < 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174458
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+228)))
	Fn137(m, l0, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
c:
	return
}
func Fn258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 173904
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 82502424)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + 1
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn260(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 173912
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn255(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173914
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+224))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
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
func Fn541(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, i, j, c, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109371
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if i&d != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109372
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109373
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = b + 32
	return base.B2i32(n != k)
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
func Fn551(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, i, j, c, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109366
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if i&d != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109367
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109368
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = b + 32
	return base.B2i32(n != k)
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
func Fn583(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, d, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109363
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if i&c != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109364
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109365
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = Fn439(m, d)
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
func Fn651(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, i, j, c, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112532
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if i&d != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112533
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112534
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = b + 32
	return l
a:
	return 0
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
}
func Fn741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, d, k, l, c, n, o, p, e, f, q int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119606
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	k = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if k&d != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119607
	c = Fn734(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		f = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = Fn24758(m, c, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	e = l2
e:
	f = e
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return f
a:
	return 0
d:
	e = c
	goto e
}
func Fn1545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120803
	if l1 != 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = base.I32_div_s(l1-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 16
		return
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1570(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, c, r, d, e, k, l, f, n, s, g, h, o, p, i int32
	var j int32
	_, _ = r, s
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if -1 < b {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	c = b<<2 + q
	if c != 0 {
		goto c
	}
b:
	if b != 0 {
		j = b
		goto a
	}
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	e = d & 2147483647
	if e != 0 {
		goto d
	}
	k = d | 2
e:
	*(*int32)(unsafe.Add(a, _consts[5])) = k
	l = 1
	if uint32(l) < uint32(e) {
		goto f
	}
	f = l
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	return f
a:
	return j
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n != 0 {
		j = n
		goto a
	}
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	h = g & 2147483647
	if h != 0 {
		goto h
	}
	o = g | 2
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = o
	p = 1
	if uint32(p) < uint32(h) {
		goto j
	}
	i = p
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	j = i
	goto a
d:
	k = d + 1
	goto e
f:
	f = e
	goto g
h:
	o = g + 1
	goto i
j:
	i = h
	goto k
}
func Fn1621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34455
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34456
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+104))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, g, h)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn1623(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94897
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn1624(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94899
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+104))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
}
func Fn1638(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27519
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn1639(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27521
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+108))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
}
func Fn1664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2553
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2554
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, l1, c, i, h)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn1670(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-293) < 6620) & base.B2i32(uint32(a+-777) < 4294966836) & (base.B2i32(uint32(a+-1395) < 4294966704) & base.B2i32(uint32(a+-1807) < 4294966886)) & (base.B2i32(uint32(a+-2185) < 4294966920) & base.B2i32(uint32(a+-2239) < 4294967246)) & (base.B2i32(uint32(a+-2269) < 4294967268) & base.B2i32(uint32(a+-2285) < 4294967290)) & (base.B2i32(uint32(a+-3077) < 4294966506) & base.B2i32(uint32(a+-4311) < 4294966064)) & (base.B2i32(uint32(a+-4393) < 4294967216) & base.B2i32(uint32(a+-4681) < 4294967010)) & (base.B2i32(uint32(a+-5673) < 4294966306) & base.B2i32(uint32(a+-6457) < 4294966518)) & (base.B2i32(uint32(a+-6891) < 4294966866) & base.B2i32(uint32(a+-6911) < 4294967278)) & 1
}
func Fn1727(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10756
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn1704(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10757
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn1713(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10759
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	k = Fn22906(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return k
}
func Fn1829(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, c, e, j, k, l, n, o, p, f, g int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 411676910288897
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == l0 {
		goto b
	}
	e = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto d
	}
	f = d
	g = 0
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return g
b:
	e = h
	goto c
d:
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967271 < uint32(l+-203) {
		f = d
		g = c
		goto a
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		f = p
		g = n
		goto a
	}
	return 0
}
func Fn1880(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20873
	c = Fn1740(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20875
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = Fn1714(m, c, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = 1
		goto d
	}
b:
	d = 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return d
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
	return 0
}
func Fn1950(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32011
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 82584440)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32012
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = d | 1
	Fn1950(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return
a:
	return
}
func Fn1956(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, e, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82575928)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	e = 2048
	l = base.I32_div_s(c-k, e)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = base.I32_div_s(c-o, e)
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return c
}
func Fn2008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1643
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294966877 < uint32(i+-735) {
		c = l1
		goto a
	}
	j = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn2006(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn2074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&8190 != 1550) & (base.B2i32(uint32(a+-861) < 6384) & base.B2i32(uint32(a+-1548) < 4294966695)) & (base.B2i32(uint32(a+-1793) < 4294967057) & base.B2i32(uint32(a+-3061) < 4294966032)) & (base.B2i32(uint32(a+-3135) < 4294967224) & base.B2i32(uint32(a+-3663) < 4294966770)) & (base.B2i32(uint32(a+-3679) < 4294967282) & base.B2i32(uint32(a+-4368) < 4294966609)) & (base.B2i32(uint32(a+-4956) < 4294966710) & base.B2i32(uint32(a+-5073) < 4294967181)) & (base.B2i32(uint32(a+-6797) < 4294965574) & base.B2i32(uint32(a+-6909) < 4294967186)) & (base.B2i32(uint32(a+-7027) < 4294967180) & base.B2i32(uint32(a+-7049) < 4294967276)) & base.B2i32(uint32(a+-7243) < 4294967104)
}
func Fn2108(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.M
	var f, g, b, d, c, h, i, j int32
	var e int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = l1 + l0
	if l1^l0 < 0 {
		goto b
	}
	if -1 < e^l0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1412
	c = Fn22911(m, 82581424)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1413
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1414
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return e
a:
	return 0
}
func Fn2195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, e, k, l, c, n, o, p int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 461
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	e = -3
	if uint32(e) < uint32(j+e) {
		c = l1
		goto a
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 462
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = Fn2167(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return n
	}
b:
	return 0
}
func Fn2327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, g, d, h, i, j, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 145187074473984
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	d = Fn22907(m, 82492552, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = l2
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return
}
func Fn2391(m *base.Module, l0 int64, l1 int32) int64 {
	var c, f, g, h, a, b, i, j, d, e int64
	var k int32
	c = base.I64_extend_i32_u(l1)
	if -1 < l0 {
		goto c
	}
	f = 1
	g = int64(uint64(l0) >> (uint(f) % 64))
	k = 1
	h = base.I64_extend_i32_u(int32(uint32(l1) >> (uint(k) % 32)))
	a = base.I64_div_u_s(g, h)
	b = (g-a*h)<<(uint(f)%64) | l0&f
	if l1&k == 0 {
		j = b
		goto b
	}
	if uint64(a) <= uint64(b) {
		goto d
	}
	if uint64(a-b) <= uint64(c) {
		goto e
	}
	d = c<<1 - a + b
	e = a + -2
a:
	return d<<32 | e&4294967295
b:
	d = j
	e = a
	goto a
c:
	i = base.I64_div_u_s(l0, c)
	d = l0 - i*c
	e = i
	goto a
d:
	j = b - a
	goto b
e:
	d = c - a + b
	e = a + -1
	goto a
}
func Fn2529(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, g, c, h, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g&254 == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8091
	c = Fn22911(m, 82591976)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8092
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8093
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.G0 = b + 32
	return k
a:
	return 0
}
func Fn2654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160450
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = Fn2655(m, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn2671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160415
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160416
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = Fn2672(m, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn2852(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var g, h, b, c, i, j, k, l, n, d, e int32
	var o, p, f, q, r int64
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if l2|l1 == 0 {
		d = l0
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 56043
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	p = Fn2108(m, o, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = base.I64_div_s(l2, int64(1000000000))
	q = Fn2108(m, p, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 56044
	r = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	k = Fn2847(m, q, l2-f*1000000000+r)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	d = k
	e = n
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn2931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54935
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967291 < uint32(i+-3963) {
		c = l1
		goto a
	}
	j = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn2923(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn2961(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 227633266688002
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	d = Fn2906(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53001
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = Fn2941(m, l0, d, e)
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
func Fn2988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53173
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967291 < uint32(i+-3855) {
		c = l1
		goto a
	}
	j = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53174
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn2974(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn3000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55140
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-3965) {
		c = l1
		goto a
	}
	j = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55141
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn2970(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn3010(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = b
	*(*int32)(unsafe.Add(a, _consts[10])) = b
	*(*int32)(unsafe.Add(a, _consts[11])) = b
	*(*int32)(unsafe.Add(a, _consts[12])) = b
	*(*int32)(unsafe.Add(a, _consts[13])) = b
	*(*int32)(unsafe.Add(a, _consts[14])) = b
	*(*int32)(unsafe.Add(a, _consts[15])) = b
	*(*int32)(unsafe.Add(a, _consts[16])) = b
	*(*int32)(unsafe.Add(a, _consts[17])) = b
	*(*int32)(unsafe.Add(a, _consts[18])) = b
	*(*int32)(unsafe.Add(a, _consts[19])) = b
	*(*int32)(unsafe.Add(a, _consts[20])) = b
	*(*int32)(unsafe.Add(a, _consts[21])) = b
	*(*int32)(unsafe.Add(a, _consts[22])) = b
	*(*int32)(unsafe.Add(a, _consts[23])) = b
	Fn25600(m, 82626176, 15)
	a = m.M
	return
}
func Fn3030(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50456
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+104))
	c = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50458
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
	l = Fn1741(m, c)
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
func Fn3115(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 51567
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[24]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = d | 1
	Fn3128(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51568
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn3113(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return l0
	}
b:
	return 0
}
func Fn3134(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = b
	*(*int32)(unsafe.Add(a, _consts[27])) = b
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	*(*int32)(unsafe.Add(a, _consts[30])) = b
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, _consts[32])) = b
	*(*int32)(unsafe.Add(a, _consts[33])) = b
	*(*int32)(unsafe.Add(a, _consts[34])) = b
	*(*int32)(unsafe.Add(a, _consts[35])) = b
	*(*int32)(unsafe.Add(a, _consts[36])) = b
	*(*int32)(unsafe.Add(a, _consts[37])) = b
	*(*int32)(unsafe.Add(a, _consts[38])) = b
	*(*int32)(unsafe.Add(a, _consts[39])) = b
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	Fn25600(m, 82631712, 15)
	a = m.M
	return
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 239908283219968
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn3239(m, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55859
	if l2 != 0 {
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
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	m.G0 = b + 16
	return
}
func Fn3321(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56146
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = e | 1
	Fn2850(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56147
	c = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto c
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
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = b + 32
	return l
}
func Fn3323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56152
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = e | 1
	Fn2850(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56153
	c = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto c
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
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = b + 32
	return l
}
func Fn3521(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, d, o, p, e, f int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173237505884161
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
b:
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+132))
	d = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.G0 = b + 32
	if d < e {
		goto c
	}
	f = d - e
d:
	return f
a:
	return 0
c:
	f = -1
	goto d
}
func Fn3603(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19509
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = Fn3604(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19510
	c = Fn22911(m, 82670264)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19512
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn3610(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19531
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82652992)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19532
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn3600(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn3652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i, j int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 65489661329409
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15249
	if l1 < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(g <= l1) {
		h = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		m.G0 = b + 32
		return h
	}
c:
	Fn22930(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn3838(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176379
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn3822(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176380
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = Fn3988(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176381
	d = Fn3823(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176382
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = Fn3988(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l ^ i
	}
a:
	return 0
}
func Fn3867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16280
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn3930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 251440270409729
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 11643656339456
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	h = Fn3385(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 48
		return base.B2i32(h != j)
	}
b:
	return 0
}
func Fn3965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34428457844737
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 11643656339456
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	h = Fn3385(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 48
		return base.B2i32(h != j)
	}
b:
	return 0
}
func Fn3996(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 65536905969665
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+112))
	n = m.T0[l].(func(*base.Module, int32, int64) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return n + (h + i)
	}
b:
	return 0
}
func Fn4015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 692030900535297
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 55671366090752
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	h = Fn4004(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 48
		return base.B2i32(h != j)
	}
b:
	return 0
}
func Fn4086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, f, b, g, h, i, j, k, l, e, n, o int32
	c = l2
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40238
	if l1 != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
		if c != 0 {
			e = 44
		} else {
			e = 40
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1+e)))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 16
		return
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 155464
	if l1 != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
		m.G0 = b + 16
		return
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4184(m *base.Module) int32 {
	a := m.M
	var i, j, b, d, e, c, k, f, l, n, o, p, g, h int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, _consts[43]))
	if e != 0 {
		g = d
		h = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26442
	c = Fn22911(m, 82677496)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(f)
	*(*int32)(unsafe.Add(a, _consts[43])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = p
	h = c
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return h
b:
	return 0
}
func Fn4216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 652199373832193
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 55671366090752
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	h = Fn4004(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 48
		return base.B2i32(h != j)
	}
b:
	return 0
}
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 213313845723137
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 144843477090304
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	h = Fn4288(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 48
		return base.B2i32(h != j)
	}
b:
	return 0
}
func Fn4466(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4293
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82654536)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4294
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3662(m, c, 2048)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn4615(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9519
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn4510(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9521
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d == 1 {
		goto c
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(d == e))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(base.B2i32(j == e))
c:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return c
a:
	return 0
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
}
func Fn4719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39083
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39084
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn4900(m, l1, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39085
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn4898(m, l1, j, -1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return base.B2i32(h != l)
	}
a:
	return 0
}
func Fn4726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156852205649921
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 36521
	if l3 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	h = Fn4900(m, l3, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	if h == l1 {
		goto c
	}
	c = -1
d:
	return c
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
c:
	c = l1
	goto d
}
func Fn4816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, c int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9264
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 != 0 {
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
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+104))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	if l == h {
		goto c
	}
	c = -1
d:
	return c
a:
	return 0
c:
	c = 1
	goto d
}
func Fn4819(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	_, _ = d, j
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9279
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9280
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9281
	j = Fn1586(m, c, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9282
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
func Fn4832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i, j int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16737487552513
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3898
	if l1 < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(g <= l1) {
		h = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		m.G0 = b + 32
		return h
	}
c:
	Fn22930(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn4833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16746077487105
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3900
	if l1 < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(g <= l1) {
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2))) = l2
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 32
		return
	}
c:
	Fn22930(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn4898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16634408337409
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3874
	if l1 < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(g <= l1) {
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2))) = l2
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 32
		return
	}
c:
	Fn22930(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn4899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9190
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9191
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn4900(m, l1, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9192
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l1, j, -1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return base.B2i32(h != l)
	}
a:
	return 0
}
func Fn4900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i, j int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16642998272001
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3876
	if l1 < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(g <= l1) {
		h = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		m.G0 = b + 32
		return h
	}
c:
	Fn22930(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn4946(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	_, _ = d, j
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39199
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39201
	j = Fn1586(m, c, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39202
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
func Fn4955(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17493401796608
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4668(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4074
	if l2 != 0 {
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
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	m.G0 = b + 16
	return
}
func Fn4957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, e, c, d, h, i, j, k int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16685947944961
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3886
	d = l1 << 1
	if d < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(h <= d) {
		i = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return i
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
func Fn4958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16668768075777
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3882
	d = l1 << 1
	if d < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(h <= d) {
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2))) = l2
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 32
		return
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
	return
}
func Fn4996(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	_, _ = d, j
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39168
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39170
	j = Fn1586(m, c, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39171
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
func Fn5032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39010
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39011
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn4900(m, l1, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39012
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l1, j, -1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return base.B2i32(h != l)
	}
a:
	return 0
}
func Fn5072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 37546604101632
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4668(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8743
	if l2 != 0 {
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
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	m.G0 = b + 16
	return
}
func Fn5108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, l, c, n, o, p int32
	_ = j
	d = l2
	e = l3
	f = l4
	g = l5
	h = l6
	i = l7
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3777
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = Fn22911(m, 82690712)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3778
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4746(m, c, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(f)
		*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(i)
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(h)
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(g)
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn5127(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3835
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82719104)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 17334488006656
	Fn4911(m, c, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn5286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38971
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn4900(m, l1, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38973
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l1, j, -1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return base.B2i32(h != l)
	}
a:
	return 0
}
func Fn5291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38986
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38987
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn4900(m, l1, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38988
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l1, j, -1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return base.B2i32(h != l)
	}
a:
	return 0
}
func Fn5380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 820072465563650
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 82739976)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	j = Fn5381(m, d, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return j
}
func Fn5497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 415692704710657
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		Fn22909(m)
		a = m.M
		o = m.ExcPending
		if o != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if l1 != 0 {
			d = l1
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[44]))
			d = h
		}
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(c-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
}
func Fn5533(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, i, b, e, c, f, j, k, l, g, h, n int32
	_ = j
	d = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 413588170735617
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == d {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f < 1 {
		g = d
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96297
	j = Fn3624(m, c, f+-1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = 1
	h = l
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return g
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
func Fn5541(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104845
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn5523(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104846
	c = Fn22911(m, 82591976)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104848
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
a:
	return
}
func Fn5600(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k int32
	var l float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 49512
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82750104)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49513
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn5599(m, c, e, d, base.F64_mul(l1, l))
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn5683(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, b, g, c, h, i, j, e, k, l int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34334
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34335
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn16344(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34336
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = Fn5684(m, c, 0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = i
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return e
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
	return 0
}
func Fn5808(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104849
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn5523(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104850
	c = Fn22911(m, 82591976)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104851
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104852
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
a:
	return
}
func Fn5920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, e, c, i, d, j, f, k int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452534934175745
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if i == l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105365
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if j != l1 {
		f = 0
		goto c
	}
b:
	f = 1
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
a:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn6071(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, f, i, j, c, k, l, d, n, o int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 455541411282945
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = Fn12477(m, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106066
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	k = Fn9669(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	d = 1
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
func Fn6097(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72489
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[45]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = d | 1
	Fn6141(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72490
	e = Fn6142(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72491
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6098(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72593
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[46]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = d | 1
	Fn6143(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72594
	e = Fn6144(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72595
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6100(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72762
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[47]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = d | 1
	Fn6146(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72763
	e = Fn6147(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6101(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72918
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[48]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = d | 1
	Fn6148(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72919
	e = Fn6149(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6108(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 73406
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[49]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = d | 1
	Fn6156(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73407
	e = Fn6157(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73408
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6110(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 73731
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = d | 1
	Fn6159(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73732
	e = Fn6160(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6114(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74249
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[51]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = d | 1
	Fn6164(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74250
	e = Fn6165(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74251
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6134(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71911
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[52]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = d | 1
	Fn6133(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71912
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12283(m, e, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn6174(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, g, d, t, e, f, h, i int32
	var j, u, k, v, w, x int32
	var y int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74680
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
	y = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	s = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = s - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = t
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	v = Fn3469(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, _consts[55])) = v
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 187466
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83285864)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187467
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4617315517961601024
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
}
func Fn6748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 805284893163521
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+192))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
b:
	return 0
}
func Fn6749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 805293483098113
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+120))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4, l5, l6, l7, l8, l9)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
b:
	return 0
}
func Fn6750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 805302073032705
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+200))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
b:
	return 0
}
func Fn6806(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192124
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192125
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+120))
	m.T0[j].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn6829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194125
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194126
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+120))
	m.T0[j].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn6909(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 831587272884224
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 831552913145857
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = Fn6919(m, l0, h+-1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 48
		return i
	}
b:
	return 0
}
func Fn6934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193608
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn6919(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193609
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn6919(m, l0, l1+1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193610
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = Fn21053(m, c, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return j
	}
a:
	return 0
}
func Fn7215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, b, f, g, h, d, i, j, k, l, n, o, p, q, r int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	d = 2048
	i = base.I32_div_s(l0-h, d)
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204976
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(l0-k, d)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 16
	return
}
func Fn7637(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, b, l, e, f, n, o, p int32
	var c, d, g, h, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 727249632362497
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == j {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	f = Fn12595(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(c, c) != 0 {
		h = c
		goto d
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
	i = d
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return float64(0)
d:
	i = h
	goto e
a:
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
func Fn7658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203319
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82797704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203320
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = float64(20)
	Fn6731(m, c, d, d, float64(10), float64(0), d)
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
func Fn7737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k int32
	var d, e float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 210385
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82797704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210386
	d = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	e = float64(1.5)
	Fn6731(m, c, d, e, base.F64_mul(d, float64(0.5)), float64(0), e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn7822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, b, e, c, d, j, k, f, l, g, n int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l3 < l2 {
		g = e
		goto b
	}
	c = l2
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124195
	d = Fn7812(m, l0, c, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	Fn7814(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = c + 1
	if f <= l3 {
		c = f
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = l
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
d:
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
func Fn7845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, b, e, c, d, j, k, f, l, g, n int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l3 < l2 {
		g = e
		goto b
	}
	c = l2
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124198
	d = Fn7812(m, l0, l4, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	Fn7814(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = c + 1
	if f <= l3 {
		c = f
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = l
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
d:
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
func Fn8060(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, g, d, t, e, f, h, i int32
	var j, u, k, v, w, x int32
	var y int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79614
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
	y = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	s = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = s - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = t
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	v = Fn3469(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, _consts[57])) = v
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8070(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79916
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[58]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = d | 1
	Fn8074(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79917
	e = Fn8075(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79918
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9043(m, l0, 0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65875
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[59]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = d | 1
	Fn8439(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65876
	e = Fn8441(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65877
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8461(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18105
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82878672)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn8811(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64704
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = d | 1
	Fn8812(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64705
	e = Fn8813(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64706
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9032(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4729
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[62]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = d | 1
	Fn9033(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[63]))
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
b:
	return
}
func Fn9150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 288024801837056
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[64]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = c | 1
	Fn9151(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn9374(m *base.Module, l0 float64) {
	a := m.M
	var e, f, b, d, c, g, h, i, j int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if base.F64_le(l0, float64(0)) == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15891
	c = Fn22911(m, 82587408)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15892
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn1605(m, c, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15893
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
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
func Fn9488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174975
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn9482(m, l0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+160))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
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
func Fn9574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177908
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn9569(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177910
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+152))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c, l1)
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
func Fn9575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177911
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn9569(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177913
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+148))
	m.T0[k].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
}
func Fn9628(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103973
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82921216)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[66]))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn9629(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103975
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82921216)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[67]))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn9630(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103977
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82921216)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[68]))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn9631(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103979
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82921216)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[69]))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn9632(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103981
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82921216)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[70]))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn9661(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, e, l int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 464925914824705
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, _consts[71]))
	if d&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = d | 1
	Fn9604(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[72]))
	if c != j {
		e = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = base.B2i32(k == c)
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return e
b:
	return 0
}
func Fn9664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109518
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109519
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10203(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 452010948165632
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[73]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = c | 1
	Fn10202(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	if l0 == 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105243
	i = *(*int32)(unsafe.Add(a, _consts[74]))
	j = Fn5514(m, l0, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn10215(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64985
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[75]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = d | 1
	Fn10216(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64986
	e = Fn10217(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64987
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10347(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 700633720029185
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+132))
	n = m.T0[j].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return base.F64_add(n, float64(6))
	}
b:
	return float64(0)
}
func Fn10348(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 700642309963777
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+136))
	n = m.T0[j].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return base.F64_add(n, float64(6))
	}
b:
	return float64(0)
}
func Fn10354(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 700826993557505
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+132))
	n = m.T0[j].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return base.F64_add(n, float64(10))
	}
b:
	return float64(0)
}
func Fn10355(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 700835583492097
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+136))
	n = m.T0[j].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return base.F64_add(n, float64(10))
	}
b:
	return float64(0)
}
func Fn10356(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 700844173426689
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+128))
	n = m.T0[j].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return base.F64_add(n, float64(20))
	}
b:
	return float64(0)
}
func Fn10372(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 702141253550081
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+128))
	n = m.T0[j].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return base.F64_add(n, float64(30))
	}
b:
	return float64(0)
}
func Fn10383(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 701827720937473
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+128))
	n = m.T0[j].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return base.F64_add(n, float64(48))
	}
b:
	return float64(0)
}
func Fn10409(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 766037482012673
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+128))
	n = m.T0[j].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return base.F64_add(n, float64(60))
	}
b:
	return float64(0)
}
func Fn10585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429002808360960
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[76]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = c | 1
	Fn10589(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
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
func Fn10685(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, e, i, j, k, l int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 812736661422082
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == f {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto a
	}
	i = Fn2923(m, d, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return base.B2i32(i < 1)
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
func Fn10711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, i, j, k, d, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158109
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158110
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn11759(m, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158111
	j = Fn11759(m, l1, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = base.B2i32(0 < j)
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return d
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
func Fn10732(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, g, b, f, c, d, h int32
	var i, j float64
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 529247345049602
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = f
		i = *(*float64)(unsafe.Add(a, uint32(c)+16))
		j = *(*float64)(unsafe.Add(a, uint32(d)+16))
		m.G0 = b + 32
		return base.F64_mul(j, i)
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
	return float64(0)
}
func Fn10741(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124433
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+108))
	c = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124435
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
	l = Fn11791(m, c)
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
func Fn10807(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, g, d, t, e, f, h, i int32
	var j, u, k, v, w, x int32
	var y int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75379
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
	y = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	s = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = s - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = t
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75380
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	v = Fn3469(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = v
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10814(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75459
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[79]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = d | 1
	Fn10826(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75460
	e = Fn10827(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75461
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10842(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, d, c, e, f, i, j int32
	var k float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 557095912996865
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129710
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(e <= 0) {
		f = -8
		k = *(*float64)(unsafe.Add(a, uint32((c+19)&f+e<<3+f)))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		m.G0 = b + 32
		return k
	}
	Fn22930(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	return float64(0)
}
func Fn11055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n int32
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 561914866302978
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn2054(m, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130833
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	return
b:
	j = Fn4068(m, c, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
}
func Fn11120(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, e, i, j, k, l int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 690935683874818
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160873
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto a
	}
	i = Fn10703(m, d, e)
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
func Fn11310(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, h, c, i, j, d, k, l int32
	var n float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157182
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if i&c != 0 {
		goto a
	}
	Fn18259(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157183
	d = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = Fn11222(m, l0, l1, d, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return base.F64_add(n, float64(4))
	}
b:
	return float64(0)
}
func Fn11370(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128253
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82509904)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn11767(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn419(m, c, j, d)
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
func Fn11467(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 86449
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82509904)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86450
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn11767(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn419(m, c, j, d)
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
func Fn11707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169675
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-6857) {
		c = l1
		goto a
	}
	j = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169676
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn11703(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn11727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, e, n, o, p, q, r int32
	var s, t, u, v, w int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186642
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82682920)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186643
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	e = 2048
	n = base.I32_div_s(c-l, e)
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	o = *(*int32)(unsafe.Add(a, _consts[84]))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = base.I32_div_s(c-q, e)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
}
func Fn11799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106207
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-5069) {
		c = l1
		goto a
	}
	j = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106208
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn11759(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn11828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, c, d, i, j, k, l, e, f, n int32
	var o, p, q int64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, _consts[85]))
	if i != j {
		e = c
		f = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162484
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = Fn11793(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	p = base.I64_div_s(o, int64(86400000))
	q = base.I64_rem_s(p, int64(7))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = base.B2i32(q == 6)
	f = l
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return e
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
	return 0
}
func Fn11838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 430488867045376
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[86]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = c | 1
	Fn11837(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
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
func Fn11882(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, e, j, d, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191070210097153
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
	e = Fn3477(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44488
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = Fn22911(m, 83034728)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn11893(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13171
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = d | 1
	Fn11894(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13172
	e = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn11895(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return j
	}
b:
	return 0
}
func Fn11950(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56289841381377
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = Fn3632(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13108
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = Fn3632(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return j + h*31 + 961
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
func Fn12026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k, l, n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52632
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83039216)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52633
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
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	k = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l, n)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(j, k)
	m.G0 = b + 32
	return c
}
func Fn12080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101634
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101635
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+192))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
b:
	return 0
}
func Fn12183(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, b, f, c, r, s, g, h, d, i, j, k, l, t, n int32
	var o int32
	var p, u, v float64
	e = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_eq(p, float64(0)) != 0 {
		n = f
		o = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25402
	c = Fn22907(m, 82492040, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(b))) = p
	s = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(s-16)+12)) = b
	if g < 1 {
		goto c
	}
	h = b
	d = (c + 19) & -8
	i = g
d:
	j = (h + 7) & -8
	v = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(d))) = v
	k = 8
	l = i + -1
	if l != 0 {
		h = j + k
		d = d + k
		i = l
		goto d
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = t
	o = c
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return o
b:
	return 0
}
func Fn12254(m *base.Module, l0 float64) float64 {
	a := m.M
	var c, g, b, d, h, e int32
	var i, f float64
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if base.F64_gt(l0, float64(0.04045)) == c {
		f = base.F64_div(l0, float64(12.92))
		e = d
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104034
		i = Fn1564(m, base.F64_div(base.F64_add(l0, float64(0.055)), float64(1.055)), float64(2.4))
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		f = i
		e = h
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return f
}
func Fn12257(m *base.Module, l0 float64) float64 {
	a := m.M
	var f, g, b, c, h, d int32
	var i, e float64
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if base.F64_le(l0, float64(0.0031308)) != 0 {
		e = base.F64_mul(l0, float64(12.92))
		d = c
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104033
		i = Fn1564(m, l0, float64(0.4166666666666667))
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		e = base.F64_add(base.F64_mul(i, float64(1.055)), float64(-0.055))
		d = h
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 16
	return e
}
func Fn12370(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25744
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83049104)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[89]))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn12385(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, e, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110552458199042
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, _consts[90]))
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
	e = Fn12270(m, c, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25741
	k = Fn12370(m, e)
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
func Fn12483(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41102
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[91]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = d | 1
	Fn12459(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41103
	e = Fn3469(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41104
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = Fn12484(m, e)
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
func Fn12570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 164029
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164030
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191673
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn12648(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191675
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+152))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c, l1)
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
func Fn12845(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186861
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn22911(m, 83074192)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186862
	i = *(*int32)(unsafe.Add(a, _consts[93]))
	c = Fn15604(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn5098(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56693
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56694
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+184))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return k
	}
b:
	return 0
}
func Fn12995(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175200
	i = Fn12186(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 16
	return
}
func Fn13017(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101568
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = Fn12116(m, c, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101570
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	Fn13489(m, d, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return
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
	return
}
func Fn13095(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137404
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83084304)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137406
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn13094(m, c, k, l, l1, l2)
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
func Fn13127(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j int64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 576801222950913
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134298
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		j = *(*int64)(unsafe.Add(a, uint32(c)+8))
		g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))+4))
		Fn25259(m, g, base.F32_demote_f64(l1), base.F32_demote_f64(l2), base.F32_demote_f64(l3), base.F32_demote_f64(l4), base.F32_demote_f64(l5), base.F32_demote_f64(l6))
		a = m.M
		*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l6
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l5
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 32
		return
	}
a:
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn13182(m *base.Module) {
	a := m.M
	var l, n, b, o, c, p, g, q, h, d, r, e, f, i, j, s int32
	var k, t int32
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 672514569142272
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	c = Fn22907(m, 82491528, 8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 42949672986
	g = 16
	*(*int64)(unsafe.Add(a, uint32(b+g))) = 42949672973
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 304942678094
	*(*int64)(unsafe.Add(a, uint32(b))) = 347892350857
	q = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = q - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(d)+12))
		e = c + 12
		f = r
		i = h
		for {
			j = f + 4
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
			s = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(s)
			k = i + -1
			if k != 0 {
				e = e + 1
				f = j
				i = k
				continue
			}
			break
			break
		}
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = c
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 48
	return
}
func Fn13194(m *base.Module) {
	a := m.M
	var n, o, b, p, c, q, g, r, h, d, s, e, f, i, j, k int32
	var t, l, u int32
	_ = n
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 445890619768832
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	c = Fn22907(m, 82492552, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 30064771078
	g = 16
	*(*int64)(unsafe.Add(a, uint32(b+g))) = 17179869190
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589934594
	r = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = r - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)+12))
		e = (c + 15) & -4
		f = s
		i = h
		for {
			j = 4
			k = f + j
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
			t = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			l = i + -1
			if l != 0 {
				e = e + j
				f = k
				i = l
				continue
			}
			break
			break
		}
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
	return
}
func Fn13315(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, d, c, j, k, l, e, n, o, f, g, p, q int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 444249942261761
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967293 < uint32(l+-5089) {
		f = c
		g = d
		goto c
	}
	e = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = e
	g = o
c:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*uint8)(unsafe.Add(a, uint32(f)+97)) = uint8(p)
	m.G0 = b + 32
	return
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
b:
	return
}
func Fn13318(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, d, h, c, i, j, k, l, n, e, o int32
	_ = i
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h == f {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185681
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	i = Fn1586(m, c, 62)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185682
	Fn13320(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = n
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return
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
	return
}
func Fn13319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, c, f, g, h, i, d, n, o, j, p, e, q int32
	_, _ = k, n
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g < f {
		e = c
		goto a
	}
	h = g * l1
	if h < 1 {
		e = c
		goto a
	}
	i = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185686
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	n = Fn1586(m, d, 32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	j = i + -1
	if j != 0 {
		i = j
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = p
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return
d:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn13351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, c, g, i, j, k, l, n, o, d, e int32
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if l1|l2 == f {
		d = c
		e = 1
		goto a
	}
	if l1 != 0 {
		goto b
	}
	d = c
	e = 0
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 16
	return e
b:
	g = 0
	if l2 == g {
		d = c
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25464
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+80))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		d = o
		e = l
		goto a
	}
	return 0
}
func Fn13447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179586
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82673568)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13536(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i int32
	var j, k, l, n, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179631
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83102656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	j = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	d = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_mul(base.F64_add(l, n), d)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_mul(base.F64_add(k, j), d)
	m.G0 = b + 32
	return c
}
func Fn13716(m *base.Module, l0 float64, l1 float64, l2 float64, l3 int32) int32 {
	a := m.M
	var e, f, g, c, h, b, i, d, j, k, l, n int32
	_ = f
	e = l3
	f = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 186351
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	b = Fn22911(m, 83117968)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = l1
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(b-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = c + 32
	return b
}
func Fn13717(m *base.Module, l0 float64, l1 float64, l2 float64, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, c, h, b, i, d, j, k, l, n int32
	_ = f
	e = l4
	f = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 186353
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	b = Fn22911(m, 83117968)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = l1
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(b-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = c + 32
	return b
}
func Fn13724(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if base.F64_ne(l1, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99906
	c = Fn22911(m, 82573472)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99907
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99908
	Fn22925(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return
a:
	return
}
func Fn13747(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17051
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83113960)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.I32_div_s(c-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return c
}
func Fn13778(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 821648718561281
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 66980014981120
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	h = Fn22911(m, 83103848)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 48
		return h
	}
b:
	return 0
}
func Fn13782(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193190
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83116056)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193191
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13783(m, c, l1, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13886(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k int64
	var l, n, o, p float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 87843
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn22911(m, 83120072)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87844
	k = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+57)))
	Fn13687(m, c, l, n, o, p, b, 1, h, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13887(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k int64
	var l, n, o, p float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 87845
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn22911(m, 83120072)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87846
	k = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+56)))
	Fn13687(m, c, l, n, o, p, b, h, 1, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13906(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, g, d, t, e, f, h, i int32
	var j, u, k, v, w, x int32
	var y int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80834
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
	y = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	s = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = s - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = t
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80835
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	v = Fn3469(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, _consts[98])) = v
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13979(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186878
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186879
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+120))
	m.T0[j].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn13983(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, g, h, i, j, k, l, d, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	g = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if g != 0 {
		d = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12016
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12017
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+128))
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = l
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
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
func Fn14005(m *base.Module) {
	a := m.M
	var b int32
	b = 0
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
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	Fn25600(m, 83126160, 14)
	a = m.M
	return
}
func Fn14036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 436600605507584
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[114]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = c | 1
	Fn14035(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn14269(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114448
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114449
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = Fn1846(m, l0, c+-1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 32 {
		d = 1
		goto d
	}
c:
	d = 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return d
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
	return 0
}
func Fn14344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_, _ = h, j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 453746114953217
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = Fn3462(m, c, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105648
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = Fn3462(m, d, l1, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn14347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_, _ = h, j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 453784769658881
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = Fn3462(m, c, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105657
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = Fn3462(m, d, l1, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn14418(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var f, g, b, h, d, i, j, k int32
	var e, c float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108460
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108461
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	d = Fn14409(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		c = l2
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(e, float64(0)) != 0 {
		c = l2
		goto b
	}
	c = e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return c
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
a:
	return float64(0)
}
func Fn14442(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n int32
	var e int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114600
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 83146392)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[115])) = c
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
}
func Fn14504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, e, f, h, i, j, k, c, l int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, _consts[116]))
	if f == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[117]))
	if f != i {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100563
	if l1 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	c = base.B2i32(j == 0)
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return c
b:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100564
	if l1 == 0 {
		goto b
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
	c = k
	goto a
d:
	return 0
}
func Fn14567(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, e, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 174745039405057
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = Fn14558(m, l0, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40687
	d = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = Fn14558(m, l0, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = f
		goto c
	}
b:
	e = 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return e
a:
	return 0
}
func Fn14649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121793
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83157776)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121794
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83164784)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121795
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn14666(m, c, l0, d, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn14743(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137141
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137142
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3617(m, c, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn3712(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return j
	}
a:
	return 0
}
func Fn14794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 131690
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+100))
	c = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131692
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
	l = Fn3475(m, c, l1)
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
func Fn14811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 142419
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82645600)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142420
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14891(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k int32
	var l float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162107
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = Fn14883(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn14884(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162109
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
	return float64(0)
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = b + 32
	return l
}
func Fn15014(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64010
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[120]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = d | 1
	Fn15015(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64011
	e = Fn15016(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64012
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15036(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54314
	i = Fn3469(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 16
	return
}
func Fn15154(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var g, h, d, i, b, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y int32
	var e, z, f, c float32
	_ = g
	g = 0
	h = m.G0
	d = h - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 48567
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	b = Fn15136(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 48568
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 48570
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = base.F32_convert_i32_s(k)
	switch int32(2) {
	case 0, 8:
		goto d
	case 1:
		goto e
	case 2, 9:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	default:
		f = float32(0)
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	}
o:
	c = f
a:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = d + 32
	return base.F64_promote_f32(base.F32_neg(c))
b:
	return float64(0)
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
g:
	z = *(*float32)(unsafe.Add(a, uint32(b)+72))
	f = z
	goto o
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = base.F32_div(base.F32_mul(e, base.F32_convert_i32_s(w)), float32(1000))
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = base.F32_div(base.F32_mul(e, base.F32_convert_i32_s(v)), float32(1000))
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = base.F32_div(base.F32_mul(e, base.F32_convert_i32_s(t-u)), float32(1000))
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c = base.F32_div(base.F32_mul(e, base.F32_convert_i32_s(s)), float32(1000))
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = base.F32_div(base.F32_mul(e, base.F32_convert_i32_s(r)), float32(1000))
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = base.F32_div(base.F32_mul(e, base.F32_convert_i32_s(q)), float32(1000))
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = base.F32_div(base.F32_mul(e, base.F32_convert_i32_s(p)), float32(1000))
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = base.F32_div(base.F32_mul(e, base.F32_convert_i32_s(o)), float32(1000))
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = base.F32_div(base.F32_mul(e, base.F32_convert_i32_s(n)), float32(1000))
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = base.F32_div(base.F32_mul(e, base.F32_convert_i32_s(l)), float32(1000))
	goto a
}
func Fn15162(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, d, c, j, k, l, e, n, o, f, g, p, q int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 374443838799873
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967293 < uint32(l+-4507) {
		f = c
		g = d
		goto c
	}
	e = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = e
	g = o
c:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*uint8)(unsafe.Add(a, uint32(f)+76)) = uint8(p)
	m.G0 = b + 32
	return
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
b:
	return
}
func Fn15365(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 118773025603584
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[121]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = c | 1
	Fn15366(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27655
	h = Fn15367(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27656
	j = Fn15367(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 16
		return j | h<<8
	}
a:
	return 0
}
func Fn15392(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, c, k, l, n, h, i, o int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d < f {
		h = e
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27825
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	k = Fn19307(m, c, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = n
	i = k
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return i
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
func Fn15395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9655
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82673568)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9656
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22138
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22139
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 189339338276864
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[122]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = c | 1
	Fn15444(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
func Fn15539(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l int32
	var e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 726747121188865
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	e = base.F64_mul(l1, float64(0.5))
	Fn15497(m, c, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169211
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	Fn15497(m, d, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn15705(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, d, k, l int32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 682350044250113
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158873
	g = Fn21045(m, l0, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 92 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158874
	i = Fn21045(m, l0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = base.B2i32(i == 48)
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return d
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
	return 0
}
func Fn15706(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, d, k, l int32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 682337159348225
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158870
	g = Fn21045(m, l0, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 92 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158871
	i = Fn21045(m, l0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = base.B2i32(i == 117)
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return d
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
	return 0
}
func Fn15739(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = b
	*(*int32)(unsafe.Add(a, _consts[124])) = b
	*(*int32)(unsafe.Add(a, _consts[125])) = b
	*(*int32)(unsafe.Add(a, _consts[126])) = b
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	*(*int32)(unsafe.Add(a, _consts[128])) = b
	*(*int32)(unsafe.Add(a, _consts[129])) = b
	*(*int32)(unsafe.Add(a, _consts[130])) = b
	*(*int32)(unsafe.Add(a, _consts[131])) = b
	*(*int32)(unsafe.Add(a, _consts[132])) = b
	*(*int32)(unsafe.Add(a, _consts[133])) = b
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	*(*int32)(unsafe.Add(a, _consts[135])) = b
	*(*int32)(unsafe.Add(a, _consts[136])) = b
	Fn25600(m, 83206384, 14)
	a = m.M
	return
}
func Fn15889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, b, d, h, c, i, j, k, l, n, e, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l2 != 0 {
		e = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if h == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160350
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+148))
	m.T0[k].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = n
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return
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
b:
	return
}
func Fn15941(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 759801189498881
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	d = float64(0)
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+100))
	l = m.T0[k].(func(*base.Module, int32, int32, float64, float64) int32)(m, c, l1, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn16261(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 168894
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83233688)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.I32_div_s(c-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return c
}
func Fn16286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169905
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83102656)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169906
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169907
	j = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_sub(k, l)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return c
}
func Fn16327(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == e {
		d = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22226
	i = Fn16328(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22228
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	k = Fn1733(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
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
func Fn16531(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, e, c, h, i, j, k int32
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104595
	c = Fn22911(m, 82587408)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104597
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	k = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[137])))
	m.G0 = b + 32
	return k
a:
	return 0
}
func Fn16634(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59941
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[138]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = d | 1
	Fn16648(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59942
	e = Fn16649(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16635(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 60474
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[139]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = d | 1
	Fn16650(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60475
	e = Fn16651(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60476
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16915(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if base.F64_lt(l2, l1) == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188143
	c = Fn22911(m, 82573472)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188144
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188145
	Fn22925(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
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
func Fn17022(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148310
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn17019(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn7838(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = b + 32
	return k + 2
a:
	return 0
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
}
func Fn17251(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, g, c, d, h, i, j int32
	var k float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 646160649814017
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150448
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	k = Fn15477(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return base.F64_add(k, float64(4))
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
	return float64(0)
}
func Fn17409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 150128
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn17404(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = Fn17405(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150131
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
	j = Fn15501(m, c, n)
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
func Fn17417(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k, l float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 649274501103617
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151173
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = Fn16973(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151174
	l = Fn17418(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return base.F64_sub(k, l)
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
	return float64(0)
}
func Fn17521(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var p, q, b, r, g, s, t, e, u, v, f, w, x int32
	var l, n int64
	var y, h, i, z, A, B, C, c, D, j, k, E, F, G, H, d float64
	var o float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 187178
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	g = Fn22911(m, 83102656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187179
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = m.G0
	e = t - 16
	m.G0 = e
	l = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(l) {
		if 2146435071 < uint64(l) {
			c = base.F64_sub(l1, l1)
		} else {
			u = Fn25643(m, l1, e)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(e)+8))
			i = *(*float64)(unsafe.Add(a, uint32(e)))
			switch u & 3 {
			default:
				z = Fn25647(m, i, h, 1)
				a = m.M
				c = z
			case 1:
				A = Fn25648(m, i, h)
				a = m.M
				c = A
			case 2:
				B = Fn25647(m, i, h, 1)
				a = m.M
				c = base.F64_neg(B)
			case 3:
				C = Fn25648(m, i, h)
				a = m.M
				c = base.F64_neg(C)
			}
		}
	} else {
		if uint64(l) < 1045430272 {
			c = l1
		} else {
			y = Fn25647(m, l1, float64(0), 0)
			a = m.M
			c = y
		}
	}
	m.G0 = e + 16
	v = m.G0
	f = v - 16
	m.G0 = f
	n = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			d = base.F64_sub(l1, l1)
		} else {
			w = Fn25643(m, l1, f)
			a = m.M
			j = *(*float64)(unsafe.Add(a, uint32(f)+8))
			k = *(*float64)(unsafe.Add(a, uint32(f)))
			switch w & 3 {
			default:
				E = Fn25648(m, k, j)
				a = m.M
				d = E
			case 1:
				F = Fn25647(m, k, j, 1)
				a = m.M
				d = base.F64_neg(F)
			case 2:
				G = Fn25648(m, k, j)
				a = m.M
				d = base.F64_neg(G)
			case 3:
				H = Fn25647(m, k, j, 1)
				a = m.M
				d = H
			}
		}
	} else {
		if uint64(n) < 1044816030 {
			d = float64(1)
		} else {
			D = Fn25648(m, l1, float64(0))
			a = m.M
			d = D
		}
	}
	m.G0 = f + 16
	o = float64(8)
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_mul(c, o)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_mul(d, o)
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return g
}
func Fn17547(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, e, k, l int32
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 108193
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 83277080)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108194
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn17549(m, c, e, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn17566(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, e, c, i, j, d, f, k, l int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 449047420731393
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, _consts[141]))
	if i != j {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104553
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	f = d
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = b + 32
	return k
a:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn17647(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 186332861169664
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[142]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = c | 1
	Fn17646(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43385
	i = Fn17645(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43386
	k = Fn21097(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = base.B2i32(k != 0)
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn17684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 43555
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn17676(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43557
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	i = Fn1736(m, l2, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return i
}
func Fn17737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 43987
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43988
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = 0
	d = Fn13359(m, l1, c, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = Fn17738(m, l0, l1, l2, l3, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return j
	}
a:
	return 0
}
func Fn17788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, d, c, e, j, k, l, n, f, g, o int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 667897479299073
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 155508
	j = Fn17778(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = l
	g = j
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return g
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
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	f = d
	g = n
	goto d
a:
	return 0
}
func Fn17991(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, g, h, i int32
	var c float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156104
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn17505(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 != 0 {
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
	return float64(0)
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return base.F64_add(base.F64_mul(base.F64_add(c, base.F64_add(c, float64(13))), float64(0.5)), float64(0))
}
func Fn18059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, d, e, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71607
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn15667(m, l1, l2, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	d = 71609
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c != 0 {
		goto e
	}
	e = l3
f:
	k = Fn15667(m, l1, e, 0)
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
c:
	d = 71610
	goto d
e:
	e = l2
	goto f
}
func Fn18070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, d, e, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71465
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn15667(m, l1, l2, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	d = 71467
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c != 0 {
		goto e
	}
	e = l3
f:
	k = Fn15667(m, l1, e, 0)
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
c:
	d = 71468
	goto d
e:
	e = l2
	goto f
}
func Fn18191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i, j int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198831216001025
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46295
	if l1 < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(g <= l1) {
		h = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		m.G0 = b + 32
		return h
	}
c:
	Fn22930(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
}
func Fn18245(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_, _ = e, l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49650
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83302560)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, _consts[143])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49652
	d = Fn22911(m, 83302560)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 1
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
		l = 0
		*(*int32)(unsafe.Add(a, _consts[144])) = d
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 46249
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-3663) {
		c = l1
		goto a
	}
	j = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn18189(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn18331(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81976
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81978
	Fn18332(m, l0, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81979
	j = Fn1573(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return j
	}
a:
	return 0
}
func Fn18333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, c, d, e, j, k, l, f, n, g, o int32
	_, _ = h, k
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 < d {
		g = c
		goto b
	}
	e = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82027
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82028
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	k = Fn1723(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = n
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
d:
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
func Fn18346(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 88739
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88741
	Fn18347(m, l0, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88742
	j = Fn1573(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return j
	}
a:
	return 0
}
func Fn18348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, c, d, e, j, k, l, f, n, g, o int32
	_, _ = h, k
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 < d {
		g = c
		goto b
	}
	e = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88778
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88779
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	k = Fn1723(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = n
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
d:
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
func Fn18504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, e, d, i, c, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 820703825756163
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191086
	c = Fn22911(m, 83314144)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return c
	}
b:
	return 0
}
func Fn18570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, j, k, l, n, o int32
	var e, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 734701400621057
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	d = Fn13616(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171063
	if d == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = base.F64_add(e, e)
	k = Fn13583(m, d, f, f)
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
func Fn18795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189638
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+120))
	m.T0[j].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn19007(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, d, c, h, i, j int32
	var k float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 696673760182273
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn19005(m, b, l1, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162208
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
	return float64(0)
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = b + 32
	return base.F64_add(base.F64_add(k, float64(6)), float64(15))
}
func Fn19013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k, l int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 697348070047746
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == d {
		goto b
	}
	e = Fn18269(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162366
	if l1 == 0 {
		goto b
	}
	i = Fn12994(m, l1, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return i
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
	return 0
}
func Fn19038(m *base.Module) {
	a := m.M
	var e, f, b, g, h, i, j, k, l int32
	var c, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 739821001637888
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn17726(m, float64(2))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172254
	c = float64(4)
	d = float64(6)
	j = Fn17821(m, c, d, c, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[147])) = j
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn19062(m *base.Module) {
	a := m.M
	var f, b, c, g, h, i, j, k int32
	var d, e float64
	_ = g
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[148]))
	if c&1 != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = c | 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 725020544335872
	d = float64(5)
	e = float64(10)
	i = Fn17821(m, d, e, d, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = i
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn19240(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, b, d, c, h, i, j, k int32
	var e int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 127041
	c = Fn22911(m, 82587408)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 127042
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn1605(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 127043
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
	return e
a:
	return 0
}
func Fn19300(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 79577154060288
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = 1
	d = *(*int32)(unsafe.Add(a, _consts[151]))
	if d&c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = d | 1
	Fn19297(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18529
	if l0&64512 == 56320 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18530
	e = base.B2i32(base.B2i32(l0&64512 == 55296) != 0)
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return e
b:
	return 0
}
func Fn19342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26134
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83192128)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26135
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn15395(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, b, h, i, e, c, j, k, l, n, d, o, p int32
	var q, r int64
	_, _ = f, l
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62384399974400
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = m.G0
	e = 16
	c = i - e
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	q = Fn25633(m)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = c + e
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15358
	d = Fn22911(m, 83387520)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	r = base.I64_div_s(q, int64(1000))
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(r)
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 48
	return d
}
func Fn20396(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[152])) = b
	*(*int32)(unsafe.Add(a, _consts[153])) = b
	*(*int32)(unsafe.Add(a, _consts[154])) = b
	*(*int32)(unsafe.Add(a, _consts[155])) = b
	*(*int32)(unsafe.Add(a, _consts[156])) = b
	*(*int32)(unsafe.Add(a, _consts[157])) = b
	*(*int32)(unsafe.Add(a, _consts[158])) = b
	*(*int32)(unsafe.Add(a, _consts[159])) = b
	*(*int32)(unsafe.Add(a, _consts[160])) = b
	*(*int32)(unsafe.Add(a, _consts[161])) = b
	*(*int32)(unsafe.Add(a, _consts[162])) = b
	*(*int32)(unsafe.Add(a, _consts[163])) = b
	*(*int32)(unsafe.Add(a, _consts[164])) = b
	*(*int32)(unsafe.Add(a, _consts[165])) = b
	Fn25600(m, 83406576, 14)
	a = m.M
	return
}
func Fn20518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, c, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 540891001389056
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[166]))
	h = Fn1714(m, g, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125937
	j = *(*int32)(unsafe.Add(a, _consts[167]))
	k = Fn1736(m, j, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	c = 89313656
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = b + 16
	return o
b:
	c = 89313840
	goto c
a:
	return 0
}
func Fn20576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108360
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-5107) {
		c = l1
		goto a
	}
	j = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108361
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn20521(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn20586(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, h, c, i, j, k int32
	var l, n, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 98537
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	l = Fn20584(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98539
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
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
	return float64(0)
b:
	n = Fn20601(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	d = float64(5)
	return base.F64_add(base.F64_add(base.F64_add(l, n), d), d)
}
func Fn20590(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k, l float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102772
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102774
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = Fn2380(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102775
	l = Fn20594(m, l0, k)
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
func Fn20601(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n int32
	var o int64
	var p, d float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 441196220514305
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = Fn4342(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	d = float64(100)
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return d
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102726
	o = Fn20602(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = Fn20619(m, l0, o)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = p
		goto d
	}
a:
	return float64(0)
}
func Fn20889(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, g, h, c, i, j int32
	var k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 757086770167809
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 != 0 {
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
	k = Fn20863(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176274
	c = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn20865(m, l0, l1, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return base.F64_add(l, base.F64_add(k, float64(8)))
	}
a:
	return float64(0)
}
func Fn20935(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 773459185500161
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180087
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = Fn3491(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180088
	n = Fn20936(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return base.F64_mul(n, base.F64_convert_i32_s(h+(i^-1)))
	}
a:
	return float64(0)
}
func Fn20936(m *base.Module, l0 int32) float64 {
	a := m.M
	var i, j, b, e, f, c, g, k, l int32
	var h, d float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = float64(20)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == i {
		d = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180095
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g < 2 {
		d = h
		goto a
	}
	k = base.I32_div_s(f, g+-1)
	d = base.F64_convert_i32_s(k)
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return float64(0)
}
func Fn20953(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var d, c, e, b, f, g, h, i, j, k int32
	var l, n float64
	d = l4
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187108
	if l3 != 0 {
		l = *(*float64)(unsafe.Add(a, uint32(l3)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		n = *(*float64)(unsafe.Add(a, uint32(l3)+16))
		*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
		*(*float64)(unsafe.Add(a, uint32(l0)+32)) = n
		m.G0 = b + 16
		return
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 381513354969088
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[169]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = c | 1
	Fn20992(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
func Fn21012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, c, h, i, j, e, k, l int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44638
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44639
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn16344(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = Fn21013(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = i
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return e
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
	return 0
}
func Fn21050(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, e, c, h, i, j, k, l int32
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105146
	c = Fn22911(m, 82587408)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105147
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105148
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[170])))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return l
a:
	return 0
}
func Fn21073(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10650
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 83436392)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10651
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn21072(m, c, e, d, j+1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn21101(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, b, i, d, j, k, l, e, f, n, o, g, p int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 125082332561408
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	d = Fn21098(m, l0, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = 29126
	f = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	n = Fn2054(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = n
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 16
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29124
	k = Fn21098(m, l0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		g = c
		goto d
	}
	e = 29125
	f = 0
	goto c
a:
	return 0
}
func Fn21105(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, d, h, i, j, k, l, n, o, p, e, f int32
	var q float64
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l0 == c {
		e = d
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29146
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+100))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = Fn21106(m, l0, h, l, float64(0), 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = p
	f = base.F64_eq(q, float64(1))
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return f
a:
	return 0
}
func Fn21220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76184
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[171]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = d | 1
	Fn21221(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76185
	e = Fn21222(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76186
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9043(m, l0, 0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21252(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l int32
	var n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 164360
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+152))
	c = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164361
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
	return float64(0)
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = b + 32
	return n
}
func Fn21258(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, e, c, i, d, j, f, k int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 588487828963329
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137019
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j != 0 {
		goto b
	}
	f = 1
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
a:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = 0
	goto c
d:
	return 0
}
func Fn21309(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, b, f, c, j, k, d, l, n, g, h, o int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == e {
		g = f
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137066
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn7832(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137067
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = n
	h = l + j
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return h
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
func Fn21319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 178155243438080
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[172]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = c | 1
	Fn21320(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
func Fn21370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 42448
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn21368(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42449
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn21355(m, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	Fn21349(m, c, l1, d)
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
func Fn21430(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100211
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82590736)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100212
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1721(m, c, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21543(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var w, x, d, y, z, A, c, B, C, D, E, F, G, H int32
	var f, g, b, h, i, e, j, k, l, n, o, p, q, r, s, t float32
	var u, v float32
	_, _ = w, z
	w = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 408640368410624
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	f = float32(1)
	if base.F32_gt(l1, f) != 0 {
		g = f
	} else {
		g = l1
	}
	if base.F32_lt(l1, float32(0)) != 0 {
		b = float32(0)
	} else {
		b = g
	}
	h = float32(1)
	if base.F32_gt(l2, h) != 0 {
		i = h
	} else {
		i = l2
	}
	if base.F32_lt(l2, float32(0)) != 0 {
		e = float32(0)
	} else {
		e = i
	}
	z = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 408683318083584
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	j = float32(1)
	if base.F32_gt(b, j) != 0 {
		k = j
	} else {
		k = b
	}
	if base.F32_lt(b, float32(0)) != 0 {
		l = float32(0)
	} else {
		l = base.F32_mul(k, float32(255))
	}
	C = Fn2100(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 95155
	n = float32(1)
	if base.F32_gt(b, n) != 0 {
		o = n
	} else {
		o = b
	}
	if base.F32_lt(b, float32(0)) != 0 {
		p = float32(0)
	} else {
		p = base.F32_mul(o, float32(255))
	}
	D = Fn2100(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 95156
	q = float32(1)
	if base.F32_gt(b, q) != 0 {
		r = q
	} else {
		r = b
	}
	if base.F32_lt(b, float32(0)) != 0 {
		s = float32(0)
	} else {
		s = base.F32_mul(r, float32(255))
	}
	E = Fn2100(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 95157
	t = float32(1)
	if base.F32_gt(e, t) != 0 {
		u = t
	} else {
		u = e
	}
	if base.F32_lt(e, float32(0)) != 0 {
		v = float32(0)
	} else {
		v = base.F32_mul(u, float32(255))
	}
	F = Fn2100(m, v)
	a = m.M
	Fn1598(m, l0, C, D, E, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = c + 16
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = b
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = d + 16
	return
}
func Fn21554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + base.I64_extend_i32_s(l3)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 407575216521217
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+100))
	m.T0[j].(func(*base.Module, int32, int32, int32, int32))(m, c, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn21710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53804
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 3902 {
		c = l1
		goto a
	}
	j = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53805
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn21706(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return l
	}
b:
	return 0
}
func Fn21754(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 817302211657728
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[173]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = c | 1
	Fn21753(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190294
	Fn21424(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -1
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 7
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return
	}
b:
	return
}
func Fn21872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n int32
	var c int64
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 898730496622592
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn22911(m, 82675720)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return
}
func Fn21897(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 856772961107968
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[174]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199484
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199485
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn21905(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 856798730911744
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[177]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199490
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199491
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn21906(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 856785846009856
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199487
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199488
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn21907(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 856811615813632
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[179]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199493
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199494
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn22004(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 857206752804864
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[180]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199585
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199586
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn22007(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 857498810580992
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[181]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199653
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199654
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn22009(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 857537465286656
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[182]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199662
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199663
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn22010(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 857550350188544
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[183]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199665
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199666
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn22011(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 857563235090432
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[184]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199668
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199669
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn22012(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 857576119992320
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[185]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199671
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199672
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn22013(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 857589004894208
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[186]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199674
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199675
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn22014(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 857601889796096
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[187]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199677
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199678
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn22015(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	var n, o, p float32
	_, _ = c, k
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 857614774697984
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[188]))
	n = Fn21900(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199680
	o = Fn21867(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199681
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto b
	}
	Fn22774(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	p = *(*float32)(unsafe.Add(a, _consts[176]))
	m.G0 = b + 16
	return base.F32_mul(p, base.F32_mul(n, o))
a:
	return float32(0)
}
func Fn22049(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, c, j, k, l, n, o, p, f, g, q int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if -1 < e {
		f = d
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211814
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+112))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = p
	g = n
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return g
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
func Fn22050(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, c, j, k, l, n, o, p, f, g, q int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if -1 < e {
		f = d
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211816
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = p
	g = n
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return g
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
func Fn22138(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n int32
	_, _ = d, l
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208055
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[189]))
	h = Fn22523(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208056
	c = Fn22911(m, 83490080)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208057
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22563(m, c, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		*(*int32)(unsafe.Add(a, _consts[191])) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 859929762070528
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[192]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[192])) = c | 1
	Fn22184(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn22318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 846585298681856
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[193]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = c | 1
	Fn22516(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197112
	h = *(*int32)(unsafe.Add(a, _consts[194]))
	i = *(*int32)(unsafe.Add(a, _consts[195]))
	j = Fn22528(m, h, i, l0, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 16
		return j
	}
b:
	return 0
}
func Fn22319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 197248
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[193]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197249
	c = Fn22911(m, 83497056)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22529(m, c)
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
func Fn22340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 197327
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[193]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197328
	c = Fn22911(m, 83490080)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197329
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22535(m, c)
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
func Fn22370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 197591
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[193]))
	if e&d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197592
	c = Fn22911(m, 83499104)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197593
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return c
	}
b:
	return 0
}
func Fn22410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 198263
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[193]))
	if e&d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198264
	c = Fn22911(m, 83487360)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198265
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return c
	}
b:
	return 0
}
func Fn22452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 197317
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[193]))
	if e&d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197318
	c = Fn22911(m, 83497568)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197319
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return c
	}
b:
	return 0
}
func Fn22505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199332
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[193]))
	if e&d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199333
	c = Fn22911(m, 83475448)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199334
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return c
	}
b:
	return 0
}
func Fn22513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 846602478551040
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[193]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = c | 1
	Fn22516(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197116
	h = *(*int32)(unsafe.Add(a, _consts[196]))
	i = *(*int32)(unsafe.Add(a, _consts[197]))
	j = Fn22528(m, h, i, l0, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 16
		return j
	}
b:
	return 0
}
func Fn22514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 846611068485632
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[193]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = c | 1
	Fn22516(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197118
	h = *(*int32)(unsafe.Add(a, _consts[198]))
	i = *(*int32)(unsafe.Add(a, _consts[199]))
	j = Fn22528(m, h, i, l0, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 16
		return j
	}
b:
	return 0
}
func Fn22515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 846593888616448
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[193]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = c | 1
	Fn22516(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197114
	h = *(*int32)(unsafe.Add(a, _consts[200]))
	i = *(*int32)(unsafe.Add(a, _consts[201]))
	j = Fn22528(m, h, i, l0, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 16
		return j
	}
b:
	return 0
}
func Fn22524(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 889208554127360
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 207036
	if l1 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[1]))
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = base.I32_div_s(l0-j, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
		*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l3
		*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 16
		return
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 893138449203200
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 207951
	if l3 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		l = *(*int32)(unsafe.Add(a, uint32(l3)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
		m.G0 = b + 16
		return
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, c, h, i, j, k int32
	_ = e
	d = l1
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 835534347829248
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[202]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[202])) = c | 1
	Fn22547(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 194539
	Fn22562(m, l0, l2, l3, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 194540
	Fn22633(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn22581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float32, l4 int32, l5 float32, l6 int32, l7 float32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 894422644424704
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(f)
	*(*float32)(unsafe.Add(a, uint32(l0)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*float32)(unsafe.Add(a, uint32(l0)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l4
	*(*float32)(unsafe.Add(a, uint32(l0)+44)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l6
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return
}
func Fn22702(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n float32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209087
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209088
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209090
	h = Fn22006(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = Fn22008(m, c, g, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return base.F32_div(n, float32(18))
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
	return float32(0)
}
func Fn22730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, e, j, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 874283542773762
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == f {
		goto b
	}
	c = Fn21858(m, l1, d, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203562
	if c == e {
		goto b
	}
	j = Fn21946(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn22916(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, c, k, l, n, f, d, g, o, p, q, r int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 758744627544065
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == h {
		goto b
	}
	c = Fn1707(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(c)+8))
		n = m.G0
		f = 144
		d = n - f
		m.G0 = d
		g = Fn25621(m, (c+13)&-2, l)
		a = m.M
		o = Fn25103(m, g, d)
		a = m.M
		Fn88(m, g)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(d)+24))
		m.G0 = d + f
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return base.B2i32(o == 0) & base.B2i32(p&61440 == 16384)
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
func Fn22917(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, c, k, l, n, f, d, g, o, p, q, r int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 758757512445953
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == h {
		goto b
	}
	c = Fn1707(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176663
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(c)+8))
		n = m.G0
		f = 144
		d = n - f
		m.G0 = d
		g = Fn25621(m, (c+13)&-2, l)
		a = m.M
		o = Fn25103(m, g, d)
		a = m.M
		Fn88(m, g)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(d)+24))
		m.G0 = d + f
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return base.B2i32(o == 0) & base.B2i32(p&61440 != 16384)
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
func Fn22963(m *base.Module, l0 float64) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k int32
	var l int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 164411348090881
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22964(m, l0, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38281
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if -1 < d {
		e = d
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e = d + base.B2i32(100000000000000000 < l)
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return e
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
func Fn23047(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92173
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn23043(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92175
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+112))
	l = m.T0[k].(func(*base.Module, int32, int64) int32)(m, c, l1)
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
func Fn23048(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92176
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn23043(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92178
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+100))
	l = m.T0[k].(func(*base.Module, int32, int64) int32)(m, c, l1)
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
func Fn23050(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92202
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn23043(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92204
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+104))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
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
func Fn23137(m *base.Module, l0 int64) {
	a := m.M
	var G, H, I, j, p, q, k, r, J, K, s, L, d, N, O, P int32
	var l, Q, R, S, T, t, U, V, W, e, X, Y, Z, aa, u, ab int32
	var ac, ad, ae int32
	var f, af, ag, i, v, n, w, g, x, y, z, ah, A, B, o, ai int64
	var b, c, C, aj, ak, al, am, an, D, h, E, F int64
	_, _, _, _ = G, H, Z, ad
	G = 0
	f = *(*int64)(unsafe.Add(a, _consts[204]))
	af = base.I64_div_s(f, int64(2))
	ag = int64(*(*int32)(unsafe.Add(a, _consts[205])))
	i = f - ag
	if f < l0 {
		goto e
	}
	if i <= af {
		goto f
	}
e:
	v = i << 1
	if v < l0 {
		goto g
	}
	n = v
h:
	w = *(*int64)(unsafe.Add(a, _consts[206]))
	if n < w {
		goto i
	}
	g = w
j:
	if g == f {
		goto a
	}
	x = 8
	y = base.I64_rem_s(g, x)
	if y == 0 {
		goto k
	}
	z = g - y + x
l:
	b = z
m:
	c = *(*int64)(unsafe.Add(a, _consts[204]))
	if b == c {
		goto b
	}
	if b <= c {
		goto n
	}
	Fn25598(m, b)
	a = m.M
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, _consts[211])) = I
	C = 2048
	aj = base.I64_div_s(c, C)
	j = base.I32_wrap_i64(aj)
	p = 1
	ak = *(*int64)(unsafe.Add(a, _consts[204]))
	al = base.I64_div_s(ak, C)
	q = base.I32_wrap_i64(al)
	if q+p <= j+p {
		goto o
	}
	k = j<<1 + 2
	r = q - j
p:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*uint16)(unsafe.Add(a, uint32(K+k))) = uint16(J)
	s = r + -1
	if s != 0 {
		k = k + 2
		r = s
		goto p
	}
o:
	L = 0
	d = *(*int32)(unsafe.Add(a, _consts[207]))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N == L {
		goto q
	}
	O = 0
	P = Fn23156(m, d)
	a = m.M
	l = d + P
	*(*int32)(unsafe.Add(a, _consts[207])) = l
	am = b - c
	*(*uint32)(unsafe.Add(a, uint32(l)+4)) = uint32(am)
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	Q = *(*int32)(unsafe.Add(a, _consts[211]))
	R = *(*int32)(unsafe.Add(a, _consts[208]))
	S = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, uint32(Q+R<<2))) = S
	T = *(*int32)(unsafe.Add(a, _consts[208]))
	t = 1
	*(*int32)(unsafe.Add(a, _consts[208])) = T + t
	U = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, _consts[209])) = U + t
a:
	return
f:
	ah = base.I64_div_s(f, int64(4))
	if ah <= i {
		goto a
	}
	A = i * 3
	B = *(*int64)(unsafe.Add(a, _consts[213]))
	if B < A {
		goto r
	}
	o = B
s:
	ai = base.I64_rem_s(o, int64(8))
	b = o - ai
	goto m
g:
	n = l0
	goto h
i:
	g = n
	goto j
k:
	z = g
	goto l
r:
	o = A
	goto s
b:
	goto a
n:
	W = 0
	e = *(*int32)(unsafe.Add(a, _consts[207]))
	an = int64(*(*int32)(unsafe.Add(a, _consts[2])))
	D = base.I64_extend_i32_s(e) - an
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == W {
		h = D
		goto t
	}
	Y = Fn23156(m, e)
	a = m.M
	h = D + base.I64_extend_i32_s(Y)
t:
	if h <= b {
		goto u
	}
	if h != c {
		E = h
		goto c
	}
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V + base.I32_wrap_i64(b-c)
	goto a
d:
	Fn25598(m, F)
	a = m.M
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, _consts[211])) = ae
	goto b
v:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac + base.I32_wrap_i64(b-c)
	F = b
	goto d
c:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[208]))
	u = -1
	*(*int32)(unsafe.Add(a, _consts[208])) = aa + u
	ab = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, _consts[209])) = ab + u
	F = E
	goto d
u:
	if b != h {
		goto v
	}
	E = b
	goto c
}
func Fn23139(m *base.Module) {
	a := m.M
	var g, h, d, r, s, i, t, j, k, e, u, l, v, w, n, x int32
	var f, o int32
	var y, p, q, b, z, c int64
	_, _ = r, t
	g = *(*int32)(unsafe.Add(a, _consts[209]))
	if g < 1 {
	} else {
		h = g
		d = 0
		for {
			r = 0
			s = *(*int32)(unsafe.Add(a, _consts[210]))
			i = *(*int32)(unsafe.Add(a, uint32(s+d<<2)))
			y = int64(*(*int32)(unsafe.Add(a, _consts[2])))
			p = base.I64_extend_i32_s(i) - y
			q = 2048
			b = base.I64_div_s(p, q)
			z = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
			c = base.I64_div_s(p+z, q)
			t = base.B2i32(c < b)
			if c < b {
				f = h
			} else {
				j = base.I32_wrap_i64(b)
				if c < b {
					k = j
				} else {
					k = base.I32_wrap_i64(c)
				}
				e = j
				for {
					u = *(*int32)(unsafe.Add(a, _consts[1]))
					l = u + e
					v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					w = v | 4
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(w)
					n = e + 1
					if k+1 != n {
						e = n
						continue
					}
					break
					break
				}
				x = *(*int32)(unsafe.Add(a, _consts[209]))
				f = x
			}
			o = d + 1
			if o < f {
				h = f
				d = o
				continue
			}
			break
			break
		}
	}
	return
}
func Fn23276(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144684563300352
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = (c + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[214]))
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn23290(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144602958921728
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = (c + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[215]))
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn23310(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144663088463872
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = (c + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[214]))
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn23335(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144658793496576
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = (c + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[216]))
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn23346(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144633023692800
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = (c + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[216]))
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn23355(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 155671089643520
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = (c + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[217]))
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn23402(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144598663954432
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = (c + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[214]))
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn23412(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 155585190297600
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = (c + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[218]))
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn23450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, c, d, e, j, k, l, f, n, g, o int32
	_, _ = h, k
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 < d {
		g = c
		goto b
	}
	e = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42726
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42727
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	k = Fn1723(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = n
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
d:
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
func Fn23526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_, _ = d, k
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 157758443749376
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[219]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[219])) = c | 1
	Fn23481(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36732
	h = *(*int32)(unsafe.Add(a, _consts[220]))
	i = *(*int32)(unsafe.Add(a, _consts[221]))
	Fn23498(m, l1, l2, h, i)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		n = *(*int32)(unsafe.Add(a, _consts[222]))
		m.G0 = b + 16
		return n
	}
b:
	return 0
}
func Fn23694(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28689
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn23901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k int32
	_ = h
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 19544
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19546
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto a
	}
	h = Fn3462(m, c, e, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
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
func Fn24192(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 31477
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 31478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 31479
	Fn24193(m, l0, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 31480
	j = Fn1573(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return j
	}
a:
	return 0
}
func Fn24362(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34457
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82673568)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34458
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn24385(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, b, d, j, k, l, e, f int32
	var h, g, n, o, p int64
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if n < 1 {
		goto c
	}
	if g < h {
		goto a
	}
	e = c
	f = d
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 16
	return e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38251
	j = Fn2054(m, base.I32_wrap_i64(g))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o + p
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	e = j
	f = l
	goto b
c:
	if g <= h {
		e = c
		f = d
		goto b
	}
	goto a
d:
	return 0
}
func Fn24414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28270
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82645600)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn24453(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150435524509697
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35028
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	Fn4080(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return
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
	return
}
func Fn24471(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, f, g, d, h, i, j, k, e, q, r, s int32
	var l, t, n, u, c int64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d < f {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h <= i {
		goto b
	}
	l = base.I64_extend_i32_u(d)
	t = base.I64_div_s(base.I64_extend_i32_s(i)^-1+(l+base.I64_extend_i32_s(h)), l)
	c = t
c:
	if c < 2147483648 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38227
	e = Fn24364(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38229
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto f
	}
	Fn22925(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return base.I32_wrap_i64(c)
b:
	c = 0
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j <= k {
		goto b
	}
	n = base.I64_extend_i32_s(d)
	u = base.I64_div_s(base.I64_extend_i32_s(k)+n^-1+base.I64_extend_i32_s(j), 0-n)
	c = u
	goto c
a:
	return 0
}
func Fn24491(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, d, i, e, f, j, c, k, l, n int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = i + d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if e < 201 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22741
	j = *(*int32)(unsafe.Add(a, _consts[223]))
	c = Fn24492(m, l0, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22743
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	Fn22925(m, c)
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
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return
a:
	return
}
func Fn24640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = h + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if d < 1001 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26866
	i = *(*int32)(unsafe.Add(a, _consts[223]))
	c = Fn24637(m, i, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26868
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	Fn22925(m, c)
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
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return
a:
	return
}
func Fn24646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o int32
	_ = l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 122969208651778
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn24652(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn2054(m, h|l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28633
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	return
b:
	l = Fn4068(m, c, l1, d)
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
func Fn24719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	var o int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120479
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn22911(m, 83712392)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h + l1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn24731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120450
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 83712912)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return c
}
func Fn24752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, i, e, c, j, k, f, l, n int32
	_ = j
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109214
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	Fn24748(m, l0, d, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l1 < 1 {
		goto b
	}
	e = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109216
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	j = Fn1586(m, c, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		goto c
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
a:
	return
d:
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
func Fn24980(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 482350597144576
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[224]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[224])) = c | 1
	Fn24793(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112307
	k = Fn24981(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112308
	l = Fn24979(m, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return base.F64_lt(k, l)
	}
a:
	return 0
}
func Fn24982(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k, l float64
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 482363482046464
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[224]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[224])) = c | 1
	Fn24793(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112310
	k = Fn24979(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112311
	l = Fn24979(m, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return base.F64_add(k, l)
	}
a:
	return float64(0)
}
func Fn25123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, b, g, h, i, e, o, j, p, k, f, q, l, r, s int32
	var t, u, c int32
	d = l1
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		k = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h + -1 | h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&8 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i | 32
	j = -1
e:
	if j == 0 {
		goto f
	}
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == k {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = d & 255
	if q == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	c = l
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = p
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + o
	j = 0
	goto e
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+15, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	if s != 1 {
		c = -1
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	c = u
	goto a
g:
	return 0
}
func Fn25125(m *base.Module, l0 int32) {
	a := m.M
	var j, d, e, f, g, h, k, l, i, n, o, p, q, b, r, s int32
	var t, u, v, w, x, c, y, z, A, B, C, D int32
	_, _, _, _, _, _, _ = j, s, u, w, z, B, D
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[225]))
	e = *(*int32)(unsafe.Add(a, _consts[226]))
	if e != 0 {
		g = e
		goto c
	}
	f = 89449904
	*(*int32)(unsafe.Add(a, _consts[226])) = f
	g = f
c:
	if 76 < uint32(d) {
		goto d
	}
	h = d
e:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[227]))))
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	i = Fn25110(m, k+68806348, l)
	a = m.M
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[228]))
	p = *(*int32)(unsafe.Add(a, _consts[229]))
	if l0 == n {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 0 {
		goto b
	}
	b = 0
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if r != 0 {
		b = b + 1
		goto f
	}
	s = Fn25122(m, l0, b+0, 1, 83717976)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn25124(m, 58, 83717976)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn25124(m, 32, 83717976)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	c = 0
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
	if y != 0 {
		c = c + 1
		goto g
	}
	z = Fn25122(m, i, c+0, 1, 83717976)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn25124(m, 10, 83717976)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[229])) = p
	*(*int32)(unsafe.Add(a, _consts[228])) = o
	return
d:
	h = 0
	goto e
a:
	return
}
func Fn25168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, j, f, d, k, l, a, g, n, h, i, e int32
	if l0|l1 != 0 {
		goto b
	}
	c = Fn84(m, 756, 4)
	b = m.M
	if c == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_extend_i32_u(int32(740))<<5 | 4
	f = c + 16
d:
	a = f
e:
	if a != 0 {
		goto f
	}
	return 0
a:
	return e
b:
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	if l1 == 0 {
		e = d
		goto a
	}
	k = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l2, 740)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	a = k
	goto e
c:
	j = 0
	*(*int32)(unsafe.Add(b, _consts[225])) = 48
	f = j
	goto d
g:
	return 0
f:
	g = 0
	base.MemoryFill(m, a, g, int32(740))
	*(*uint8)(unsafe.Add(b, uint32(a)+716)) = uint8(g)
	n = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+192)) = uint8(n)
	*(*int32)(unsafe.Add(b, uint32(a)+196)) = 68814160
	*(*int32)(unsafe.Add(b, uint32(a)+736)) = l2
	if l1 != 0 {
		goto h
	}
	h = 10564
i:
	*(*int32)(unsafe.Add(b, uint32(a)+732)) = h
	if l0 != 0 {
		goto j
	}
	i = 10565
k:
	*(*int32)(unsafe.Add(b, uint32(a)+728)) = i
	*(*int32)(unsafe.Add(b, uint32(a)+452)) = 68937820
	e = a
	goto a
h:
	h = l1
	goto i
j:
	i = l0
	goto k
}
func Fn25239(m *base.Module, l0 int32) {
	a := m.M
	var f, d, l, n, e, o, p, q, r, s, t, c, g, b, h, u int32
	var i, j int32
	var k int64
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + -1
	if f != 1 {
		goto a
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	Fn25240(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	goto f
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	Fn25240(m, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
c:
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn25313(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	Fn88(m, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Fn88(m, t)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g + -1
	if g != 1 {
		goto d
	}
	Fn88(m, c)
	a = m.M
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h + -1
	if h != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn88(m, u)
	a = m.M
	Fn88(m, b)
	a = m.M
e:
	if l0 == 0 {
		goto h
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	i = base.I32_wrap_i64(k)
	j = int32(1) << (uint(i) % 32)
	Fn86(m, l0-j, int32(int64(j)+int64(base.I32_wrap_i64(int64(uint64(k)>>5)))), i)
	a = m.M
h:
	goto a
	goto a
}
func Fn25273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float32, l5 float32) float32 {
	a := m.M
	var I, b, e, J, f, K, L, N, s, k, t, O, P, u, Q, c int32
	var R, S, T, v, U, V, l, d, w, x, W, X, y, n, g, z int32
	var o, p, Y, A, B, h, q, Z, C, D, aa, ab, E, ac, ad, F int32
	var i, ae, af, ag, ah, ai int32
	var G, aj, r, ak, al, H, j float32
	I = m.G0
	b = I - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J != 0 {
		goto e
	}
	j = float32(0)
b:
	m.G0 = b + 16
	return j
e:
	G = float32(0)
	aj = *(*float32)(unsafe.Add(a, uint32(e)+116))
	if base.F32_le(aj, G) != 0 {
		j = G
		goto b
	}
	if l2 != -1 {
		c = l2
		goto a
	}
	f = 0
	switch l3 {
	case 0, 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		c = f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(R < S) == 0 {
		j = float32(0)
		goto b
	}
	r = float32(0)
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch T {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
		F = 0
	}
n:
	i = F
c:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*float32)(unsafe.Add(a, uint32(e)+116))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = Fn25309(m, ae, ak, base.F32_add(l4, r), l5, i, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto o
	}
	H = base.F32_add(r, al)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah < ai {
		r = H
		goto i
	}
	j = H
	goto b
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P == 0 {
		c = f
		goto a
	}
	u = 1
	Q = Fn25635(m, l1+u)
	a = m.M
	c = Q + u
	goto a
g:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if N == 0 {
		c = f
		goto a
	}
	s = 0
	k = l1 + 2
p:
	t = s + 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if O != 0 {
		s = t
		k = k + 2
		goto p
	}
	c = t
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		c = f
		goto a
	}
	L = Fn44(m, l1+4)
	a = m.M
	c = L + 1
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+E<<2)))
	F = ad
	goto n
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + D
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa+C<<(uint(D)%32)))))
	i = ab
	goto c
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[230]))))
	W = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[231])))
	if 192 <= uint32(w) {
		goto q
	}
	h = d
	q = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l+h))))
	i = q - W + Z
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v+U))))
	i = V
	goto c
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = X + -1
	if y < d {
		goto r
	}
	n = y
s:
	g = d
	z = x
	o = 0
t:
	if n != g {
		goto u
	}
	h = n
	q = o
	goto d
r:
	n = d
	goto s
v:
	h = p
	q = A
	goto d
u:
	p = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+g))))
	A = (o + Y) << 6
	B = z + -1
	if B&255 != 0 {
		g = p
		z = B
		o = A
		goto t
	}
	goto v
o:
	return float32(0)
}
func Fn25294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, q, r, i, s, e, j, t, f, b, u, v, d, w, x int32
	var g, y, c, z, A, k, B, C, D, E, F, G, l, n, H, I int32
	var o int64
	_, _, _, _, _, _ = t, u, w, z, B, F
	h = 68805794
	p = int32(*(*int8)(unsafe.Add(a, _consts[232])))
	q = Fn61(m, 68805797, p, 4)
	a = m.M
	if q != 0 {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[225])) = 28
	b = r
e:
	if b == 0 {
		goto b
	}
	u = Fn25284(m, b, 0, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = Fn25285(m, b)
	a = m.M
	if d != -1 {
		goto f
	}
	w = Fn25288(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
b:
	return 0
d:
	i = 0
	s = Fn25275(m, h)
	a = m.M
	e = Fn25101(m, l0, s)
	a = m.M
	if e < i {
		f = i
		goto c
	}
	j = Fn25282(m, e, h)
	a = m.M
	if j != 0 {
		f = j
		goto c
	}
	t = Fn92(m, e)
	a = m.M
	f = 0
c:
	b = f
	goto e
a:
	return 0
f:
	g = Fn84(m, d+16, 4)
	a = m.M
	if g == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(d)<<5 | 4
	c = g + 16
h:
	if c != 0 {
		goto i
	}
	z = Fn25288(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	k = 0
	B = Fn25284(m, b, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn25290(m, c, 1, d, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn25288(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if D == d {
		goto j
	}
	if c == 0 {
		goto k
	}
	o = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	l = base.I32_wrap_i64(o)
	n = int32(1) << (uint(l) % 32)
	Fn86(m, c-n, int32(int64(n)+int64(base.I32_wrap_i64(int64(uint64(o)>>5)))), l)
	a = m.M
k:
	return 0
g:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[225])) = 48
	c = y
	goto h
j:
	H = Fn25295(m, c, b, l1, 10591, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return H
}
func Fn25296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, j, d, b, k, l, n, o, p, q, r, g, h, i int32
	c = l0 + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if e<<8|f == 0 {
		goto b
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	d = 0
c:
	b = c + d
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if k != j {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	n = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	if l != n {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	p = int32(*(*int8)(unsafe.Add(a, uint32(l2)+2)))
	if o != p {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l2)+3)))
	if q != r {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = 16711935
	return base.I32_rotr(g&h, int32(8)) | base.I32_rotr(g, int32(24))&h
b:
	return 0
a:
	i = d + 16
	if e<<12|f<<4 != i {
		d = i
		goto c
	}
	goto b
	goto b
}
func Fn25308(m *base.Module, l0 int32, l1 float32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, d, e, b, i, j, k, l, n, o, p, q int32
	var c, f float32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+18)))
	e = 8
	c = base.F32_div(l1, base.F32_convert_i32_u((d<<(uint(e)%32)|int32(uint32(d)>>(uint(e)%32)))&65535))
	b = Fn25304(m, l0, l2)
	a = m.M
	if l3 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*float32)(unsafe.Add(a, uint32(l3))) = base.F32_mul(c, base.F32_convert_i32_s(i))
	}
	if l4 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*float32)(unsafe.Add(a, uint32(l4))) = base.F32_mul(c, base.F32_convert_i32_s(j))
	}
	if l5 == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*float32)(unsafe.Add(a, uint32(l5))) = base.F32_mul(c, base.F32_convert_i32_s(k))
		f = base.F32_neg(c)
		l = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*float32)(unsafe.Add(a, uint32(l5)+4)) = base.F32_mul(f, base.F32_convert_i32_s(l))
		n = *(*int32)(unsafe.Add(a, uint32(b)+32))
		o = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*float32)(unsafe.Add(a, uint32(l5)+8)) = base.F32_mul(c, base.F32_convert_i32_s(n-o))
		p = *(*int32)(unsafe.Add(a, uint32(b)+28))
		q = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*float32)(unsafe.Add(a, uint32(l5)+12)) = base.F32_mul(f, base.F32_convert_i32_s(p-q))
	}
	return
}
func Fn25329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var N, c, s, t, u, v, w, x, y, z, A, f, B, g, h, a int32
	var C, i, j, k, D, p, l, n, o, d, q, E, F, G, e, r int32
	var H, I, J, K, O, L int32
	N = m.G0
	c = N - 16
	m.G0 = c
	if l1|l0 != 0 {
		s = 31
		t = l1 >> (uint(s) % 32)
		u = l0 >> (uint(s) % 32)
		v = l1 ^ t - t | (l0 ^ u - u)
		w = base.I32_clz(v)
		if 1073741823 < uint32(v) {
			y = 2 - w
			z = l0 >> (uint(y) % 32)
			A = l1 >> (uint(y) % 32)
		} else {
			x = w + -2
			z = l0 << (uint(x) % 32)
			A = l1 << (uint(x) % 32)
		}
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = A
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = z
		f = c + 8
		B = 0
		g = *(*int32)(unsafe.Add(b, uint32(f)))
		h = B - g
		a = *(*int32)(unsafe.Add(b, uint32(f)+4))
		if a <= g {
			if a < h {
				i = -5898240
				j = 0 - a
				k = g
			} else {
				i = B
				j = g
				k = a
			}
		} else {
			if a <= h {
				if 0 < a {
					C = 11796480
				} else {
					C = -11796480
				}
				i = C
				j = h
				k = 0 - a
			} else {
				i = 5898240
				j = a
				k = h
			}
		}
		D = 1
		p = i
		l = D
		n = j
		o = D
		d = k
		q = 68944352
		for {
			E = (l + n) >> (uint(o) % 32)
			F = (l + d) >> (uint(o) % 32)
			G = *(*int32)(unsafe.Add(b, uint32(q)))
			if d < 1 {
				e = p - G
				r = n - F
				H = E + d
			} else {
				e = G + p
				r = F + n
				H = d - E
			}
			I = 1
			J = o + I
			if J != 23 {
				p = e
				l = l << (uint(I) % 32)
				n = r
				o = J
				d = H
				q = q + 4
				continue
			}
			break
			break
		}
		if e < 0 {
			K = 0 - (16-e)&-32
		} else {
			K = (e + 16) & -32
		}
		*(*int32)(unsafe.Add(b, uint32(f)+4)) = K
		*(*int32)(unsafe.Add(b, uint32(f))) = r
		O = *(*int32)(unsafe.Add(b, uint32(c)+12))
		L = O
	} else {
		L = 0
	}
	m.G0 = c + 16
	return L
}
func Fn25352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, e, k, l, n, o, p, c, q, f, r, g, s, t, u int32
	var v, d, w, h, x, y, z, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	e = b + 8
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	Fn25332(m, e, l1+5898240)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = l + n
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + p
	c = l0 + 64
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q < 0 {
	} else {
		Fn25365(m, c, 0)
		a = m.M
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	g = Fn25354(m, c, b, f)
	a = m.M
	if g != 0 {
		i = g
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b))) = s - t
		u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - v
		d = l0 + 92
		w = *(*int32)(unsafe.Add(a, uint32(d)+20))
		if w < 0 {
		} else {
			Fn25365(m, d, 0)
			a = m.M
		}
		h = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
		x = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
		y = Fn25354(m, d, b, h)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
		z = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(z)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
		i = y
	}
	m.G0 = b + 16
	return i
}
func Fn25404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, G, H, I, J, K, L, N, O float32
	var n, e, o, f, P, p, c, Q, q, R, r, s, g, S, T, t int32
	var U, V, u, W, X, v, w, Y, x, Z, aa, b, ab, ac, y, h int32
	var z, i, ad, A, d, ae, B, af, C, D, j, ag, ah int32
	var E, F, ai int64
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
a:
	return
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = 2
	z = y + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i < z {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = y
	D = ad
g:
	j = D + C<<3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j))) = 3
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ag + h
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah + 1
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = ai
	goto a
d:
	I = *(*float32)(unsafe.Add(a, uint32(l2)))
	J = *(*float32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*float32)(unsafe.Add(a, uint32(l2)+8))
	L = *(*float32)(unsafe.Add(a, uint32(l2)+12))
	N = *(*float32)(unsafe.Add(a, uint32(l2)+16))
	O = *(*float32)(unsafe.Add(a, uint32(l2)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != 0 {
		goto h
	}
	x = 1
	Z = Fn25391(m, l0, 0, x)
	a = m.M
	F = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa + x
h:
	b = Fn25391(m, l0, 2, 3)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = N
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*float32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*float32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*float32)(unsafe.Add(a, uint32(b))) = I
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab + 1
	return
c:
	G = *(*float32)(unsafe.Add(a, uint32(l2)))
	H = *(*float32)(unsafe.Add(a, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 0 {
		goto i
	}
	u = 1
	W = Fn25391(m, l0, 0, u)
	a = m.M
	E = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X + u
i:
	v = 1
	w = Fn25391(m, l0, v, v)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(w)+4)) = H
	*(*float32)(unsafe.Add(a, uint32(w))) = G
	return
b:
	k = *(*float32)(unsafe.Add(a, uint32(l2)))
	l = *(*float32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = 2
	o = n + e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f < o {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = n
	s = P
k:
	g = s + r<<3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S + e
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T + 1
	t = g + 8
	*(*float32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*float32)(unsafe.Add(a, uint32(t))) = k
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = k
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U + 1
	return
j:
	if f != 0 {
		goto l
	}
	p = 8
m:
	c = p
n:
	if c < o {
		c = c << 1
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = Fn89(m, Q, c<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = R
	s = q
	goto k
l:
	p = f
	goto m
f:
	if i != 0 {
		goto o
	}
	A = 8
p:
	d = A
q:
	if d < z {
		d = d << 1
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = Fn89(m, ae, d<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = af
	D = B
	goto g
o:
	A = i
	goto p
}
func Fn25481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, l, n, o, e, f, p, c, q, d int32
	b = 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l == 0 {
		d = b
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if uint32(o) <= uint32(n) {
		d = b
		goto a
	}
e:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((e+-58)&255) < 246 {
		d = b
		goto a
	}
	f = Fn25430(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
	c = b*10 + e + -48
	if 214748364 < c {
		goto f
	}
	if c != 214748364 {
		b = c
		goto b
	}
	if base.I32_extend8_s(f) < 56 {
		b = c
		goto b
	}
f:
	q = 0
	*(*int32)(unsafe.Add(a, _consts[233])) = 68767006
	d = q
a:
	return d
c:
	return 0
}
func Fn25629(m *base.Module) {
	a := m.M
	var o, b, c, d, p, q, r, s, t, u, h, i, v, j, w, k int32
	var e, l, f, n, x, g, y, z, A int32
	_, _, _ = p, s, z
	o = 0
	b = *(*int32)(unsafe.Add(a, _consts[234]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, _consts[235]))
	if d == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
a:
	u = 0
	h = *(*int32)(unsafe.Add(a, _consts[234]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == u {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[235])) = h
	g = i
b:
	*(*int32)(unsafe.Add(a, _consts[234])) = g
	y = *(*int32)(unsafe.Add(a, _consts[235]))
	if y != b {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[235])) = d
e:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[236])) = b
	return
c:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[237]))
	r = *(*int32)(unsafe.Add(a, _consts[238]))
	*(*int32)(unsafe.Add(a, uint32(q+r<<2))) = c
	if c != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[239]))
	*(*int32)(unsafe.Add(a, _consts[239])) = t + -1
	goto a
d:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[235])) = v
	j = *(*int32)(unsafe.Add(a, _consts[238]))
	w = *(*int32)(unsafe.Add(a, _consts[237]))
	k = *(*int32)(unsafe.Add(a, _consts[240]))
	e = j<<2 + w + 4
	l = j
f:
	f = l + 1
	if k <= f {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		e = e + 4
		l = f
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[238])) = f
	g = n
	goto b
g:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[238])) = k
	g = x
	goto b
}
