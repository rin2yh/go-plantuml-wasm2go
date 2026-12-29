package p158

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p157"
	"math"
	"unsafe"
)

func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 383617888944129
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 383656543649792
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	c = Fn22911(m, 82508280)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 89320
	j = Fn397(m, c, l1, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 48
		return j
	}
a:
	return 0
}
func Fn398(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l int32
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 89325
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn248(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 89326
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 383656543649792
	d = Fn22911(m, 82508280)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 48
		return d
	}
a:
	return 0
}
func Fn465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, j, k, l, n, o, d, e, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l1 == f {
		d = l0
		e = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h == 0 {
		d = l0
		e = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115032
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+104))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = l
	e = o
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return d
c:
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
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, h, d, i, j, k, c, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110816
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if i&d != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110817
	Fn553(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110818
	c = Fn538(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110819
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn628(m, l0, c, l2)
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
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120962
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g <= 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120964
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn821(m, l1, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return i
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
	return 0
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121030
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121031
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g <= 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn833(m, l1, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return i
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
	return 0
}
func Fn943(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, i, c, j, k, d, l, e, n, o, p int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146625
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if j&c != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146626
	d = Fn536(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn24915(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146628
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn24972(m, l0, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 608120124473344
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = c | 1
	Fn994(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141592
	d = Fn24811(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l1 < d {
		goto c
	}
	e = l1
d:
	Fn24954(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141594
	l = Fn24968(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn24969(m, l0, l+l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 16
		return
	}
a:
	return
c:
	e = d
	goto d
}
func Fn1185(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 152037
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152038
	c = Fn22911(m, 82542712)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152039
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1189(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn1186(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 152479
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if g&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152480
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
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152481
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1187(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
}
func Fn1216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, i, j, c, k, l, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115315
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if i&d != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115316
	c = Fn1217(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115318
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto c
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
c:
	n = Fn1218(m, c)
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
func Fn1219(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 147168
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147169
	c = Fn22911(m, 82545344)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147170
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
}
func Fn1223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, h, c, e, i, j, k int32
	var l float64
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 632111811788802
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == d {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	l = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147177
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto a
	}
	Fn1220(m, c, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn1242(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 152568
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82559160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152569
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	m.G0 = b + 32
	return c
}
func Fn1326(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 475293965877249
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l1 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
		i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
		j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
		k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
		l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		o = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
		m.G0 = b + 32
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
func Fn1335(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110918
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110919
	c = Fn22911(m, 82555624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
}
func Fn1344(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114862
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114863
	c = Fn22911(m, 82545344)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
}
func Fn1368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, e, h, i, j, c, d, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == f {
		c = l0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h == 0 {
		c = l0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 != i {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = j
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return c
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110915
	d = Fn22911(m, 82591976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110916
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110917
	Fn22925(m, d)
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
func Fn1458(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 144923
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 144924
	c = Fn22911(m, 82560744)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 144925
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1451(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn1485(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114860
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82555056)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114861
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return c
}
func Fn1506(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 143424
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143425
	c = Fn22911(m, 82560744)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143426
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1451(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn1544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, e, h, i, j, c, d, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == f {
		c = l0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h == 0 {
		c = l0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	if l1 != i {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = j
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return c
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120800
	d = Fn22911(m, 82591976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120802
	Fn22925(m, d)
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
func Fn1674(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 34385
	i = Fn22907(m, 82491528, 8)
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
func Fn1696(m *base.Module) int32 {
	a := m.M
	var i, j, b, d, e, c, k, l, f, n, o, g, h int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if e != 0 {
		g = d
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 713
	c = Fn22911(m, 82578416)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 714
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1790(m, c, f, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = c
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = o
	h = c
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return h
a:
	return 0
}
func Fn1744(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, c, i, d, j, k, l int32
	e = l0
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 280
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82575928)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 281
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22907(m, 82491784, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32((d+13)&-2))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 282
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1720(m, c, d)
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
func Fn1904(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, c, i, d, j, k, l int32
	e = l0
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13200
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82575928)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13201
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22907(m, 82491784, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32((d+13)&-2))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13202
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1720(m, c, d)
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
func Fn2271(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p, q, d, r int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 632
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+72))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 633
	n = Fn25510(m, 82589944)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn22907(m, n, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = p
		goto c
	}
a:
	return 0
}
func Fn2365(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, c, k, l, d, n, o int32
	var e, f int64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j < 64 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21741
	c = Fn2336(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21742
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = l
d:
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21743
	e = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	f = 63
	d = base.I32_wrap_i64(e>>(uint(f)%64) | int64(uint64(0-e)>>(uint(f)%64)))
	goto d
a:
	return 0
}
func Fn2479(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, e, h, c, i, j, k int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17025250361345
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 == f {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		m.G0 = b + 32
		return e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3965
	c = Fn22911(m, 82591976)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3967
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
}
func Fn2495(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, e, h, c, i, j, k int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17317308137473
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 == f {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		m.G0 = b + 32
		return e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4033
	c = Fn22911(m, 82591976)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4034
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4035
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
}
func Fn2544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, g, c, h, i, j, k, l int32
	_, _ = e, k
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	switch g + -2 {
	case 0, 2:
		goto b
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16350
	c = Fn22911(m, 82587408)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16351
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16352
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
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 3
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	m.G0 = b + 32
	return l
a:
	return 0
}
func Fn2773(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = h
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59425
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59426
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59427
	if l2 == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59428
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = Fn1586(m, l2, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn2778(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = h
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99843
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99844
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99845
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99846
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = Fn1586(m, l2, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn2783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = h
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99871
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99872
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99873
	if l2 == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = Fn1586(m, l2, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn2861(m *base.Module, l0 int64) int32 {
	a := m.M
	var j, k, b, l, e, n, o, p, q int32
	var c, f, g, d, h, i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 215431264600064
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	if e&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = e | 1
	Fn2858(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50161
	c = base.I64_extend_i32_s(int32(1000))
	f = base.I64_div_s(l0, c)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50162
	g = 0
	d = base.I64_extend_i32_s(int32(1000))
	h = base.I64_rem_s(l0, d)
	if h != g {
		goto c
	}
	i = g
d:
	o = Fn2859(m, f-base.I64_extend_i32_u(base.B2i32(l0^c < 0)&base.B2i32(f*c != l0)), base.I32_wrap_i64((l0^d)>>63&i+h)*1000000)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 16
		return o
	}
b:
	return 0
c:
	i = d
	goto d
}
func Fn2917(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, e, b, c, f int32
	var g, h, i, j, k, l, n int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54897
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l1 != 0 {
		g = int64(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
		h = int64(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
		i = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		j = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
		k = int64(*(*int16)(unsafe.Add(a, uint32(l1)+12)))
		l = int64(*(*int16)(unsafe.Add(a, uint32(l1)+14)))
		m.G0 = b + 32
		n = base.I64_div_s(l-g+(k+(i*576460752303423476-h)+j*12)<<5, int64(32))
		return n
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2947(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, e, j, c, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52398
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = e | 1
	Fn2850(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52399
	c = *(*int32)(unsafe.Add(a, _consts[13]))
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = b + 32
	return base.B2i32(i < n)
}
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 215852171395072
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[14]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = c | 1
	Fn3022(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50258
	Fn3036(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50259
	i = Fn3037(m, l1*60+l0*3600+l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 16
		return i
	}
a:
	return 0
}
func Fn3206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l, n, o, p int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55786
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82635688)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55787
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn3202(m, c, e, j, k, l, d, n+l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn3477(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3353
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82649104)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3354
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+116))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn3815(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, f, c, i, d, e, j, k int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521585123393537
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121442
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121443
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = f
		j = *(*int32)(unsafe.Add(a, uint32(e)+8))
		m.G0 = b + 32
		return base.B2i32(i < j)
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
	return 0
}
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49819
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if uint32(i+-317) < 418 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49820
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn3827(m, l0, c, l2)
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
func Fn3919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, c, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == l1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2775
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+80))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = g
		goto d
	}
b:
	c = 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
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
func Fn3972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53721
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 82667960)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53722
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(c-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53724
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 != 0 {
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
	n = Fn1741(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return c
}
func Fn4001(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 55658481188864
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 82668728)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, 16)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1061158912
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12960
	Fn4002(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn4160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, n, o, p, q, d, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12348030976000
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+128))
	c = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2876
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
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
a:
	return 0
}
func Fn4343(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 213339615526913
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto b
	}
	c = Fn3542(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49674
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn4373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == l0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38513
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+80))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = h
		goto d
	}
b:
	d = 1
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
}
func Fn4469(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4296
	if c == 0 {
		goto a
	}
	i = Fn3670(m, c, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = base.B2i32(uint32(i) < 2048)
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return d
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4298
	if c == 0 {
		goto a
	}
	k = Fn3671(m, c, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = base.B2i32(k < 2048)
		goto d
	}
b:
	return 0
}
func Fn4486(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4465
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn4466(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4466
	c = Fn22911(m, 82654536)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4467
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3661(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn4671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, d, c, l, n, o, p, q, e, f, g, r, h, i int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l2 < l1 {
		h = d
		i = -1
		goto a
	}
	c = l2
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4053
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+116))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p <= -1 {
		goto d
	}
	g = c
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	h = r
	i = g
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return i
f:
	g = e
	goto e
d:
	e = -1
	f = c + e
	if l1 <= f {
		c = f
		goto b
	}
	goto f
c:
	return 0
}
func Fn4696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156865090551809
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 36524
	if l3 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36526
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	g = Fn4900(m, l3, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn4898(m, l3, c, l1-g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return l1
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
func Fn4914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, d, c, e, f, i, j, k, l int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16694537879553
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3888
	e = l1 << 1
	if e < 0 {
		goto c
	}
	f = e | 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(i <= f) {
		j = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+f<<2)))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		m.G0 = b + 32
		return j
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
	return 0
}
func Fn4915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, d, e, i, j, k, l int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16677358010369
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3884
	d = l1 << 1
	if d < 0 {
		goto c
	}
	e = d | 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(i <= e) {
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4+e<<2))) = l2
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
func Fn4925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, j, k, l, d, e, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4037
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l3 == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if h == 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if l1 != i {
		d = c
		e = -1
		goto d
	}
c:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+28)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4038
	Fn4915(m, l3, 0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = l
	e = l1
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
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
func Fn5116(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3807
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82725128)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3808
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82590736)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1721(m, d, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3810
	Fn5089(m, c, d)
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
func Fn5119(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3817
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82708432)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3818
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82590736)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3819
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1721(m, d, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3820
	Fn4741(m, c, d)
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
func Fn5124(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_, _ = d, h
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3829
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82718072)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3830
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 39393440038912
	Fn4668(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn5125(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h, i, j, k, l int32
	_, _ = e, i
	d = l0
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3831
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82729992)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3832
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 64110976827392
	Fn4668(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(d)
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn5130(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3841
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82716256)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3842
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3843
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3844
	Fn4955(m, c, d, l0)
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
func Fn5131(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3845
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82723848)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3846
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3848
	Fn4955(m, c, d, l0)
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
func Fn5132(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3849
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82724360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3850
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3851
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3852
	Fn4955(m, c, d, l0)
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
func Fn5281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 165979011153921
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn1920(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn1738(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38647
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
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+104))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, i)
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
func Fn5417(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 411329017937921
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95772
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+116))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn5493(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, j, f, g, c, k, l, n int32
	var o, p int64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if j != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == 0 {
		g = d
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(f)+32))
	p = int64(*(*int32)(unsafe.Add(a, uint32(l0)+36)))
	g = base.B2i32(p < o)
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return g
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134263
	c = Fn22911(m, 82571424)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134264
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134265
	Fn22925(m, c)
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
func Fn5564(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, d, k, l, n, o, e, p int32
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	if l0 != i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101860
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = Fn3854(m, d, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101861
	n = Fn3852(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = n
		goto c
	}
b:
	return 0
}
func Fn5634(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81486
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82751944)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81487
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn5633(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81489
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
	Fn3923(m, d, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return c
}
func Fn5728(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.M
	var e, f, b, g, h, i, j, k, l int32
	var c, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 428998513393664
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+100))
	c = m.T0[j].(func(*base.Module, int32, float64, float64) float64)(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return float64(0)
	}
	if base.F64_le(c, float64(0)) != 0 {
		d = float64(1)
	} else {
		if base.F64_gt(c, float64(4)) == 0 {
			d = c
		} else {
			d = float64(4)
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return d
}
func Fn5752(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12376
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = d | 1
	Fn5513(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12377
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12378
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = Fn12493(m, l0)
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
func Fn5773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d, p int64
	_ = e
	e = 0
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 178065049124868
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn22911(m, 82759688)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return c
}
func Fn5774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d, p int64
	_ = e
	e = 0
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 178073639059460
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn22911(m, 82759688)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return c
}
func Fn5775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d, p int64
	_ = e
	e = 0
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 178082228994052
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn22911(m, 82759688)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return c
}
func Fn5790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 133019
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 82760424)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn5819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, d, c, h, i, j, k, l, n, o, e, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l2 == f {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104928
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	h = Fn12312(m, c, l1, l2)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = h
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = o
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return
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
	return
}
func Fn5898(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105034
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = e | 1
	Fn5894(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105036
	c = *(*int32)(unsafe.Add(a, _consts[21]))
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
	k = Fn3590(m, c, l0)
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
func Fn5922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, d, e, f, c, j, k, l, g int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != l1 {
		goto b
	}
	g = e
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return g
b:
	if e == l1 {
		g = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105366
	c = Fn22911(m, 82573472)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105367
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105368
	Fn22925(m, c)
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
func Fn5923(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, e, c, k, l, f, g, n, h, d, o int32
	_ = l
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if k == i {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[22]))
	g = *(*int32)(unsafe.Add(a, _consts[23]))
	if c != g {
		goto c
	}
	d = f
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[24]))
	if c == f {
		goto e
	}
	h = n
f:
	d = h
	goto a
e:
	h = g
	goto f
d:
	return 0
}
func Fn5927(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, i, j, e, k, l, f, n, o, d, p, q int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if j != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105381
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	k = Fn5577(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105383
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	n = Fn5577(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		d = c
		goto a
	}
	d = 0
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return d
c:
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
	return 0
}
func Fn5993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 69324
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-1453) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 69325
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn5990(m, b, c, l2, l3, b)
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
func Fn6001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68436
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-1453) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68437
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn5998(m, l0, c, l2, b)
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
func Fn6002(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 68438
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82755664)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68439
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82770512)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68440
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = base.I32_div_s(c-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		o = 0
		*(*int32)(unsafe.Add(a, _consts[25])) = c
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68807
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-1453) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68808
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn6029(m, b, c, l2, l3, b)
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
func Fn6141(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72591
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
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[27]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72592
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[28])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6152(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 73208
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
	s = *(*int32)(unsafe.Add(a, _consts[29]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73209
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
func Fn6153(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 73298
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
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[32]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73299
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[33])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6159(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 73877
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
	s = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[35]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 73878
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[36])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6171(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74586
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
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[34]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74587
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
func Fn6181(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75072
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
	s = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[39]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75073
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[40])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72485
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1454 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72486
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn6357(m, b, c, b, l3, b)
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
func Fn6581(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 74089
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
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[41]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 74090
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[42])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6603(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, e, n, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126249
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn1568(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126251
	d = Fn1729(m, c, 46)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126252
	k = Fn1703(m, c, d+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return e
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
func Fn6611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, c, d, j, k, l, e, n, o, p, q, r, s, f int32
	var g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126278
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+252))
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	f = s
	g = e
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 16
	return g
b:
	return 0
}
func Fn6690(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193969
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82645600)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193970
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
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
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p, q int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190419
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190420
	c = Fn22911(m, 82646704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190421
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3617(m, c, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 805276303228929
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+144))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, l12, l13, l14, l15)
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
func Fn6855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, d, i, c, j, k, l, e, f, n int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 825050332659713
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 == g {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		goto c
	}
	e = d
	f = l0
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 192098
	c = Fn22911(m, 82801168)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192099
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn6854(m, c, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = l
		f = c
		goto d
	}
a:
	return 0
}
func Fn6857(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var g, h, b, d, c, i, j, k, e, f int32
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 192102
	c = Fn22911(m, 82799872)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192103
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn6811(m, c, l0, l1, l2)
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
func Fn7211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	d = 2048
	i = base.I32_div_s(l0-h, d)
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 205060
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(l0-k, d)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 16
	return
}
func Fn7478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, c, d, j, k, l, e, n, o, p, q, r, s, f int32
	var g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 205623
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	f = s
	g = e
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 16
	return g
b:
	return 0
}
func Fn7487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, o, p, d int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 897175718461441
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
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
b:
	c = Fn7481(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208892
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+116))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	if 1 < n {
		goto c
	}
	d = 10
d:
	return d
a:
	return 0
c:
	d = 20
	goto d
}
func Fn7509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	d = 2048
	i = base.I32_div_s(l0-h, d)
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210843
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(l0-k, d)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 16
	return
}
func Fn7572(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, e, d, c, i, j, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 906457142788098
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211052
	c = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211053
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = Fn3618(m, c, i+-1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return base.B2i32(e == j)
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
	return 0
}
func Fn7790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, i, b, j, c, k, d, l, n, o, e, p, q, r int32
	var s, t, u, v, w, x, y int32
	_ = h
	f = l1
	g = l2
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 130844
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn22911(m, 82682920)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	e = 2048
	p = base.I32_div_s(c-o, e)
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = base.I32_div_s(c-s, e)
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
}
func Fn7813(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, d, c, e, i, j, k, f, l, n, o int32
	_ = l
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 533310384111617
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if i&1 != 0 {
		f = d
		goto c
	}
	Fn5656(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = k
c:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	m.G0 = b + 32
	return base.B2i32(e == n)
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
func Fn8105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, c, h, i, e, j, k, l, n, o int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == d {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121506
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121507
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3617(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = c
b:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
a:
	return
}
func Fn8171(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, d, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90231
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	c = Fn15667(m, l0, h, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90233
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	k = Fn15667(m, l0, j, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
c:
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
a:
	return 0
}
func Fn8212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79363
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1468 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8210(m, b, c, b, l3, b)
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
func Fn8223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79612
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1468 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79613
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8221(m, b, c, b, l3, b)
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
func Fn8240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79554
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1468 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79555
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8238(m, b, c, b, l3, b)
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
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79179
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1468 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79180
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8249(m, b, c, b, l3, b)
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
func Fn8262(m *base.Module, l0 int32, l1 float64, l2 int32) float64 {
	a := m.M
	var q, r, d, f, s, g, t int32
	var h, c, b, i, j, k, e, l, n, o, u, p float64
	q = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 567987950059520
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if l0 == q {
		goto e
	}
	h = float64(0)
	c = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	b = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	i = base.F64_sub(c, b)
	if base.F64_le(i, h) != 0 {
		g = f
		p = h
		goto f
	}
	if base.F64_ne(c, c) != 0 {
		k = c
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(base.F64_div(float64(1), l1), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	e = l1
g:
	if base.F64_ne(b, b) != 0 {
		n = b
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), b), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto b
	}
	o = e
h:
	u = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	g = s
	p = base.F64_mul(base.F64_div(base.F64_sub(o, u), i), base.F64_convert_i32_s(l2))
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = d + 16
	return p
e:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = k
	goto g
a:
	if base.F64_le(c, l1) != 0 {
		goto j
	}
	j = l1
k:
	k = j
	goto c
j:
	j = c
	goto k
d:
	o = n
	goto h
b:
	if base.F64_ge(b, e) != 0 {
		goto l
	}
	l = e
m:
	n = l
	goto d
l:
	l = b
	goto m
i:
	return float64(0)
}
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80830
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1448 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80831
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8323(m, b, c, l2, l3, b)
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
func Fn8330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80698
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1448 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80699
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8329(m, b, c, l2, l3, b)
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
func Fn8376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64383
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-1443) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64384
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8372(m, b, c, l2, l3, b)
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
func Fn8384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 63477
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-1443) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8382(m, l0, c, l2, b)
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
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65432
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if 4294967293 < uint32(i+-1443) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65433
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8397(m, l0, c, l2, l3, b)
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
func Fn8459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	var j float64
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 284696202182657
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == c {
		goto b
	}
	Fn5580(m, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 66288
	j = Fn21108(m, l3, float64(0))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66287
	if l2 == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l2)+56)) = j
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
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
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 66512
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-4 == 1440 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66513
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8450(m, l0, c, l2, l3, b)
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
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	var j float64
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 287243117789185
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == c {
		goto b
	}
	Fn5580(m, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 66881
	j = Fn21108(m, l3, float64(0))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66880
	if l2 == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l2)+56)) = j
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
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
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 66892
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-4 == 1440 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8472(m, l0, c, l2, l3, b)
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
func Fn8497(m *base.Module) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 67495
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
	s = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	z = *(*int64)(unsafe.Add(a, _consts[49]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 67496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn3469(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, _consts[50])) = w
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8539(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 147164
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82871720)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147165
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return c
}
func Fn8655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, e, b, f, g, h, i, j, k, d, l int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	if l4 == c {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18102
	j = Fn8656(m, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn8819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64875
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if uint32(i+-1439) < 12 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64876
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8817(m, b, c, l2, l3, b)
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
func Fn8844(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62892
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62893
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
func Fn8909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 84518
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if uint32(i+-1429) < 50 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 84519
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8903(m, l0, c, l2, b)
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
func Fn8924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 85369
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if uint32(i+-1429) < 50 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8920(m, l0, c, b, l3, b)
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
func Fn8962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 85618
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if uint32(i+-1429) < 50 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn8958(m, b, c, l2, l3, b)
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
func Fn9411(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 69565585293313
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn9395(m, l0, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16198
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16199
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16200
	Fn9395(m, l0, c)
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
func Fn9443(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, e, j, c, k, f, l, n int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 178138
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = e | 1
	Fn9445(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178139
	c = Fn22911(m, 82913368)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = 1
	Fn9446(m, c, f, l0, f)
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
func Fn9448(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 178141
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = e | 1
	Fn9445(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178142
	c = Fn22911(m, 82913368)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn9446(m, c, 1, l0, 0)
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
func Fn9495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, e, f, j, k, l, n int32
	_ = g
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 170441
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170442
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = Fn12504(m, l1, f, e, d, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 48
		return k
	}
b:
	return 0
}
func Fn9690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k, l, n, o, p, q float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148190
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83101624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148191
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148192
	k = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+32))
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
func Fn10042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176021
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83113184)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176022
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn13705(m, c, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176023
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn13616(m, c, l1)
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
func Fn10070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70584
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1444 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70585
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn10067(m, b, c, l2, l3, b)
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
func Fn10104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173680
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83113184)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173681
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn13705(m, c, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173682
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn13616(m, c, l1)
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
func Fn10133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70334
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if uint32(i+-1439) < 12 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70335
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn10131(m, l0, c, l2, b)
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
func Fn10159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70080
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1444 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70081
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn10157(m, b, c, l2, l3, b)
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
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 67943
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if uint32(i+-1439) < 12 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 67944
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn10166(m, l0, c, l2, b)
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
func Fn10185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64684
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if uint32(i+-1441) < 2 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64685
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn10183(m, b, c, l2, l3, b)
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
func Fn10202(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 452032423002112
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[56]))
	g = Fn15447(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105248
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	j = Fn15447(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105249
	l = *(*int32)(unsafe.Add(a, _consts[60]))
	n = Fn15447(m, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[61])) = n
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn10205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 69782
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1444 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 69783
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn10198(m, l0, c, l2, l3, b)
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
func Fn10476(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80368
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82755664)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80369
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82960264)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80370
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = base.I32_div_s(c-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		o = 0
		*(*int32)(unsafe.Add(a, _consts[62])) = c
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45510
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82645600)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10697(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l int32
	_, _ = e, j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191516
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191517
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191519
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
func Fn10780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, e, i, d, j, k, l, n int32
	_ = j
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 419163038285826
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn11777(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97595
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97597
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	j = Fn3462(m, d, e, l2)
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
func Fn10790(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, c, d, f, i, j, k, l, n int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 419893182726146
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97765
	f = Fn11775(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97767
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d == 0 {
		goto b
	}
	j = Fn2927(m, d, f)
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
func Fn10811(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75433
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
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[63]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75434
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[64])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10831(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75765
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
	s = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[66]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75766
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[67])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11116(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 690901324136450
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+180))
	d = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160865
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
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
	n = Fn17680(m, c, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return n
}
func Fn11190(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 689672963489794
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if h&1 != 0 {
		goto b
	}
	Fn18312(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160579
	d = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	k = Fn17680(m, c, d)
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
func Fn11274(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	var l, n float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 676165291343873
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	l = Fn11102(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157434
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = Fn11101(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return base.F64_add(base.F64_add(l, n), float64(5))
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
	return float64(0)
}
func Fn11371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 550859620483073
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
	i = *(*int32)(unsafe.Add(a, _consts[70]))
	c = Fn390(m, l2, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128258
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn11768(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128259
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
func Fn11423(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128310
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82509904)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128311
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	d = Fn11342(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn419(m, c, k, d)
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
func Fn11703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l int32
	var n, o, p, q, c, d int64
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 728722806145024
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = *(*int32)(unsafe.Add(a, _consts[72]))
	i = Fn4162(m, l1, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169670
	if l1 != 0 {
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
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	m.G0 = b + 16
	c = q * n
	d = p * o
	return base.B2i32(d < c) - base.B2i32(c < d)
}
func Fn11812(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, e, c, h, d, i int32
	var j float64
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 698030969847809
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	h = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 162493
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d != h {
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		j = *(*float64)(unsafe.Add(a, uint32(d)+8))
		m.G0 = b + 48
		return j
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
	return float64(0)
}
func Fn11875(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44471
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn11855(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44472
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44473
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
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 758255001272321
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	Fn11884(m, c, 34)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176546
	Fn11947(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176548
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	Fn11884(m, d, 34)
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
func Fn12015(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var n, o, b, e, p, c, q, r, f, g, d, h, i, j, k, l int32
	var s, t int32
	var u float64
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	e = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 92710
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	c = Fn22907(m, 82492040, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*float64)(unsafe.Add(a, uint32(b))) = l1
	r = m.G0
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(r-16)+12)) = b
	if f < 1 {
		goto b
	}
	g = b
	d = (c + 19) & -8
	h = f
c:
	i = (g + 7) & -8
	u = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(d))) = u
	j = 8
	k = h + -1
	if k != 0 {
		g = i + j
		d = d + j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 92711
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	Fn12147(m, l0, c, l)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn12190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k, l, n, o, p float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52637
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83108928)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52638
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52639
	j = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	p = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l, n)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(j, k)
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return c
}
func Fn12273(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, e, l, n, o, p, q, d, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57898
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25522(m, 83050640)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn2007(m, i, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57899
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 452 {
		d = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn12280(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93445
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82661232)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93446
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = Fn25522(m, 83051496)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn3810(m, c, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[4]))
		n = *(*int32)(unsafe.Add(a, _consts[5]))
		o = base.I32_div_s(l0-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, c, d, g, j, k, l, n, e, f, o int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l1 == h {
		e = l0
		f = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		e = l0
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93512
	g = Fn9634(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93514
	if l0 == 0 {
		goto c
	}
	k = Fn12994(m, l0, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = k
	f = n
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return e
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
func Fn12363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25764
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn22911(m, 83049104)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return c
}
func Fn12555(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	var o, p float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154561
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 83062624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l1, o)
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn12556(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	var o, p float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154563
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 83062624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, o)
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn12694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	var n, o float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 791034191675393
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn13616(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184179
	if d == 0 {
		goto b
	}
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	i = Fn13583(m, d, float64(0), base.F64_add(n, o))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn12724(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184941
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
	s = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[75]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184942
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return x
	}
a:
	return 0
}
func Fn12770(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184902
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
	s = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[76]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return x
	}
a:
	return 0
}
func Fn12796(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185050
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
	s = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[77]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return x
	}
a:
	return 0
}
func Fn12865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185291
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = e | 1
	Fn12861(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185292
	c = Fn22911(m, 82646704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185293
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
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
func Fn13014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 435857576165377
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101483
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+144))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return j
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
	return 0
}
func Fn13081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, o, d, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208447647776769
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if i&1 != 0 {
		goto b
	}
	Fn5656(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[79]))
	if c != k {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48534
	l = *(*int32)(unsafe.Add(a, _consts[80]))
	n = Fn1736(m, l, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = 1
		goto d
	}
c:
	d = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn13125(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j int64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 576784043081729
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134294
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		j = *(*int64)(unsafe.Add(a, uint32(c)+8))
		g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))+4))
		Fn25257(m, g, base.F32_demote_f64(l1), base.F32_demote_f64(l2))
		a = m.M
		*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l2
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l1
		*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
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
func Fn13289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, b, h, f, c, i, d, j, k, l int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 458809881395202
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == e {
		goto b
	}
	c = Fn13209(m, b, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106827
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	Fn13214(m, d, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return c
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
func Fn13457(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	var i, j, k, l, n, o float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188852
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	i = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	c = Fn22911(m, 83102656)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	n = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(base.F64_add(base.F64_mul(l1, k), base.F64_mul(l2, l)), o)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(n, base.F64_add(base.F64_mul(l1, i), base.F64_mul(l2, j)))
	m.G0 = b + 32
	return c
}
func Fn13520(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, e, l, n, o, p, q, d, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49821
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25522(m, 83106696)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn2007(m, i, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49822
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 420 {
		d = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn13746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k, l, n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17049
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83113960)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17050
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
	j = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = j
	k = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = k
	l = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	n = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = n
	m.G0 = b + 32
	return c
}
func Fn13808(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var r, s, b, t, u, e, v, k, w, x, f, y, z int32
	var A, B, g, h, C, D, E, F, c, G, o, p, q, H, i, j float64
	var I, J, K, L, d float64
	var l, n int64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92451
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	A = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	u = m.G0
	e = u - 16
	m.G0 = e
	l = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(l) {
		if 2146435071 < uint64(l) {
			c = base.F64_sub(l1, l1)
		} else {
			v = Fn25643(m, l1, e)
			a = m.M
			g = *(*float64)(unsafe.Add(a, uint32(e)+8))
			h = *(*float64)(unsafe.Add(a, uint32(e)))
			switch v & 3 {
			default:
				C = Fn25647(m, h, g, 1)
				a = m.M
				c = C
			case 1:
				D = Fn25648(m, h, g)
				a = m.M
				c = D
			case 2:
				E = Fn25647(m, h, g, 1)
				a = m.M
				c = base.F64_neg(E)
			case 3:
				F = Fn25648(m, h, g)
				a = m.M
				c = base.F64_neg(F)
			}
		}
	} else {
		if uint64(l) < 1045430272 {
			c = l1
		} else {
			B = Fn25647(m, l1, float64(0), 0)
			a = m.M
			c = B
		}
	}
	m.G0 = e + 16
	G = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	k = Fn22911(m, 83102656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	o = float64(0.5)
	p = base.F64_mul(A, o)
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_add(p, base.F64_mul(c, p))
	q = base.F64_mul(G, o)
	x = m.G0
	f = x - 16
	m.G0 = f
	n = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			d = base.F64_sub(l1, l1)
		} else {
			y = Fn25643(m, l1, f)
			a = m.M
			i = *(*float64)(unsafe.Add(a, uint32(f)+8))
			j = *(*float64)(unsafe.Add(a, uint32(f)))
			switch y & 3 {
			default:
				I = Fn25648(m, j, i)
				a = m.M
				d = I
			case 1:
				J = Fn25647(m, j, i, 1)
				a = m.M
				d = base.F64_neg(J)
			case 2:
				K = Fn25648(m, j, i)
				a = m.M
				d = base.F64_neg(K)
			case 3:
				L = Fn25647(m, j, i, 1)
				a = m.M
				d = L
			}
		}
	} else {
		if uint64(n) < 1044816030 {
			d = float64(1)
		} else {
			H = Fn25648(m, l1, float64(0))
			a = m.M
			d = H
		}
	}
	m.G0 = f + 16
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_add(q, base.F64_mul(q, d))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return k
}
func Fn14091(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64) {
	a := m.M
	var j, v, f, g, w, x, y, z, b, k, A, h, i, B, C, D float64
	var E, c, q, l, n, r, s, t, F, u, G float64
	var H, d, I, J, e, K int32
	var o, p int64
	j = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	H = m.G0
	d = H - 16
	m.G0 = d
	o = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(o) {
		if 2146435071 < uint64(o) {
			b = base.F64_sub(l1, l1)
		} else {
			I = Fn25643(m, l1, d)
			a = m.M
			f = *(*float64)(unsafe.Add(a, uint32(d)+8))
			g = *(*float64)(unsafe.Add(a, uint32(d)))
			switch I & 3 {
			default:
				w = Fn25647(m, g, f, 1)
				a = m.M
				b = w
			case 1:
				x = Fn25648(m, g, f)
				a = m.M
				b = x
			case 2:
				y = Fn25647(m, g, f, 1)
				a = m.M
				b = base.F64_neg(y)
			case 3:
				z = Fn25648(m, g, f)
				a = m.M
				b = base.F64_neg(z)
			}
		}
	} else {
		if uint64(o) < 1045430272 {
			b = l1
		} else {
			v = Fn25647(m, l1, float64(0), 0)
			a = m.M
			b = v
		}
	}
	m.G0 = d + 16
	k = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	J = m.G0
	e = J - 16
	m.G0 = e
	p = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(p) {
		if 2146435071 < uint64(p) {
			c = base.F64_sub(l1, l1)
		} else {
			K = Fn25643(m, l1, e)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(e)+8))
			i = *(*float64)(unsafe.Add(a, uint32(e)))
			switch K & 3 {
			default:
				B = Fn25648(m, i, h)
				a = m.M
				c = B
			case 1:
				C = Fn25647(m, i, h, 1)
				a = m.M
				c = base.F64_neg(C)
			case 2:
				D = Fn25648(m, i, h)
				a = m.M
				c = base.F64_neg(D)
			case 3:
				E = Fn25647(m, i, h, 1)
				a = m.M
				c = E
			}
		}
	} else {
		if uint64(p) < 1044816030 {
			c = float64(1)
		} else {
			A = Fn25648(m, l1, float64(0))
			a = m.M
			c = A
		}
	}
	m.G0 = e + 16
	q = base.F64_sub(base.F64_mul(k, c), base.F64_mul(b, j))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = q
	l = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	r = base.F64_sub(base.F64_mul(c, l), base.F64_mul(b, n))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = r
	s = base.F64_add(base.F64_mul(c, j), base.F64_mul(b, k))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = s
	t = base.F64_add(base.F64_mul(c, n), base.F64_mul(b, l))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = t
	F = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	u = base.F64_neg(l3)
	*(*float64)(unsafe.Add(a, uint32(l0)+56)) = base.F64_add(base.F64_add(F, base.F64_add(base.F64_mul(l2, j), base.F64_mul(l3, k))), base.F64_sub(base.F64_mul(q, u), base.F64_mul(l2, s)))
	G = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = base.F64_add(base.F64_add(G, base.F64_add(base.F64_mul(l2, n), base.F64_mul(l3, l))), base.F64_sub(base.F64_mul(r, u), base.F64_mul(l2, t)))
	return
}
func Fn14100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106409
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83131256)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 0
	Fn14101(m, c, l1, l2, d, d, l3, l4, l5)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14113(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, n, b, f, d, o, p, q, g int32
	var c, e, h, i, j, k float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto d
	}
	g = f
	k = float64(0)
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106423
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn14109(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106424
	e = Fn14114(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if base.F64_ne(c, c) != 0 {
		i = c
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto a
	}
	j = e
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = q
	k = base.F64_mul(j, float64(0.5))
	goto e
b:
	return float64(0)
c:
	j = i
	goto f
a:
	if base.F64_ge(c, e) != 0 {
		goto g
	}
	h = e
h:
	i = h
	goto c
g:
	h = c
	goto h
}
func Fn14115(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, e, c, h, d, i, j, k int32
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 457096189444097
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 614777323782145
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d != h {
		i = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		j = *(*int32)(unsafe.Add(a, uint32(d)+16))
		m.G0 = b + 48
		return base.B2i32(i < j)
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
	return 0
}
func Fn14131(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76078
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
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[38]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76079
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[81])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14153(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76142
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
	s = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[39]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[83])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14268(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, c, i, j, k, d, l, n, o, f, p, q int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 491537532190721
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = Fn1709(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j <= i {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114447
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn1702(m, d, l)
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
func Fn14323(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110400
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
b:
	c = Fn14324(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, _consts[84]))
	if h == i {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110400
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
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
	return
}
func Fn14450(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, e, i, j, k, d, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 474031245492224
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = 1
	e = *(*int32)(unsafe.Add(a, _consts[85]))
	if e&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = e | 1
	Fn14316(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110370
	j = Fn1931(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		d = c
		goto a
	}
	if l0 == 45 {
		d = c
		goto a
	}
	if l0 == 95 {
		d = c
		goto a
	}
	d = base.B2i32(l0 == 58) | base.B2i32(l0 == 46)
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return d
b:
	return 0
}
func Fn14535(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 51286
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[86]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = e | 1
	Fn14534(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51287
	c = Fn22911(m, 83151736)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51288
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn14533(m, c, l0, 0)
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
func Fn14542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, c, j, f, k, l, d, n, o, g, p, q int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189536906772481
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = j + l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44132
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = Fn1702(m, d, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = n
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return g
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
func Fn14627(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o int32
	var e, p int64
	_ = f
	f = 0
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 41738492182532
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = Fn22911(m, 83156272)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return c
}
func Fn14628(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9720
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn22911(m, 83156272)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return c
}
func Fn14774(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n int32
	var o, p float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 131601
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	o = Fn14755(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131603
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
	return float64(0)
b:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+108))
	p = m.T0[k].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return base.F64_sub(o, p)
}
func Fn14804(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n int32
	var o, p float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 131592
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	o = Fn14722(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131594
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
	return float64(0)
b:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+120))
	p = m.T0[k].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return base.F64_add(o, p)
}
func Fn14805(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n int32
	var o, p float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 131653
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	o = Fn14755(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131655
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
	return float64(0)
b:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+212))
	p = m.T0[k].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return base.F64_add(o, p)
}
func Fn14985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64476
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-4 == 1440 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64477
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn14983(m, b, c, l2, l3, b)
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
func Fn14994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 63631
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-4 == 1440 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63632
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn14992(m, l0, c, l2, b)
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
func Fn15029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 63843
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if uint32(i+-1439) < 12 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63844
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn15027(m, l0, c, l2, b)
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
func Fn15201(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, e, l, n, o, p, q, d, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103302
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25522(m, 83182152)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn2007(m, i, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103303
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 516 {
		d = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn15237(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 80222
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
	s = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[88]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 80223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[89])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100146
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	i = Fn1936(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if c != 160 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100147
	Fn15356(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	if l1 != c {
		d = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100148
	Fn15356(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 1
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn15476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n int32
	_ = j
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109700
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109702
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	j = Fn3472(m, c, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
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
func Fn15492(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 667828759822337
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155492
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn15493(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn15503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 808282780336129
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188194
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn15493(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn15510(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l, n int32
	var o float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 812783906062337
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189243
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+100))
	o = m.T0[j].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return base.F64_neg(o)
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
func Fn15517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109589
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 83196312)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109590
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn15480(m, d, l1, l0, float64(0))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109592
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
	Fn15516(m, c, d)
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
func Fn15536(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	var l, n float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 726699876548609
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	l = Fn15477(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169200
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = Fn15477(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return base.F64_mul(base.F64_add(l, n), float64(0.5))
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
	return float64(0)
}
func Fn15538(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169204
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 83196312)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169205
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn15480(m, d, l1, l0, float64(0))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169207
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
	Fn15516(m, c, d)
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
func Fn15576(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, e, c, j, k, f, d, l, n, o int32
	_ = j
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 453539956523010
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	j = Fn3482(m, c, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105600
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	Fn3964(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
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
func Fn15603(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13420
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[90]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = d | 1
	Fn15448(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13421
	e = Fn15604(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13422
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = Fn5064(m, e, 2)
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
func Fn15628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26103
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83183456)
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
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26104
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn15611(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, l, n int32
	var e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 532236642287617
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	d = Fn13616(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123923
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = float64(10)
	j = Fn13583(m, d, e, e)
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
func Fn15769(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 129483
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129484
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
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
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
func Fn15837(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 688259919249409
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto b
	}
	c = Fn15823(m, l0, l1, float64(0))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = Fn13583(m, c, float64(16), float64(4))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return h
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
func Fn15892(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 687572724482049
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto b
	}
	c = Fn15823(m, l0, l1, float64(0))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160090
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = Fn13583(m, c, float64(6), float64(2))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return h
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
func Fn15897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, l, n, o int32
	var e float64
	f = 0
	e = float64(0)
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 759620800872449
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	d = Fn15888(m, c, l1, e, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176866
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn13583(m, d, base.F64_convert_i32_s(j*10), float64(0))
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
func Fn16334(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, e, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = Fn1733(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22237
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	k = Fn1725(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = 1
		goto d
	}
b:
	e = 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return e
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
func Fn16410(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, c, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104622
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if h&1 != 0 {
		goto b
	}
	Fn18312(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104624
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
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
	k = Fn18001(m, c, d)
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
func Fn16467(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, d, l, e, n, f, o, c, p, q int32
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, _consts[92]))
	if j != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150154
	d = 89445648
	l = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if l&1 == 0 {
		f = d
		goto a
	}
	c = d
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 16
	return p
a:
	Fn18312(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	c = f
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150155
	e = 89445604
	n = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if n&1 != 0 {
		c = e
		goto b
	}
	f = e
	goto a
d:
	return 0
}
func Fn16558(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, e, l, n, o, p, q, d, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126287
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25522(m, 83245928)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn2007(m, i, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126288
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 614 {
		d = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn16590(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, e, l, n, o, p, q, d, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104327
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25522(m, 83247096)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn2007(m, i, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104328
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 522 {
		d = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn16655(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61448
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
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[93]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61449
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16663(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62706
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
	s = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[96]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62707
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[97])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, e, i, f, j, k, l, c, n int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if l1 == d {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60162
	e = Fn1732(m, l1, 40)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if e == -1 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60163
	f = Fn1732(m, l1, 41)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if f == -1 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60164
	k = Fn21099(m, l1, e+1, f, 10, -1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn16694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 60466
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1436 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60467
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn16691(m, l0, c, l2, l3, b)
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
func Fn16754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 60741
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l2 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60742
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	c = Fn15667(m, l2, l1, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60743
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = Fn2174(m, c, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		d = 1
		goto d
	}
c:
	d = 0
d:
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
func Fn16756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 60744
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1436 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60745
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn16752(m, l0, c, l2, l3, b)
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
func Fn16784(m *base.Module) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62732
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
	s = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	z = *(*int64)(unsafe.Add(a, _consts[99]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn3469(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, _consts[100])) = w
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59695
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1436 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn16837(m, b, c, l2, l3, b)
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
func Fn16907(m *base.Module) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62783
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
	s = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	z = *(*int64)(unsafe.Add(a, _consts[49]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn3469(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, _consts[101])) = w
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16974(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	var l float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149517
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn16957(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149519
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = b + 32
	return l
a:
	return float64(0)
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
func Fn17117(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var h, i, b, j, d, k, l, n, o int32
	var c, e, f, g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if base.F64_lt(l1, float64(0)) == h {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 136465
	d = Fn22911(m, 82573472)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136467
	Fn22925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	if base.F64_ne(c, c) != 0 {
		f = c
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto b
	}
	g = l1
e:
	*(*float64)(unsafe.Add(a, uint32(l0)+64)) = g
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
a:
	return
c:
	g = f
	goto e
b:
	if base.F64_ge(c, l1) != 0 {
		goto f
	}
	e = l1
g:
	f = e
	goto c
f:
	e = c
	goto g
}
func Fn17118(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var h, i, b, j, d, k, l, n, o int32
	var c, e, f, g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if base.F64_lt(l1, float64(0)) == h {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 136468
	d = Fn22911(m, 82573472)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136470
	Fn22925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*float64)(unsafe.Add(a, uint32(l0)+72))
	if base.F64_ne(c, c) != 0 {
		f = c
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto b
	}
	g = l1
e:
	*(*float64)(unsafe.Add(a, uint32(l0)+72)) = g
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
a:
	return
c:
	g = f
	goto e
b:
	if base.F64_ge(c, l1) != 0 {
		goto f
	}
	e = l1
g:
	f = e
	goto c
f:
	e = c
	goto g
}
func Fn17127(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, e, f, n int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148722
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = Fn17125(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148724
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn7838(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148725
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = b + 32
	if e != 0 {
		goto c
	}
	f = 5
d:
	return f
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
c:
	f = e + 6
	goto d
}
func Fn17187(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	var l float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151398
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn17184(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151400
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = b + 32
	return l
a:
	return float64(0)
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
func Fn17240(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, g, d, c, h, i, j int32
	var k, l float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 646843549614081
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn17236(m, l0, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150606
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
	k = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	l = *(*float64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = b + 32
	return base.F64_add(base.F64_add(base.F64_add(l, k), float64(20)), float64(8))
}
func Fn17405(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	var l float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 150025
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn17401(m, l0, b, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150027
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150028
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = b + 32
	return l
a:
	return float64(0)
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
func Fn17631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, d, h, c, i, j, k, l, n, o, p, e, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26434
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn17630(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26435
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, _consts[102]))
	k = Fn1736(m, j, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26436
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	o = Fn1736(m, n, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = base.B2i32(o != 0)
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return e
a:
	return 0
}
func Fn17632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, d, h, c, i, j, k, l, n, o, p, e, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26437
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn17630(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26438
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	k = Fn1736(m, j, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26439
	n = *(*int32)(unsafe.Add(a, _consts[105]))
	o = Fn1736(m, n, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = base.B2i32(o != 0)
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return e
a:
	return 0
}
func Fn17652(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 46303
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83282928)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46304
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn17654(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = base.I32_div_s(c-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn17726(m *base.Module, l0 float64) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18348
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = e | 1
	Fn17728(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18349
	c = Fn22911(m, 83299536)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18350
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn17729(m, c, l0, l0, l0, l0)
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
func Fn17789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, e, j, k, l, f, n, o int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 667910364200962
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == g {
		goto b
	}
	e = Fn12308(m, c, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 155511
	k = Fn17773(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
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
func Fn17821(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18393
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = e | 1
	Fn17728(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18394
	c = Fn22911(m, 83299536)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18395
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn17729(m, c, l0, l1, l2, l3)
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
func Fn17857(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k int32
	var l, n float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799443737640961
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn18430(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186136
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186137
	n = Fn17505(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return base.F64_add(l, n)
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
	return float64(0)
}
func Fn17864(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k int32
	var l, n float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799624126267393
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn18545(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186179
	n = Fn17505(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return base.F64_add(l, n)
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
	return float64(0)
}
func Fn17910(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k int32
	var l, n float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799804514893825
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn18564(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186220
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186221
	n = Fn17505(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return base.F64_add(l, n)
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
	return float64(0)
}
func Fn17968(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n int32
	var o float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799937658880001
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+152))
	d = m.T0[j].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186251
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		o = *(*float64)(unsafe.Add(a, uint32(d)+8))
		m.G0 = b + 32
		return o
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
func Fn17969(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n int32
	var o float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799924773978113
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+152))
	d = m.T0[j].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186248
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		o = *(*float64)(unsafe.Add(a, uint32(d)+16))
		m.G0 = b + 32
		return o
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
func Fn18016(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 200205605535745
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn17681(m, l0, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46616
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+136))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, c)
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
func Fn18039(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71767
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
	s = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[109]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[110])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70797
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1446 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn18088(m, b, c, l2, l3, l4)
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
func Fn18114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71350
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 1446 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71351
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn18115(m, l0, c, l2, l3, b)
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
func Fn18140(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 350336187367425
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = Fn21045(m, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 10 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81571
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	Fn21047(m, d)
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
func Fn18389(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 394131968884737
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 393827026206721
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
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
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91767
	i = Fn13464(m, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 48
		return i
	}
b:
	return 0
}
func Fn18411(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, e, i, j, k, l int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 697554228477953
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162413
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162415
	e = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	i = Fn9364(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn18470(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k int32
	var l, d, n, o, p float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 168299
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83106976)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168301
	l = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	d = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	n = Fn18473(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168302
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	p = Fn18474(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_add(o, p)
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(d, n)
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = l
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = d
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn18489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 820566386802689
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191055
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+144))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return j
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
	return 0
}
func Fn18717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k, l, n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191152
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191153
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191154
	k = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l, n)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(j, k)
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return c
}
func Fn18872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173336
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83113184)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173337
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn13705(m, c, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173338
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn13616(m, c, l1)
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
func Fn19008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k int32
	var l, n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162209
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	l = Fn19006(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162210
	n = Fn19007(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162211
	c = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162212
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13485(m, c, n, l)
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
func Fn19122(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var e, f, b, g, d, c, h, i, j, k, l int32
	_, _ = e, j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186509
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186510
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186512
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
func Fn19126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k int32
	var l, n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113463
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	l = Fn19020(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113464
	n = Fn19021(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113465
	c = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13485(m, c, n, l)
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
func Fn19244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k int32
	var l, n int64
	_ = l
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127049
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	l = Fn19240(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127050
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127051
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn13193(m, l1, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Fn25072(m, n)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return
}
func Fn19245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k int32
	var l, n int64
	_ = l
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127052
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	l = Fn19240(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127053
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127054
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn13193(m, l1, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Fn25073(m, n)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return
}
func Fn19292(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, e, i, j, k, d, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 81698867904512
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = 1
	e = *(*int32)(unsafe.Add(a, _consts[111]))
	if e&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = e | 1
	Fn19285(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19023
	j = Fn1930(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l0 == 95 {
		d = c
		goto b
	}
	if j != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19024
	d = base.B2i32(base.B2i32(l0&63488 == 55296) != 0)
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn19337(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, e, i, j, k, l, n, d, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 79555679223808
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = 1
	e = *(*int32)(unsafe.Add(a, _consts[112]))
	if e&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = e | 1
	Fn19297(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18524
	j = Fn19298(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l0 == 36 {
		d = c
		goto b
	}
	if j != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18525
	l = Fn19300(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn19369(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, c, i, j, k, d, l, n, o, f, p, q int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80977313398785
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn19317(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j <= i {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18856
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = Fn19318(m, d, l)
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
func Fn19381(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, c, i, j, k, d, l, n, o, f, p, q int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81037442940929
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn19317(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j <= i+1 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18870
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = Fn19318(m, d, l+1)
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
func Fn19499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, f, j, k, d, l, n, e, o, p int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54589034332161
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto c
	}
	f = 1
	j = Fn3917(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		e = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12711
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = Fn19499(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = f
		goto b
	}
d:
	e = 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return e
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
func Fn19574(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_ = i
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22530
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 83372888)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22531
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
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22532
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	i = Fn24415(m, l0, l1, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return
}
func Fn19626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 122355028328450
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28489
	i = *(*int32)(unsafe.Add(a, _consts[113]))
	d = Fn19575(m, i, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28490
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = Fn19576(m, c, d)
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
func Fn19755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, c, j, f, k, l, n, o, p, d, q int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46785078755329
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = Fn19756(m, e, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = 0
	if c == f {
		d = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-1775) < 2 {
		d = c
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn20481(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 692211289161729
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161169
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161170
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = Fn20482(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return i
c:
	Fn22930(m)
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
func Fn20506(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, d, j, k, l, e, n, o, p, q, r, s, f int32
	var g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d != 0 {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105545
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+180))
	e = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	f = s
	g = e
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 16
	return g
b:
	return 0
}
func Fn20554(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 692353023082498
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if h&1 != 0 {
		goto b
	}
	Fn18312(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161203
	d = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	k = Fn17680(m, c, d)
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
func Fn20560(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 540916771192834
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if h&1 != 0 {
		goto b
	}
	Fn18312(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125944
	d = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	k = Fn17680(m, c, d)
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
func Fn20589(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k float64
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 423204602511361
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 422994149113856
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	c = Fn20587(m, l0, d, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98536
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
	k = *(*float64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = b + 48
	return k
}
func Fn20637(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, g, d, v, e, f int32
	var h, i, j, w, k, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77615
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
	s = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[117]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77616
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn3469(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[118])) = x
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, c, d, i int32
	var e, f, j, k float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177613
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l1 == g {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_lt(e, base.F64_add(base.F64_add(f, j), float64(4))) == 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_lt(f, base.F64_add(base.F64_add(e, k), float64(4))) != 0 {
		d = 1
		goto c
	}
b:
	d = 0
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	m.G0 = b + 32
	return d
a:
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn20888(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k int32
	var l, n float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 757099655069697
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
	l = Fn20863(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176277
	c = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = Fn20865(m, l0, l1, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.G0 = b + 32
		return base.F64_add(base.F64_add(base.F64_add(l, n), base.F64_convert_i32_s(k)), float64(-8))
	}
a:
	return float64(0)
}
func Fn20945(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j int32
	var k float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 180077
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83102656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180078
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = Fn20935(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180079
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = k
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(-40)
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn21003(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52550
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[120]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = d | 1
	Fn21004(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52551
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52552
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn21005(m, l0, 0, j)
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
func Fn21116(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, e, l, n, o, p, q, d, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105546
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25522(m, 83438200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn2007(m, i, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105547
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 540 {
		d = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn21229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76415
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[121]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = d | 1
	Fn21213(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76416
	e = Fn21230(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9043(m, l0, 0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21254(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n int32
	var o float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 705091896082433
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+152))
	d = m.T0[j].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		o = *(*float64)(unsafe.Add(a, uint32(d)+8))
		m.G0 = b + 32
		return o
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
func Fn21308(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, e, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 588706872295425
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = Fn3474(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137071
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	k = Fn3474(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = 1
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
func Fn21343(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, g, h, c, i, j, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, _consts[122]))
	if g == h {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32192
	c = Fn22911(m, 82587408)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32193
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn1605(m, c, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32194
	Fn22925(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.G0 = b + 32
	return n
a:
	return 0
}
func Fn21429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91122
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83452560)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91123
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21430(m, c, 5, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91124
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+104))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, c)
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
func Fn21526(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56527
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56528
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn21570(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190135
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190136
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190137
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
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 829950890344448
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, _consts[124]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = c | 1
	Fn21687(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn21696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, d, c, h, i, j, k, l, e, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == f {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54221
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54222
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+112))
	m.T0[j].(func(*base.Module, int32, int32))(m, l2, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = l
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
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
func Fn21768(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, d, e, c, f, k, l, n, o, p, q, g, h, r int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e != 0 {
		g = d
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181059
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	f = Fn21738(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = q
	h = f
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return h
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
a:
	return 0
}
func Fn21904(m *base.Module, l0 int32, l1 float32) int32 {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	var l float32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		goto b
	}
	e = c
	f = 0
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
b:
	l = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	if base.F32_gt(base.F32_abs(base.F32_sub(l1, l)), float32(1e-07)) == 0 {
		e = c
		f = l0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206657
	d = Fn22911(m, 83472760)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21865(m, d, l0, l1, 2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = k
		f = d
		goto a
	}
c:
	return 0
}
func Fn22225(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 200541
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[125]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = e | 1
	Fn22188(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 200543
	c = *(*int32)(unsafe.Add(a, _consts[126]))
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
	k = Fn3917(m, c, l0)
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
func Fn22250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, c, s, t, u int32
	var d, e, h, i, j, b, v, k, l, n, f, o, p, g, w float32
	_ = q
	q = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 908789310029824
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if l1 != 0 {
		goto e
	}
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*float32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*float32)(unsafe.Add(a, uint32(l1)+32))
	if base.F32_ne(d, d) != 0 {
		i = d
		goto c
	}
	if base.F32_ne(d, float32(0)) != 0 {
		goto a
	}
	if base.F32_ne(e, float32(0)) != 0 {
		goto a
	}
	if base.F32_ne(base.F32_div(float32(1), e), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto a
	}
	j = e
g:
	*(*float32)(unsafe.Add(a, uint32(l0)+56)) = j
	b = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	v = *(*float32)(unsafe.Add(a, uint32(l1)+32))
	k = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	l = float32(0)
	if base.F32_gt(k, l) != 0 {
		goto h
	}
	n = l
i:
	f = base.F32_add(v, n)
	if base.F32_ne(b, b) != 0 {
		p = b
		goto d
	}
	if base.F32_ne(base.F32_div(float32(1), b), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto b
	}
	if base.F32_ne(b, float32(0)) != 0 {
		goto b
	}
	if base.F32_ne(f, float32(0)) != 0 {
		goto b
	}
	g = f
j:
	*(*float32)(unsafe.Add(a, uint32(l0)+60)) = g
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	w = *(*float32)(unsafe.Add(a, uint32(l0)+56))
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = base.F32_sub(g, w)
	m.G0 = c + 16
	return
f:
	return
c:
	j = i
	goto g
a:
	if base.F32_le(d, e) != 0 {
		goto k
	}
	h = e
l:
	i = h
	goto c
k:
	h = d
	goto l
h:
	n = k
	goto i
d:
	g = p
	goto j
b:
	if base.F32_ge(b, f) != 0 {
		goto m
	}
	o = f
n:
	p = o
	goto d
m:
	o = b
	goto n
}
func Fn22526(m *base.Module, l0 int32, l1 int32, l2 float32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d float32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206970
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83490080)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206971
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = float32(0)
	Fn22236(m, c, l1, l2, d, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 == d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194360
	g = Fn1709(m, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194361
	c = Fn22911(m, 83499360)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194362
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22569(m, c, l1, l2, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194363
	Fn22537(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return l0
a:
	return 0
}
func Fn22652(m *base.Module, l0 int32, l1 float32) int32 {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	var l float32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		goto b
	}
	e = c
	f = 0
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
b:
	l = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	if base.F32_gt(base.F32_abs(base.F32_sub(l1, l)), float32(1e-07)) == 0 {
		e = c
		f = l0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208161
	d = Fn22911(m, 83472760)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21865(m, d, l0, l1, 2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = k
		f = d
		goto a
	}
c:
	return 0
}
func Fn22738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201036
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201038
	Fn22783(m, l0, l1, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201039
	d = Fn22911(m, 83513216)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn22831(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 910262483812352
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[127]))
	g = Fn22523(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211938
	i = *(*int32)(unsafe.Add(a, _consts[129]))
	j = Fn22523(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211939
	l = *(*int32)(unsafe.Add(a, _consts[131]))
	n = Fn22523(m, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[132])) = n
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn22898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, e, d, c, j, k, l, n, f, g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1 <= d {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44128
		if l3 < d {
			c = l3
		} else {
			c = d
		}
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			base.MemoryCopy(m, (l1+15)&-4+l2, j, c)
		}
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + c
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l - c
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		f = c
		g = n
	} else {
		f = -1
		g = e
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return f
}
func Fn22925(m *base.Module, l0 int32) {
	a := m.M
	var j, e, k, l, b, f, g, c, d, n, o, p, h, i, q, r int32
	var s, t int32
	j = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = l0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = e
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[134])))
	if g == 0 {
		goto b
	}
	c = g
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+44))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, k+l<<3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		c = h
		goto f
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		b = i
		goto e
	}
d:
	Fn22926(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn95(m, s, r)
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
}
func Fn23136(m *base.Module) {
	a := m.M
	var V, o, p, i, W, X, q, Y, r, s, j, Z, t, aa, ab, u int32
	var ac, k, v, ad, ae, w, b, x, y, af, z, ag, ah, A, e, ai int32
	var B, aj, ak, C, al, am, an, ao, D, ap, aq, ar, E, as, F, c int32
	var f, G, H, l, at, I, d, au, J, K, L, av, aw, N, ax, O int32
	var ay, az, P, n, Q, aA, aB, R, S, aC, aD int32
	var aE, T, U, g, aF, h, aG, aH, aI, aJ int64
	_, _, _, _, _ = W, Y, aj, an, aC
	V = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if V != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[136]))
	if o < 1 {
		goto c
	}
	p = o
	i = 0
e:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[137]))
	q = *(*int32)(unsafe.Add(a, uint32(X+i<<2)))
	aE = int64(*(*int32)(unsafe.Add(a, _consts[5])))
	T = base.I64_extend_i32_s(q) - aE
	U = 2048
	g = base.I64_div_s(T, U)
	aF = int64(*(*int32)(unsafe.Add(a, uint32(q)+4)))
	h = base.I64_div_s(T+aF, U)
	Y = base.B2i32(h < g)
	if h < g {
		k = p
		goto f
	}
	r = base.I32_wrap_i64(g)
	if h < g {
		goto g
	}
	s = base.I32_wrap_i64(h)
h:
	j = r
i:
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	t = Z + j
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ab = aa | 4
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ab)
	u = j + 1
	if s+1 != u {
		j = u
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, _consts[136]))
	k = ac
f:
	v = i + 1
	if v < k {
		p = k
		i = v
		goto e
	}
c:
	Fn23140(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto j
	}
	ae = 0
	w = *(*int32)(unsafe.Add(a, _consts[138]))
	if w == ae {
		goto k
	}
	b = w
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if z < y {
		goto b
	}
	if uint32(z) < 1073741824 {
		goto m
	}
	ag = 0
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if ah&255 == ag {
		goto b
	}
m:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == A {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ai == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = b
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = int64(*(*int32)(unsafe.Add(a, _consts[5])))
	aH = base.I64_div_s(base.I64_extend_i32_s(B)-aG, int64(2048))
	C = ak + base.I32_wrap_i64(aH)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	am = al & 254
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(am)
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = int64(*(*int32)(unsafe.Add(a, _consts[5])))
	aJ = base.I64_div_s(base.I64_extend_i32_s(e)-aI, int64(2048))
	D = ao + base.I32_wrap_i64(aJ)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aq = ap & 254
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aq)
b:
	if x != 0 {
		b = x
		goto l
	}
k:
	ar = 0
	E = *(*int32)(unsafe.Add(a, _consts[139]))
	if E == ar {
		goto p
	}
	as = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	c = E
	f = as
q:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < H {
		goto r
	}
	if f != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = c
	d = c
a:
	if G != 0 {
		c = G
		f = d
		goto q
	}
	if d != 0 {
		goto t
	}
p:
	au = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = au
u:
	Fn25625(m)
	a = m.M
	J = Fn25626(m)
	a = m.M
	if J == 0 {
		goto v
	}
	K = J
w:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L < 0 {
		goto d
	}
	if uint32(L) < 1073741824 {
		goto x
	}
	av = 0
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if aw&255 == av {
		goto d
	}
x:
	Fn25629(m)
	a = m.M
y:
	N = Fn25626(m)
	a = m.M
	if N != 0 {
		K = N
		goto w
	}
v:
	Fn23144(m)
	a = m.M
	Fn25582(m)
	a = m.M
	Fn23162(m)
	a = m.M
	Fn23139(m)
	a = m.M
	Fn23163(m)
	a = m.M
	Fn23164(m)
	a = m.M
	Fn23165(m)
	a = m.M
	Fn23166(m)
	a = m.M
	Fn23167(m)
	a = m.M
	Fn23168(m)
	a = m.M
	Fn23169(m)
	a = m.M
	Fn23170(m)
	a = m.M
	Fn23171(m)
	a = m.M
	Fn23172(m)
	a = m.M
	Fn25583(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = ax
	O = *(*int32)(unsafe.Add(a, _consts[141]))
	if O < 1 {
		goto z
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[142]))
	P = O
	n = az
	Q = ay
A:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	R = aB + Q
	*(*int32)(unsafe.Add(a, _consts[140])) = R
	S = P + -1
	if S != 0 {
		P = S
		n = n + 4
		Q = R
		goto A
	}
z:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[136])) = aD
	return
g:
	s = r
	goto h
j:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto u
r:
	if F == 0 {
		d = f
		goto a
	}
	l = F + H<<3
B:
	at = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if at != 0 {
		d = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if I != 0 {
		l = I
		goto B
	}
	d = f
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	d = c
	goto a
d:
	Fn25628(m)
	a = m.M
	goto y
}
func Fn23462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 129974300311553
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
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
b:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+100))
	d = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30263
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = Fn23461(m, d)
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
func Fn23739(m *base.Module, l0 int32) int64 {
	a := m.M
	var j, k, b, l, n, o, p, q, d, r, s, t, u, v, w, f int32
	var c, x, y, g, z, A int32
	var h, i, e, B, C int64
	_, _ = j, v
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 141463337828352
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[143]))
	o = Fn23738(m, l0, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32938
	q = *(*int32)(unsafe.Add(a, _consts[144]))
	d = Fn23738(m, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32939
	s = *(*int32)(unsafe.Add(a, _consts[145]))
	t = Fn23738(m, l0, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = m.G0
	f = 16
	c = w - f
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 140243567116288
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	h = base.I64_extend_i32_s(o) - base.I64_extend_i32_u(base.B2i32(d < 3))
	i = Fn2103(m, h, 400)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = c + f
	if 2 < d {
		goto b
	}
	g = 9
c:
	z = base.I32_div_s((g+d)*153+2, int32(5))
	e = i*-400 + h
	B = base.I64_div_s(e, int64(4))
	C = base.I64_div_s(e, int64(-100))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 16
	return base.I64_extend_i32_s(t+z+-1) + i*146097 + B + e*365 + C + -719468 + 719163
a:
	return 0
b:
	g = -3
	goto c
}
func Fn23745(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, d, h, e, i, c, j, k, l int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33069
	e = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = *(*int32)(unsafe.Add(a, _consts[148]))
	c = Fn24163(m, e, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33071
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
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return
a:
	return
}
func Fn23754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q int32
	_ = o
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33255
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83643472)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33256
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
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
	return
b:
	o = Fn4068(m, l1, l2, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
}
func Fn23904(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, d, c, h, i, j, k int32
	var l, e, n int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	e = l + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if e <= n {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19554
	c = Fn22911(m, 83668464)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19555
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn23829(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19556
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
func Fn23911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, c, d, f, j, k, e, l, n int32
	_ = j
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 86139864088577
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	d = c
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f <= l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20057
	j = Fn3624(m, d, f+-1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20056
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		d = e
		goto c
	}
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
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
a:
	return
}
func Fn23942(m *base.Module, l0 int64) {
	a := m.M
	var f, g, b, d, e, h, c, i, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 < 167772161 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36414
	e = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = *(*int32)(unsafe.Add(a, _consts[151]))
	c = Fn24163(m, e, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36416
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
func Fn23959(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64) int32 {
	b := m.M
	var e, f, a, g, c, h int32
	var d float64
	e = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = g
	if base.F64_eq(l0, l1) != 0 {
		c = 1
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = 32332
		if base.F64_eq(base.F64_abs(l0), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
			c = 0
		} else {
			*(*int32)(unsafe.Add(b, uint32(a)+12)) = 32333
			if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
				c = 0
			} else {
				d = base.F64_abs(base.F64_sub(l1, l0))
				if base.F64_le(d, base.F64_abs(base.F64_mul(l1, l2))) != 0 {
					c = 1
				} else {
					c = base.F64_le(d, l3) | base.F64_le(d, base.F64_abs(base.F64_mul(l0, l2)))
				}
			}
		}
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.G0 = a + 16
	return c
}
func Fn23976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, d, e, l, n int32
	var c float64
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 149056840007680
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, _consts[152]))
	Fn23967(m, i, l2, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 34706
	c = Fn23956(m, l2, 0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 34707
	if base.F64_ne(c, c) != 0 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 34708
	d = base.B2i32(base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) == 0)
b:
	if d != 0 {
		goto c
	}
	e = 89435048
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return l
a:
	return 0
c:
	e = 89435044
	goto d
}
func Fn23988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, r, s, c, t, u, v, d, w int32
	var h, x, y int32
	var e, f, i, g float64
	_ = j
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 149327422947328
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn23967(m, n, l2, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 34771
	e = Fn23956(m, l2, 0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 34772
	f = Fn23956(m, l2, 1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	i = float64(1e-09)
	r = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if base.F64_eq(e, f) != 0 {
		d = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32332
	u = Fn1843(m, e)
	a = m.M
	if u != 0 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32333
	v = Fn1843(m, f)
	a = m.M
	if v != 0 {
		d = 0
		goto a
	}
	g = base.F64_abs(base.F64_sub(f, e))
	if base.F64_le(g, base.F64_abs(base.F64_mul(f, i))) != 0 {
		d = 1
		goto a
	}
	d = base.F64_le(g, float64(0)) | base.F64_le(g, base.F64_abs(base.F64_mul(e, i)))
a:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = c + 16
	if d != 0 {
		goto c
	}
	h = 89435048
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 16
	return x
b:
	return 0
c:
	h = 89435044
	goto d
}
func Fn23991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, r, s, c, t, u, v, d, w int32
	var h, x, y int32
	var e, f, i, g float64
	_ = j
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 149348897783808
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn23967(m, n, l2, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 34776
	e = Fn23956(m, l2, 0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 34777
	f = Fn23956(m, l2, 1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	i = float64(1e-09)
	r = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if base.F64_eq(e, f) != 0 {
		d = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32332
	u = Fn1843(m, e)
	a = m.M
	if u != 0 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32333
	v = Fn1843(m, f)
	a = m.M
	if v != 0 {
		d = 0
		goto a
	}
	g = base.F64_abs(base.F64_sub(f, e))
	if base.F64_le(g, base.F64_abs(base.F64_mul(f, i))) != 0 {
		d = 1
		goto a
	}
	d = base.F64_le(g, float64(0)) | base.F64_le(g, base.F64_abs(base.F64_mul(e, i)))
a:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = c + 16
	if d != 0 {
		goto c
	}
	h = 89435048
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 16
	return x
b:
	return 0
c:
	h = 89435044
	goto d
}
func Fn24161(m *base.Module, l0 int64) {
	a := m.M
	var f, g, b, d, e, h, c, i, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 < 16777217 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30413
	e = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = *(*int32)(unsafe.Add(a, _consts[154]))
	c = Fn24163(m, e, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30415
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
func Fn24246(m *base.Module, l0 int64) {
	a := m.M
	var f, g, b, d, e, h, c, i, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 < 67108865 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30416
	e = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = *(*int32)(unsafe.Add(a, _consts[155]))
	c = Fn24163(m, e, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30418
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
func Fn24259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, e, c, n, o, p, q, f, g, h, r int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 129540508614656
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	d = *(*int32)(unsafe.Add(a, _consts[156]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = d | 1
	Fn24220(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	if l1 < 1 {
		h = i
		goto c
	}
	e = l1
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30163
	n = Fn24221(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn24222(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p + c
	g = e + -1
	if g != 0 {
		e = g
		c = f
		goto d
	}
	h = f
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 16
	return h
a:
	return 0
}
func Fn24435(m *base.Module, l0 float64, l1 float64) float64 {
	c := m.M
	var J, K, b, t, u, o, v, i, j, k, l, w, p, f, L, x int32
	var g, q, d, y, r, z, s, A, n, e, B, h, C, D int64
	var E, F, a, G, H, I float64
	J = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = J
	t = *(*int32)(unsafe.Add(c, _consts[0]))
	*(*int32)(unsafe.Add(c, _consts[0])) = b
	*(*int32)(unsafe.Add(c, uint32(b))) = t
	g = base.I64_reinterpret_f64(l1)
	q = g << 1
	if q == 0 {
		goto b
	}
	if base.F64_ne(l1, l1) != 0 {
		goto b
	}
	d = base.I64_reinterpret_f64(l0)
	u = 2047
	o = base.I32_wrap_i64(int64(uint64(d)>>52)) & u
	if o != u {
		goto e
	}
b:
	E = base.F64_mul(l0, l1)
	a = base.F64_div(E, E)
a:
	if base.F64_ne(a, float64(0)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 30493
	L = *(*int32)(unsafe.Add(c, uint32(b)))
	I = base.F64_copysign(float64(0), l1)
	x = L
g:
	*(*int32)(unsafe.Add(c, _consts[0])) = x
	m.G0 = b + 16
	return I
f:
	G = float64(0)
	if base.F64_lt(a, G)^base.F64_lt(l1, G) != 0 {
		goto h
	}
	H = a
i:
	I = H
	x = t
	goto g
e:
	y = d << 1
	if uint64(q) < uint64(y) {
		goto j
	}
	if y == q {
		goto k
	}
	F = l0
l:
	a = F
	goto a
j:
	v = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if o == 0 {
		goto m
	}
	z = d&4503599627370495 | 4503599627370496
	j = o
n:
	if v != 0 {
		goto o
	}
	s = g << 12
	k = 0
p:
	if s < 0 {
		goto q
	}
	s = s << 1
	k = k + -1
	goto p
k:
	F = base.F64_mul(l0, float64(0))
	goto l
m:
	r = d << 12
	i = 0
r:
	if !(r < 0) {
		r = r << 1
		i = i + -1
		goto r
	}
	z = d << (uint(base.I64_extend_i32_u(1-i)) % 64)
	j = i
	goto n
c:
	if j < l {
		goto s
	}
	w = l
t:
	n = z
	p = j
u:
	e = n - A
	if p <= l {
		goto v
	}
	if -1 < e {
		goto w
	}
	D = n
x:
	n = D << 1
	p = p + -1
	goto u
q:
	A = g << (uint(base.I64_extend_i32_u(1-k)) % 64)
	l = k
	goto c
o:
	A = g&4503599627370495 | 4503599627370496
	l = v
	goto c
s:
	w = j
	goto t
d:
	h = B
	f = w
y:
	if 4503599627370495 < uint64(h) {
		goto z
	}
	h = h << 1
	f = f + -1
	goto y
A:
	if e != 0 {
		B = e
		goto d
	}
	a = base.F64_mul(l0, float64(0))
	goto a
w:
	if e != 0 {
		D = e
		goto x
	}
	a = base.F64_mul(l0, float64(0))
	goto a
v:
	if -1 < e {
		goto A
	}
	B = n
	goto d
z:
	if 0 < f {
		goto B
	}
	C = int64(uint64(h) >> (uint(base.I64_extend_i32_u(1-f)) % 64))
C:
	a = base.F64_reinterpret_i64(C | d&int64(-9223372036854775807-1))
	goto a
B:
	C = h + -4503599627370496 | base.I64_extend_i32_u(f)<<52
	goto C
h:
	H = base.F64_add(l1, a)
	goto i
}
func Fn24441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, d, h, i, j, k, l, n, c, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 129278515609600
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	d = *(*int32)(unsafe.Add(a, _consts[156]))
	if d&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = d | 1
	Fn24220(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	if l0 == 0 {
		c = l1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-2475) < 4294967294 {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30101
	l = Fn24229(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn24540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, d, e, f, c, g, o, p, h, i, q, j, k, r int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l1 < e {
		j = d
		k = l
		goto b
	}
	f = 0
	c = f
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24123
	o = Fn1702(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = g + base.B2i32(o == 10)
	i = c + 1
	if l1 != i {
		c = i
		g = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = q
	k = h
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return k
d:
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
func Fn24548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q int32
	_ = o
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35235
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83643472)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35236
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(c-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35238
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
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
a:
	return
b:
	o = Fn3462(m, l0, l1, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
}
func Fn24670(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	b := m.M
	var i, j, a, k, l, f, n int32
	var c, d, g, h, e, o, p int64
	_ = i
	i = 0
	j = m.G0
	a = j - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 140243567116288
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	c = l0 - base.I64_extend_i32_u(base.B2i32(l1 < 3))
	d = 400
	g = base.I64_div_s(c, d)
	h = g - base.I64_extend_i32_u(base.B2i32(d^c < 0)&base.B2i32(g*d != c))
	l = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[0])) = l
	m.G0 = a + 16
	if 2 < l1 {
		f = -3
	} else {
		f = 9
	}
	n = base.I32_div_s((f+l1)*153+2, int32(5))
	e = h*-400 + c
	o = base.I64_div_s(e, int64(4))
	p = base.I64_div_s(e, int64(-100))
	return base.I64_extend_i32_s(l2+n+-1) + h*146097 + o + e*365 + p + -719468
}
func Fn24721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, e, c, h, d, i, j, k, l int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 517479134658561
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120486
	d = h + l1
	if d < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(i <= d) {
		j = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return j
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
	return 0
}
func Fn24729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, e, c, h, d, i, j, k, l int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 517311630934017
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120447
	d = h + l1
	if d < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(i <= d) {
		j = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return j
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
	return 0
}
func Fn24747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, c, i, j, d, k, l, n, o int32
	_, _ = i, k
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109200
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	Fn24748(m, l0, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109202
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	i = Fn1723(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109204
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	k = Fn1586(m, d, 0)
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
func Fn24796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111574
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[157]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = e | 1
	Fn24793(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111575
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111576
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
a:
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
}
func Fn24797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111577
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[157]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = e | 1
	Fn24793(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111578
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111579
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
a:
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
}
func Fn24798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111580
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[157]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = e | 1
	Fn24793(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111581
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111582
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
a:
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
}
func Fn24799(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111583
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[157]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = d | 1
	Fn24793(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111584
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111585
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = Fn1340(m, l0, -1)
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
func Fn24800(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111586
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[157]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = d | 1
	Fn24793(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111587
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111588
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = Fn1340(m, l0, 1)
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
func Fn24804(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111602
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[157]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = e | 1
	Fn24793(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111603
	c = Fn24803(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111604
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.G0 = b + 32
	return n
}
func Fn24805(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111605
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[157]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = e | 1
	Fn24793(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111606
	c = Fn24803(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111607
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.G0 = b + 32
	return n
}
func Fn24807(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111611
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[157]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = e | 1
	Fn24793(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111612
	c = Fn24802(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111613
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.G0 = b + 32
	return n
}
func Fn24978(m *base.Module, l0 float64, l1 float64) float64 {
	c := m.M
	var n, o, d, p, f, q, r int32
	var a, b, g, h, i, j, k, e, l float64
	_ = n
	n = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int64)(unsafe.Add(c, uint32(d)+8)) = 482342007209984
	p = *(*int32)(unsafe.Add(c, _consts[0]))
	*(*int32)(unsafe.Add(c, _consts[0])) = d
	*(*int32)(unsafe.Add(c, uint32(d))) = p
	f = *(*int32)(unsafe.Add(c, _consts[157]))
	if f&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(c, _consts[157])) = f | 1
	Fn24793(m)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
e:
	a = base.F64_abs(l0)
	b = base.F64_abs(l1)
	if base.F64_ne(a, a) != 0 {
		h = a
		goto c
	}
	if base.F64_ne(a, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(base.F64_div(float64(1), b), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	i = b
g:
	if base.F64_ne(a, a) != 0 {
		k = a
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), a), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(a, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto b
	}
	e = b
h:
	r = *(*int32)(unsafe.Add(c, uint32(d)))
	*(*int32)(unsafe.Add(c, _consts[0])) = r
	m.G0 = d + 16
	l = base.F64_div(i, e)
	return base.F64_mul(e, base.F64_sqrt(base.F64_add(base.F64_mul(l, l), float64(1))))
f:
	return float64(0)
c:
	i = h
	goto g
a:
	if base.F64_le(a, b) != 0 {
		goto i
	}
	g = b
j:
	h = g
	goto c
i:
	g = a
	goto j
d:
	e = k
	goto h
b:
	if base.F64_ge(a, b) != 0 {
		goto k
	}
	j = b
l:
	k = j
	goto d
k:
	j = a
	goto l
}
func Fn24995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 482634064986112
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[157]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = c | 1
	Fn24793(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112373
	if l0 != 0 {
		goto c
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
c:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return l1
}
func Fn24996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 482642654920704
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[157]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = c | 1
	Fn24793(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112375
	if l0 != 0 {
		goto c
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
c:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return l1
}
func Fn25003(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k float64
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 482719964332032
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[157]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = c | 1
	Fn24793(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112393
	if l0 != 0 {
		goto c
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
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	j = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(j, float64(16))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = base.F64_add(k, float64(8))
	m.G0 = b + 16
	return
}
func Fn25135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c == 0 {
		f = h
		g = e
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, h, i, c)
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = k
		g = l
	}
	if uint32(g) < uint32(l2) {
		d = g
	} else {
		d = l2
	}
	if d == 0 {
		o = f
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, f, l1, d)
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn25158(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, j, d, k, e, f, g, b, l, n, o, p, q, h, r int32
	var s, t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+132))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(c))) = i - j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if d == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		f = k - e
		g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		if uint32(f) < uint32(g) {
			b = f
		} else {
			b = g
		}
		if b == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
			n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			base.MemoryCopy(m, l+e, l0+n+234098, b)
		}
		o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = o + b
		p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = p - b
		q = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		h = q + b
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = h
		r = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		*(*int32)(unsafe.Add(a, uint32(r))) = h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		return base.B2i32(t == 0)
	}
	return 0
}
func Fn25184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, e, c, d, h, i, p, q, j, k, l, f, n, r, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o == 0 {
		n = l0
		goto b
	}
d:
	return 0
a:
	return g
b:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	g = 1
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l0 + e&255<<2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 8 < uint32(d) {
		goto e
	}
	if uint32(b) < uint32(d) {
		goto d
	}
	l = c
	f = d
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(e) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b - f
	n = l
	goto b
e:
	h = 0
	if uint32(b) < 9 {
		g = h
		goto a
	}
	i = 2
	p = *(*int32)(unsafe.Add(a, uint32(d<<(uint(i)%32))+uint32(_consts[158])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	j = c + int32(uint32(p&e)>>6)&67108860 + q<<(uint(i)%32)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(b+-8) < uint32(k) {
		g = h
		goto a
	}
	l = j
	f = k + 8
	goto f
}
func Fn25219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	p := m.M
	var e, f, g, h, d, b, i, j, c, a, k, l, n, o int32
	e = int32(uint32(l2) >> 24)
	if l3 == 255 {
		d = e
	} else {
		f = e * l3
		g = 8
		h = 16711935
		d = int32(uint32(f+int32(uint32(f)>>(uint(g)%32))&h+8388736)>>(uint(g)%32))&h - l3 + 255
	}
	if l1 < 1 {
	} else {
		b = l0
		i = l1
		for {
			j = *(*int32)(unsafe.Add(p, uint32(b)))
			c = 8
			a = 16711935
			k = int32(uint32(j)>>(uint(c)%32)) & a * d
			l = 8388736
			n = j & a * d
			*(*int32)(unsafe.Add(p, uint32(b))) = (k+int32(uint32(k)>>(uint(c)%32))&a+l)&-16711936 | int32(uint32(n+int32(uint32(n)>>(uint(c)%32))&a+l)>>(uint(c)%32))&a
			o = i + -1
			if o != 0 {
				b = b + 4
				i = o
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	p := m.M
	var e, f, g, h, d, b, i, j, c, a, k, l, n, o int32
	e = int32(uint32(l2^-1) >> 24)
	if l3 == 255 {
		d = e
	} else {
		f = e * l3
		g = 8
		h = 16711935
		d = int32(uint32(f+int32(uint32(f)>>(uint(g)%32))&h+8388736)>>(uint(g)%32))&h - l3 + 255
	}
	if l1 < 1 {
	} else {
		b = l0
		i = l1
		for {
			j = *(*int32)(unsafe.Add(p, uint32(b)))
			c = 8
			a = 16711935
			k = int32(uint32(j)>>(uint(c)%32)) & a * d
			l = 8388736
			n = j & a * d
			*(*int32)(unsafe.Add(p, uint32(b))) = (k+int32(uint32(k)>>(uint(c)%32))&a+l)&-16711936 | int32(uint32(n+int32(uint32(n)>>(uint(c)%32))&a+l)>>(uint(c)%32))&a
			o = i + -1
			if o != 0 {
				b = b + 4
				i = o
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, U, f, u, v, j, w, d, e, c, V, k, b, l, x, n int32
	var o, y, p, z, A, g, B, C, D, E, F, G, H, I, q, h int32
	var W, J, X, r, i, Y, Z, K, aa, L, N, O, ab, P, ac int32
	var s, Q, R, S, T int64
	t = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = t
	if l1 == t {
		goto c
	}
	if l2 < 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+72))
	v = u + l2
	j = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if v <= j {
		L = f
		N = u
		goto d
	}
	if j != 0 {
		goto e
	}
	w = 8
f:
	d = w
g:
	if d < v {
		d = d << 1
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+68))
	c = d << 2
	if c != 0 {
		goto h
	}
	Fn88(m, e)
	a = m.M
	i = 0
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+68)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = K
	N = aa
d:
	O = l2 << 2
	if O == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(L)+68))
	base.MemoryCopy(m, ab+N<<2, l1, O)
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(P)+72))
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = ac + l2
c:
	return
e:
	w = j
	goto f
h:
	if e == 0 {
		V = Fn83(m, c)
		a = m.M
		i = V
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	k = base.I32_wrap_i64(s)
	b = int32(1) << (uint(k) % 32)
	l = int32(int64(b) + int64(c))
	x = l + 4
	if uint32(x) < uint32(l) {
		goto j
	}
	n = x
k:
	if uint32(b) < uint32(n) {
		goto l
	}
	o = b
m:
	y = e - b
	p = base.I32_wrap_i64(int64(uint64(s) >> 5))
	z = int32(int64(b) + int64(p))
	A = z + 4
	if uint32(b) < uint32(A) {
		goto n
	}
	g = b
o:
	if 32768 < uint32(g) {
		goto p
	}
	B = base.I32_clz(o + -1)
	if B == 0 {
		goto b
	}
	Q = 1
	C = 32
	R = 65535
	if base.I32_wrap_i64(Q<<(uint(base.I64_extend_i32_u(C-base.I32_clz(g+-1))&R)%64)) != base.I32_wrap_i64(Q<<(uint(base.I64_extend_i32_u(C-B)&R)%64)) {
		goto b
	}
q:
	r = int32(int64(y) + int64(b))
r:
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = s&31 | base.I64_extend_i32_u(c)<<5
	i = r
	goto a
j:
	n = -1
	goto k
l:
	o = n
	goto m
b:
	H = Fn84(m, l, k)
	a = m.M
	if H == 0 {
		goto s
	}
	I = int32(int64(H) + int64(b))
	if uint32(c) < uint32(p) {
		goto t
	}
	q = p
u:
	if q == 0 {
		goto v
	}
	h = 0
w:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+h))))
	*(*uint8)(unsafe.Add(a, uint32(I+h))) = uint8(W)
	J = h + 1
	if uint32(J) < uint32(q) {
		h = J
		goto w
	}
v:
	Fn86(m, y, z, k)
	a = m.M
	r = I
	goto r
p:
	S = 1
	D = 32
	E = 65539
	F = 16
	G = -1
	T = 65535
	if base.I32_wrap_i64(S<<(uint(base.I64_extend_i32_u(D-base.I32_clz(int32(uint32(g+E)>>(uint(F)%32))+G))&T)%64)) == base.I32_wrap_i64(S<<(uint(base.I64_extend_i32_u(D-base.I32_clz(int32(uint32(o+E)>>(uint(F)%32))+G))&T)%64)) {
		goto q
	}
	goto b
n:
	g = A
	goto o
s:
	X = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = 48
	i = X
	goto a
t:
	q = c
	goto u
}
func Fn25284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, g int64
	var e, h, i, j, f, k, l, n, o, p, q int32
	_ = l
	if !(uint32(l2) < 3) {
		*(*int32)(unsafe.Add(a, _consts[159])) = 28
		return -1
	}
	b = base.I64_extend_i32_s(l1)
	if l2 != 1 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = b - base.I64_extend_i32_s(e-h)
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == j {
		goto b
	}
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		return -1
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = m.T0[p].(func(*base.Module, int32, int64, int32) int64)(m, l0, c, l2)
	a = m.M
	if d <= g {
		goto d
	}
	return -1
c:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q & -17
	return 0
}
func Fn25374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, f, g, h, i, b, c, d, j, e, k float32
	l = *(*float32)(unsafe.Add(a, uint32(l2)+16))
	n = *(*float32)(unsafe.Add(a, uint32(l2)+20))
	f = *(*float32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	h = *(*float32)(unsafe.Add(a, uint32(l1)))
	i = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*float32)(unsafe.Add(a, uint32(l2)))
	c = *(*float32)(unsafe.Add(a, uint32(l2)+8))
	d = *(*float32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*float32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*float32)(unsafe.Add(a, uint32(l2)+12))
	k = *(*float32)(unsafe.Add(a, uint32(l1)+12))
	*(*float32)(unsafe.Add(a, uint32(l0)+12)) = base.F32_add(base.F32_mul(d, j), base.F32_mul(e, k))
	*(*float32)(unsafe.Add(a, uint32(l0)+8)) = base.F32_add(base.F32_mul(b, j), base.F32_mul(c, k))
	*(*float32)(unsafe.Add(a, uint32(l0)+4)) = base.F32_add(base.F32_mul(h, d), base.F32_mul(i, e))
	*(*float32)(unsafe.Add(a, uint32(l0))) = base.F32_add(base.F32_mul(h, b), base.F32_mul(i, c))
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = base.F32_add(n, base.F32_add(base.F32_mul(d, f), base.F32_mul(e, g)))
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = base.F32_add(l, base.F32_add(base.F32_mul(b, f), base.F32_mul(c, g)))
	return
}
func Fn25440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, e, c, b, l, f, n, o, p, q, g, d, r, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	g = j
	d = k
c:
	if uint32(g) < uint32(d+l2) {
		h = 0
		goto a
	}
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, d, l2)
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = r + l2
	return 1
a:
	return h
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	b = e - c
	if l2 <= b {
		g = e
		d = c
		goto c
	}
	if b == 0 {
		goto e
	}
	base.MemoryCopy(m, l1, c, b)
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = l2 - b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l, l1+b, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = q
		h = base.B2i32(o == f)
		goto a
	}
	return 0
}
func Fn25495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a0, b, W, X, v, a1, Y, Z, w, a2, aa, f, a3, x, a4, ab int32
	var ac, a5, y, a6, ad, ae, z, a7, af, g, a8, A, a9, ag, ah, ba int32
	var B, c, ai, bb, n, h, bc, o, aj, bd, be, ak, bf, bg, al, am int32
	var bh, bi, C, an, p, D, E, ao, bj, bk, ap, aq, ar, bl, as, at int32
	var F, bm, au, i, bn, G, bo, av, aw, bp, H, d, ax, bq, q, j int32
	var br, r, ay, bs, bt, az, bu, bv, aA, aB, bw, bx, I, aC, s, J int32
	var K, aD, by, bz, aE, aF, aG, aH, L, e, aI, bA, t, k, bB, u int32
	var aJ, bC, bD, aK, bE, bF, aL, aM, bG, bH, aN, aO, N, O, aP, P int32
	var Q, R, aQ, bI, bJ, aR, aS, aT, S, aU, T, bK, aV, aW, U, bL int32
	var aX, l, bM, V, bN, aY, aZ, bO int32
	a0 = m.G0
	b = a0 - 16
	m.G0 = b
	W = 16711935
	X = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_rotr(l3&W, X) | base.I32_rotr(l3, int32(24))&W
	v = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a1 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = Y + v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(w) < uint32(Z) {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = Y
	ac = a2
f:
	base.MemoryCopy(m, ac+ab, b+X, v)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5 + v
a:
	y = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a6 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = ad + y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) < uint32(ae) {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = ad
	ah = a7
h:
	base.MemoryCopy(m, ah+ag, l1, y)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba + y
b:
	if l3 != 0 {
		goto i
	}
	B = -1
	c = l1
	ai = 4
j:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = 255
	h = 2
	bc = *(*int32)(unsafe.Add(a, uint32((bb^B)&n<<(uint(h)%32))+uint32(_consts[160])))
	o = 8
	aj = bc ^ int32(uint32(B)>>(uint(o)%32))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	be = *(*int32)(unsafe.Add(a, uint32((bd^aj)&n<<(uint(h)%32))+uint32(_consts[160])))
	ak = int32(uint32(aj)>>(uint(o)%32)) ^ be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	bg = *(*int32)(unsafe.Add(a, uint32((bf^ak)&n<<(uint(h)%32))+uint32(_consts[160])))
	al = int32(uint32(ak)>>(uint(o)%32)) ^ bg
	am = 3
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c+am))))
	bi = *(*int32)(unsafe.Add(a, uint32((bh^al)&n<<(uint(h)%32))+uint32(_consts[160])))
	C = int32(uint32(al)>>(uint(o)%32)) ^ bi
	an = c + 4
	p = ai + -4
	if uint32(am) < uint32(p) {
		B = C
		c = an
		ai = p
		goto j
	}
	if p == 0 {
		ar = C
		goto k
	}
	D = C
	E = an
	ao = p
l:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bk = *(*int32)(unsafe.Add(a, uint32((bj^D)&255<<2)+uint32(_consts[160])))
	ap = bk ^ int32(uint32(D)>>8)
	aq = ao + -1
	if aq != 0 {
		D = ap
		E = E + 1
		ao = aq
		goto l
	}
	ar = ap
k:
	S = ar ^ -1
m:
	aU = 16711935
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_rotr(S&aU, int32(8)) | base.I32_rotr(S, int32(24))&aU
	T = 4
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bK != 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = aV + T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(U) < uint32(aW) {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = aV
	aZ = bL
o:
	base.MemoryCopy(m, aZ+aY, b+12, T)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO + T
c:
	m.G0 = b + 16
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	goto a
e:
	if w != 0 {
		goto q
	}
	aa = 65536
r:
	f = aa
s:
	if uint32(f) < uint32(Z) {
		f = f << 1
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = Fn89(m, a3, f)
	a = m.M
	if x == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = a4
	ac = x
	goto f
q:
	aa = w
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	goto b
g:
	if z != 0 {
		goto u
	}
	af = 65536
v:
	g = af
w:
	if uint32(g) < uint32(ae) {
		g = g << 1
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = Fn89(m, a8, g)
	a = m.M
	if A == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = a9
	ah = A
	goto h
u:
	af = z
	goto v
i:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bl != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = as + l3
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(F) < uint32(at) {
		goto x
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = as
	aw = bm
y:
	if l3 == 0 {
		goto z
	}
	base.MemoryCopy(m, aw+av, l2, l3)
z:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp + l3
d:
	H = -1
	d = l1
	ax = 4
A:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = 255
	j = 2
	br = *(*int32)(unsafe.Add(a, uint32((bq^H)&q<<(uint(j)%32))+uint32(_consts[160])))
	r = 8
	ay = br ^ int32(uint32(H)>>(uint(r)%32))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	bt = *(*int32)(unsafe.Add(a, uint32((bs^ay)&q<<(uint(j)%32))+uint32(_consts[160])))
	az = int32(uint32(ay)>>(uint(r)%32)) ^ bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	bv = *(*int32)(unsafe.Add(a, uint32((bu^az)&q<<(uint(j)%32))+uint32(_consts[160])))
	aA = int32(uint32(az)>>(uint(r)%32)) ^ bv
	aB = 3
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+aB))))
	bx = *(*int32)(unsafe.Add(a, uint32((bw^aA)&q<<(uint(j)%32))+uint32(_consts[160])))
	I = int32(uint32(aA)>>(uint(r)%32)) ^ bx
	aC = d + 4
	s = ax + -4
	if uint32(aB) < uint32(s) {
		H = I
		d = aC
		ax = s
		goto A
	}
	if s == 0 {
		aG = I
		goto B
	}
	J = I
	K = aC
	aD = s
C:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bz = *(*int32)(unsafe.Add(a, uint32((by^J)&255<<2)+uint32(_consts[160])))
	aE = bz ^ int32(uint32(J)>>8)
	aF = aD + -1
	if aF != 0 {
		J = aE
		K = K + 1
		aD = aF
		goto C
	}
	aG = aE
B:
	aH = aG ^ -1 ^ -1
	if uint32(l3) < 4 {
		O = aH
		aP = l2
		P = l3
		goto D
	}
	L = aH
	e = l2
	aI = l3
E:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	t = 255
	k = 2
	bB = *(*int32)(unsafe.Add(a, uint32((bA^L)&t<<(uint(k)%32))+uint32(_consts[160])))
	u = 8
	aJ = bB ^ int32(uint32(L)>>(uint(u)%32))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	bD = *(*int32)(unsafe.Add(a, uint32((bC^aJ)&t<<(uint(k)%32))+uint32(_consts[160])))
	aK = int32(uint32(aJ)>>(uint(u)%32)) ^ bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e+k))))
	bF = *(*int32)(unsafe.Add(a, uint32((bE^aK)&t<<(uint(k)%32))+uint32(_consts[160])))
	aL = int32(uint32(aK)>>(uint(u)%32)) ^ bF
	aM = 3
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e+aM))))
	bH = *(*int32)(unsafe.Add(a, uint32((bG^aL)&t<<(uint(k)%32))+uint32(_consts[160])))
	aN = int32(uint32(aL)>>(uint(u)%32)) ^ bH
	aO = e + 4
	N = aI + -4
	if uint32(aM) < uint32(N) {
		L = aN
		e = aO
		aI = N
		goto E
	}
	O = aN
	aP = aO
	P = N
D:
	if P == 0 {
		aT = O
		goto F
	}
	Q = O
	R = aP
	aQ = P
G:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bJ = *(*int32)(unsafe.Add(a, uint32((bI^Q)&255<<2)+uint32(_consts[160])))
	aR = bJ ^ int32(uint32(Q)>>8)
	aS = aQ + -1
	if aS != 0 {
		Q = aR
		R = R + 1
		aQ = aS
		goto G
	}
	aT = aR
F:
	S = aT ^ -1
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	goto d
x:
	if F != 0 {
		goto I
	}
	au = 65536
J:
	i = au
K:
	if uint32(i) < uint32(at) {
		i = i << 1
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = Fn89(m, bn, i)
	a = m.M
	if G == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = bo
	aw = G
	goto y
I:
	au = F
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	goto c
n:
	if U != 0 {
		goto M
	}
	aX = 65536
N:
	l = aX
O:
	if uint32(l) < uint32(aW) {
		l = l << 1
		goto O
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = Fn89(m, bM, l)
	a = m.M
	if V == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = bN
	aZ = V
	goto o
M:
	aX = U
	goto N
}
func Fn25521(m *base.Module) {
	a := m.M
	var s, h, b, d, e, i, j, f, k, l, t, n, g, o, p, c int32
	var q, r int32
	_, _ = s, t
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[161]))
	b = *(*int32)(unsafe.Add(a, _consts[162]))
	if b < 2 {
		l = h
	} else {
		d = h
		e = 86959476
		i = b + -1
		for {
			j = *(*int32)(unsafe.Add(a, uint32(e)))
			if uint32(j) < uint32(d) {
				f = j
			} else {
				f = d
			}
			k = i + -1
			if k != 0 {
				d = f
				e = e + 4
				i = k
				continue
			}
			break
			break
		}
		l = f
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = l + -4096
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	if b < 1 {
		r = n
	} else {
		g = 86959472
		o = b
		p = n
		for {
			c = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
			q = o + -1
			if q != 0 {
				g = g + 4
				o = q
				p = c
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, _consts[163])) = c
		r = c
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = r
	return
}
func Fn25570(m *base.Module) {
	var a int32
	Fn25571(m)
	a = m.ExcPending
	if a != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25601(m *base.Module) {
	a := m.M
	var v, i, j, k, e, w, c, x, l, f, b, y, g, d, n, z int32
	var h, A, o, p, B, q, r, s, t int32
	var u int64
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[165]))
	j = i << 2
	k = 4
	e = Fn84(m, j+20, k)
	a = m.M
	if e == v {
		w = 0
		*(*int32)(unsafe.Add(a, _consts[159])) = 48
		c = w
	} else {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(j+k)<<5 | 4
		c = e + 16
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	x = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = c
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	if l == x {
	} else {
		f = c + 4
		b = l
		for {
			y = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if y < 1 {
				q = f
			} else {
				g = f
				d = b + 12
				n = 0
				for {
					z = *(*int32)(unsafe.Add(a, uint32(d)))
					h = z << 2
					if h == 0 {
					} else {
						A = *(*int32)(unsafe.Add(a, uint32(d+-4)))
						base.MemoryCopy(m, g, A, h)
					}
					o = g + h
					p = n + 1
					B = *(*int32)(unsafe.Add(a, uint32(b)+4))
					if p < B {
						g = o
						d = d + 8
						n = p
						continue
					}
					break
					break
				}
				q = o
			}
			r = *(*int32)(unsafe.Add(a, uint32(b)))
			if b == 0 {
			} else {
				u = *(*int64)(unsafe.Add(a, uint32(b+-8)))
				s = base.I32_wrap_i64(u)
				t = int32(1) << (uint(s) % 32)
				Fn86(m, b-t, int32(int64(t)+int64(base.I32_wrap_i64(int64(uint64(u)>>5)))), s)
				a = m.M
			}
			if r != 0 {
				f = q
				b = r
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25606(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, c, u, i, j, k, l, v, n, o, b, p, d, q int32
	var r, w, x, s, e, t int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1 <= f {
		g = f
		h = 0
		c = l0 + 4
		for {
			u = *(*int32)(unsafe.Add(a, uint32(c)))
			i = h + base.B2i32(u != 0)
			j = g + -1
			if j != 0 {
				g = j
				h = i
				c = c + 8
				continue
			}
			break
			break
		}
		k = i
	} else {
		k = 0
	}
	l = Fn25608(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		return 0
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n < 1 {
	} else {
		o = 0
		b = o
		p = o
		d = l0 + 4
		q = n
		for {
			r = *(*int32)(unsafe.Add(a, uint32(d)))
			if r == 0 {
				s = b
				e = q
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(r)))
				*(*int32)(unsafe.Add(a, uint32((l+15)&-4+b<<2))) = w
				x = *(*int32)(unsafe.Add(a, uint32(l0)))
				s = b + 1
				e = x
			}
			t = p + 1
			if t < e {
				b = s
				p = t
				d = d + 8
				q = e
				continue
			}
			break
			break
		}
	}
	return l
}
