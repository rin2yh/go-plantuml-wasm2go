package p149

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p148"
	"math"
	"unsafe"
)

func Fn267(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, c, j, k, d, l, n, o, p, q, r int32
	var s, t, u int32
	_, _ = o, q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 812706596651011
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189225
	d = Fn1572(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189226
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189227
	o = Fn1586(m, d, 61)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189228
	q = Fn1572(m, d, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 189229
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn275(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, c, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_, _ = g, q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 390365282566147
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90890
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90891
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90892
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	q = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90895
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn311(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, c, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_, _ = g, q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 447355203616771
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104159
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104160
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104161
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104163
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	q = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104164
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn318(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, c, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_, _ = g, q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 390309447991299
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90877
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90878
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90879
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90881
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	q = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90882
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn335(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, c, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_, _ = g, q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 447277894205443
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104141
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104142
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104143
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104145
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	q = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104146
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn510(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, n, o, p, g, c, q, h, r, s int32
	var t, u, v, d, w int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111240
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = f | 1
	Fn503(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111241
	n = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if n&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111242
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	c = Fn555(m, l0, g, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111243
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	if c == h {
		d = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-5353) < 2 {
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, b, g, h, i, j, k, l, d, n, o, p, q, r, e int32
	var s, t, u int32
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 518501336875012
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if l3 == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-5335) < 2 {
		d = l3
		goto a
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120724
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l4 == 0 {
		e = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-5335) < 2 {
		e = l4
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120725
	s = Fn560(m, b, d, e, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return s
	}
b:
	return 0
}
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, b, g, h, i, j, k, l, d, n, o, p, q, r, e int32
	var s, t, u int32
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 518561466417156
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if l3 == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-5335) < 2 {
		d = l3
		goto a
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120738
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l4 == 0 {
		e = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-5335) < 2 {
		e = l4
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120739
	s = Fn561(m, b, d, e, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return s
	}
b:
	return 0
}
func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, b, g, h, i, j, k, l, d, n, o, p, q, r, e int32
	var s, t, u int32
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 511380281098244
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if l3 == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-5331) < 2 {
		d = l3
		goto a
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119066
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l4 == 0 {
		e = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-5331) < 2 {
		e = l4
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119067
	s = Fn585(m, b, d, e, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return s
	}
b:
	return 0
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, g, o, p, d, q, h, r, i, c, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, f, E int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119522
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	o = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119523
	d = Fn22911(m, 82562624)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = 0
	r = m.G0
	i = 32
	c = r - i
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 518170624393216
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 16
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 518174919360512
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	Fn24775(m, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(d-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = c + i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119525
	Fn1545(m, d, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119526
	e = Fn24989(m, l0, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119527
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		f = j
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-5417) < 2 {
		f = e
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return f
a:
	return 0
}
func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, h, b, i, j, k, f, l, n, d, o, p, g, q, r, e int32
	var s, t, u int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 518286588510212
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l3 == c {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if base.B2i32(uint32(f+-5119) < 378)&base.B2i32(uint32(f+-5327) < 4294967220) != 0 {
		d = l3
		goto a
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = l
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120674
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l4 == 0 {
		e = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(g+-5119) < 378)&base.B2i32(uint32(g+-5327) < 4294967220) != 0 {
		e = l4
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120675
	s = Fn630(m, b, d, e, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return s
	}
b:
	return 0
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, h, b, i, j, k, f, l, n, d, o, p, g, q, r, e int32
	var s, t, u int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 518346718052356
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l3 == c {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if base.B2i32(uint32(f+-5119) < 378)&base.B2i32(uint32(f+-5327) < 4294967220) != 0 {
		d = l3
		goto a
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = l
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120688
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l4 == 0 {
		e = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(g+-5119) < 378)&base.B2i32(uint32(g+-5327) < 4294967220) != 0 {
		e = l4
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120689
	s = Fn631(m, b, d, e, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return s
	}
b:
	return 0
}
func Fn759(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, j, k, l, c, d, n, o, p, e, f, q, r int32
	var s int32
	_ = o
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146173
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if j&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146174
	if l0 != 0 {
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
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146175
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn24860(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = Fn760(m, d, 0, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146177
	e = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn24860(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146178
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn761(m, f, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
}
func Fn945(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, e, l, n, d, o, p, q, c, r, s, t int32
	var f, u, g, v, w, x int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119388
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if l&e != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119389
	d = Fn543(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119390
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if p&1 != 0 {
		goto d
	}
	Fn25009(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119391
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119393
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-5347) < 2 {
		g = c
		goto e
	}
	f = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	w = *(*int32)(unsafe.Add(a, uint32(g)+84))
	m.G0 = b + 32
	return w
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
func Fn1037(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, f, o, p, q, r, g, d, s, t, u, c int32
	var v, w, h, e, x, y, z, i, A int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 116719
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	o = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if o&f != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116720
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = Fn24961(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = l0
		goto c
	}
	g = l0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116721
	d = Fn24961(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116720
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = Fn24961(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		g = d
		goto d
	}
	c = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116722
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	v = Fn24959(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		i = c
		goto e
	}
	h = c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116723
	e = Fn24959(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116722
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	y = Fn24959(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		h = e
		goto f
	}
	i = e
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return i
a:
	return 0
}
func Fn1200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 152562
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if h&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152563
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152564
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152565
	if l1 < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= l1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152566
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1186(m, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + -1
		m.G0 = b + 32
		return
	}
a:
	return
c:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
}
func Fn1243(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, r int32
	var d, e, f, g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 153858
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153859
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn1247(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if l&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153861
	if c == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	e = *(*float64)(unsafe.Add(a, uint32(c)+24))
	f = base.F64_add(base.F64_mul(d, d), base.F64_mul(e, e))
	if base.F64_gt(f, float64(1e-06)) == 0 {
		goto d
	}
	g = base.F64_sqrt(f)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_div(e, g)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_div(d, g)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153862
	o = Fn1247(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return o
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
func Fn1867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, e, d, o, p, q, r int32
	var s, t, u, v, w int32
	_, _, _ = f, k, p
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1663
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82580808)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1571(m, c, 20)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1665
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12734578032640
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1+-2) < 35 {
		goto b
	}
	e = 10
c:
	d = Fn1627(m, c, n, l0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1667
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+68))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 48
		return u
	}
a:
	return 0
b:
	e = l1
	goto c
}
func Fn1920(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, e, f, g, h, i, j, q, c, k, r, l, s int32
	var d, t, u, v int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	if e != 0 {
		d = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	if f != 0 {
		h = f
		goto c
	}
	g = 82592232
	*(*int32)(unsafe.Add(a, _consts[13])) = g
	h = g
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13213
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == i {
		c = i
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	c = q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13214
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn23090(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13215
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = Fn23091(m, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = l
	d = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = Fn1918(m, d, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
}
func Fn1954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, f, p, q, r, d, c, s, g, t, u, v int32
	var w, h, x, i, j, y, e, z, A int32
	var B int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32006
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	p = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if p&f != 0 {
		goto c
	}
	Fn22893(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32008
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == r {
		goto d
	}
	c = Fn3383(m, d, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32009
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	if c == g {
		e = g
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-273) < 2 {
		i = c
		goto e
	}
	h = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == 0 {
		e = t
		goto b
	}
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32010
	j = Fn22911(m, 83514536)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = B
	e = j
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return e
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
func Fn1987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, o, h, p, q, e, r, i, d, s, t int32
	var f, g float64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == l1 {
		d = c
		goto b
	}
	if l1 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = n + o<<3
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if p&-2 != 750 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21474
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q&-2 != 750 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21475
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = l1
e:
	g = *(*float64)(unsafe.Add(a, uint32(i)+8))
	if base.F64_ne(f, f) != 0 {
		goto f
	}
	if base.I64_reinterpret_f64(f) != base.I64_reinterpret_f64(g) {
		goto a
	}
	d = c
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return d
g:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = 0
	goto b
d:
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21475
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto g
	}
	i = e
	goto e
c:
	return 0
f:
	if base.F64_ne(g, g) != 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn2025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, o, h, p, q, e, r, i, d, s, t int32
	var f, g float32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == l1 {
		d = c
		goto b
	}
	if l1 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = n + o<<3
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if p&-2 != 744 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18004
	f = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q&-2 != 744 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = l1
e:
	g = *(*float32)(unsafe.Add(a, uint32(i)+8))
	if base.F32_ne(f, f) != 0 {
		goto f
	}
	if base.I32_reinterpret_f32(f) != base.I32_reinterpret_f32(g) {
		goto a
	}
	d = c
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return d
g:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = 0
	goto b
d:
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto g
	}
	i = e
	goto e
c:
	return 0
f:
	if base.F32_ne(g, g) != 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn2031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, e, s, f, g, h, t, u int32
	var c, d, i, j, k float32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18056
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18057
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
b:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 != 744 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18057
	f = l1
e:
	c = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*float32)(unsafe.Add(a, uint32(f)+8))
	g = base.F32_gt(c, d) - base.F32_gt(d, c)
	if g != 0 {
		h = g
		goto f
	}
	i = float32(1)
	j = base.F32_div(i, c)
	k = base.F32_div(i, d)
	h = base.F32_eq(d, d) - base.F32_eq(c, c) + base.F32_gt(j, k) - base.F32_gt(k, j)
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return h
d:
	e = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18057
	if e == 0 {
		goto c
	}
	f = e
	goto e
a:
	return 0
}
func Fn2050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, d, o, p, q, r int32
	var s int32
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1674
	h = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == h {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = Fn2051(m, l0, i, j, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 48
	return k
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1670
	d = Fn22911(m, 82585872)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn1605(m, d, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1672
	Fn22925(m, d)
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
func Fn2153(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, d, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7603
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7604
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = Fn2054(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7605
	z = Fn3430(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return z
	}
a:
	return 0
}
func Fn2311(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, B, b, r, s, c, t, e, C, u, D, E, F, d, v, f int32
	var g, h, i, j, k, l, n, o, p, w, x, y, G, z, A, H int32
	var I int32
	q = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == q {
		z = r
		A = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33859
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33860
	e = t + -1
	if e < 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= e {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+e<<2)))
	if -1 < s {
		d = u
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33861
	D = Fn2362(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = u - base.B2i32(D == F+-1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33862
	if d != 0 {
		goto f
	}
	y = 32
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = G
	A = t<<5 - y
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return A
b:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
f:
	v = 16
	f = int32(uint32(d) >> (uint(v) % 32))
	if f != 0 {
		goto h
	}
	g = 0
i:
	if f != 0 {
		goto j
	}
	h = d
k:
	i = int32(uint32(h) >> 8)
	if i != 0 {
		goto l
	}
	j = g
m:
	if i != 0 {
		goto n
	}
	k = h
o:
	l = int32(uint32(k) >> 4)
	if l != 0 {
		goto p
	}
	n = j
q:
	if l != 0 {
		goto r
	}
	o = k
s:
	p = int32(uint32(o) >> 2)
	if p != 0 {
		goto t
	}
	w = n
u:
	if p != 0 {
		goto v
	}
	x = o
w:
	y = 31 - (w | base.B2i32(1 < uint32(x)))
	goto g
h:
	g = v
	goto i
j:
	h = f
	goto k
l:
	j = g | 8
	goto m
n:
	k = i
	goto o
p:
	n = j | 4
	goto q
r:
	o = l
	goto s
t:
	w = n | 2
	goto u
v:
	x = p
	goto w
}
func Fn2312(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, h, b, d, c, i, j, e, k, l, n, o int32
	var p, q, r, f, s int64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i < 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33877
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33878
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= 1 {
		goto a
	}
	e = (c + 15) & -4
	p = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33879
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k <= 0 {
		goto a
	}
	q = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	f = p<<32 | q
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	s = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	m.G0 = b + 32
	return f * s
a:
	Fn22930(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33880
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33881
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= 0 {
		goto a
	}
	r = int64(*(*uint32)(unsafe.Add(a, uint32((c+15)&-4))))
	f = r
	goto e
c:
	return 0
}
func Fn2444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, b, j, f, g, k, l, n, d, o, p, q, r, s, h int32
	var t, u, c, v, w int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == e {
		c = e
		goto b
	}
	if l0 != l1 {
		goto c
	}
	c = 1
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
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
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34293
	g = Fn1944(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34295
	l = Fn1944(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != l {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34297
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34298
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-2547) {
		h = l1
		goto e
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
e:
	t = Fn2445(m, d, l0, h)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = t
		goto b
	}
a:
	return 0
}
func Fn2648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, e, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99980
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82590736)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99981
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99982
	d = Fn22911(m, 82618760)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99983
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99985
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l0 == 0 {
		goto b
	}
	e = Fn2823(m, l0, l1, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99987
	if e == 0 {
		goto b
	}
	n = Fn1573(m, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn2656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, b, h, d, i, c, j, f, k, l, n, o, p int32
	_ = n
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160452
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160453
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = Fn3689(m, l1, 9)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160454
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160455
	if d < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= d {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160456
	if l2 != 0 {
		goto d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160457
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = Fn1723(m, l2, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn2673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, b, h, d, i, c, j, f, k, l, n, o, p int32
	_ = n
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160417
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160418
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = Fn3689(m, l1, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160419
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160420
	if d < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= d {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160421
	if l2 != 0 {
		goto d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160422
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = Fn1723(m, l2, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn2684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, f, g, l, n, o, p, q, r, d, s, h int32
	var t, u, c, v, w int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == l1 {
		c = e
		goto b
	}
	f = 0
	if l1 == f {
		c = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160532
	g = Fn1944(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160533
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	n = Fn1944(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != n {
		c = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160534
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 != 6180 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160535
	h = l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = base.B2i32(t == u)
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
e:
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
	d = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160535
	if d == 0 {
		goto e
	}
	h = d
	goto d
}
func Fn2705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, f, g, l, n, o, p, q, r, s, t, d int32
	var u, v, h, w, x, c, y int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == l1 {
		c = e
		goto a
	}
	f = 0
	if l1 == f {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160465
	g = Fn1944(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	n = Fn1944(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if g != n {
		c = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160467
	p = Fn2699(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160468
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967294 <= uint32(t+-6159) {
		h = l1
		goto c
	}
	d = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160469
	if d != 0 {
		h = d
		goto c
	}
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
b:
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = base.B2i32(w == x)
	goto a
}
func Fn2707(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, r, s int32
	var d, t, u, v, w, x, y, z, A, B, C int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160470
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160472
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn2701(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn2054(m, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160473
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = Fn2054(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160474
	A = Fn3430(m, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return A
	}
a:
	return 0
}
func Fn2731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, f, g, l, n, o, p, q, r, d, s, h int32
	var t, u, c, v, w int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == l1 {
		c = e
		goto b
	}
	f = 0
	if l1 == f {
		c = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160510
	g = Fn1944(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	n = Fn1944(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != n {
		c = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160512
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 != 6178 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160513
	h = l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = base.B2i32(t == u)
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
e:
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
	d = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160513
	if d == 0 {
		goto e
	}
	h = d
	goto d
}
func Fn2811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, p, e, q, r int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 20928
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82590736)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20929
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20930
	d = Fn22911(m, 82618760)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20932
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	e = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20934
	if e != 0 {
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
	s = Fn1573(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn3025(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, d, e, i, j, k, l, n, o, p, q, r, c int32
	var s, t, u, v, w int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50445
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = e | 1
	Fn3021(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50446
	j = Fn1944(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn25522(m, 82627008)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if j == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50447
	o = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn25522(m, 82627264)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if o == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50448
	c = Fn22911(m, 82582192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50449
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn1874(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50450
	Fn22925(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
}
func Fn3108(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, e, f, j, k, l, n, o, c, p, q, d, r int32
	var s, t, u int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 51419
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	if f&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = f | 1
	Fn3125(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51420
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0
	c = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51421
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = 0
		r = *(*int32)(unsafe.Add(a, _consts[9]))
		s = *(*int32)(unsafe.Add(a, _consts[10]))
		t = base.I32_div_s(l0-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn3138(m *base.Module) {
	a := m.M
	var f, g, b, h, e, i, c, j, d, k, l, n, o, p, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56173
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = e | 1
	Fn3138(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56174
	c = Fn22911(m, 82638504)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56175
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82645600)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3393(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[9]))
		p = *(*int32)(unsafe.Add(a, _consts[10]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, _consts[21])) = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		*(*int32)(unsafe.Add(a, _consts[22])) = c
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn3140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, c, n, o, p, q, d, r int32
	var s, t, u int32
	_, _, _ = e, i, s
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 51572
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[23]))
	i = Fn4162(m, l1, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	if l1 == k {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51573
	c = Fn22911(m, 82573472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51574
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn1605(m, c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51575
	Fn22925(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51576
	d = Fn22911(m, 82633824)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51577
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = Fn3113(m, l0, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return l0
}
func Fn3243(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var g, h, b, i, j, e, k, l, n, o, p, c, q, d, r, s int32
	var t int32
	var u, v, f int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == g {
		goto c
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56204
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56205
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+140))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56207
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	u = Fn2896(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = u
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56209
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	v = Fn3057(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = v
		goto d
	}
b:
	return 0
}
func Fn3244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, d, k, l, n, o, p, q, r, s int32
	var t, c, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[27]))
	if l1 == h {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	if l1 == i {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	if l1 != j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56211
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	k = Fn3059(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	c = k
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = t
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = s
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56212
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56213
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto a
	}
c:
	return 0
}
func Fn3308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, p, q, r, e int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56105
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, _consts[30]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = c | 1
	Fn2850(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56106
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56107
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+136))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn3293(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = 1
		goto e
	}
d:
	e = 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return e
a:
	return 0
c:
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
func Fn3315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, p, q, r, e int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56118
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, _consts[30]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = c | 1
	Fn2850(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56119
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56120
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+136))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56121
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn3293(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = 1
		goto e
	}
d:
	e = 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return e
a:
	return 0
c:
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
func Fn3322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, p, q, r, e int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56148
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, _consts[30]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = c | 1
	Fn2850(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56149
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56150
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+136))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56151
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn3293(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = 1
		goto e
	}
d:
	e = 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return e
a:
	return 0
c:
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
func Fn3456(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, c, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_, _ = g, q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 350160093708291
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81529
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81530
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81531
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81533
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	q = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 81534
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn3464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, o, b, f, d, p, g, h, c, q, i, r, s, j, k, t int32
	var l, n, u, v int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 11673721110530
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2719
	if l2 < 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p <= l2 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+l2<<2)))
	if h == g {
		l = f
		n = g
		goto e
	}
	c = h
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q != l3 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2720
	r = Fn3919(m, l1, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	k = c
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = t
	n = k
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return n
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
h:
	k = 0
	goto g
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j != 0 {
		c = j
		goto f
	}
	goto h
a:
	return 0
}
func Fn3497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, j, k, l, c, n, d, e, o, p, q, r, s int32
	var t, u, v, w, f, x, y int32
	_, _ = g, r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3398
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+148))
	c = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l2 - l1
	if d < 1 {
		goto b
	}
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3399
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3400
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+104))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3401
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+112))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		goto c
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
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
func Fn3522(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, d, i, j, k, l, c, n, o, p, e, q, r int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 173246095818753
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+112))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40339
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + -1
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 65949222830081
	if e != o {
		q = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + -1
		m.G0 = b + 48
		return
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
	return
}
func Fn3528(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, d, k, l, n, o, p, q, e, r int32
	var s, t, u int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 58634
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn3529(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58636
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, c)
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58637
	e = Fn22911(m, 82670264)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58638
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58639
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
func Fn3531(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, d, k, l, n, o, p, q, e, r int32
	var s, t, u int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 58647
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn3529(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = j + -1
	if c < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58649
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, c)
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58650
	e = Fn22911(m, 82670264)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58651
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58652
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
func Fn3638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, f, e, g, c, n, o, p, h, q, r int32
	var s int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 798
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = Fn22907(m, 82491528, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 799
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 800
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 < f {
		goto d
	}
	e = f
e:
	if e < 1 {
		goto f
	}
	g = 12
	c = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 801
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n <= c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 802
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o <= c {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g+c))))
	*(*uint8)(unsafe.Add(a, uint32(d+g+c))) = uint8(p)
	h = c + 1
	if e != h {
		c = h
		goto g
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return d
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
d:
	e = l1
	goto e
}
func Fn3644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, b, g, c, d, e, n, h, o, i, f, p, q, r int32
	var s, t int32
	j = l1
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 847
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == k {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < 0 {
		goto c
	}
	if c == 0 {
		i = g
		goto d
	}
	d = (l0 + 13) & -2
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 848
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n <= e {
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	h = e + 1
	if c != h {
		d = d + 2
		e = h
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = o
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return
f:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 849
	f = Fn22911(m, 82573472)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 850
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 851
	Fn22925(m, f)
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
func Fn4004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, v, b, w, c, x, d, y, e, f, p, q, g, r, z, h int32
	var i, s, t, j, k, l, A, B, n, C, D, E, F, G, u, H int32
	var I int32
	_, _ = y, z
	o = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if l1 == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12964
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 55821689946113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < c {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	d = c<<2 + x
	if d != 0 {
		goto e
	}
d:
	if c != 0 {
		k = c
		goto a
	}
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[34]))
	f = e & 2147483647
	if f != 0 {
		goto f
	}
	p = e | 2
g:
	*(*int32)(unsafe.Add(a, _consts[34])) = p
	q = 1
	if uint32(q) < uint32(f) {
		goto h
	}
	g = q
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
	l = g
j:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12965
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == A {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12966
	D = Fn4005(m, l0, l1, (C+-1)&l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	u = D
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 48
	return u
k:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12967
	F = Fn4006(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	u = F
	goto l
a:
	l = k
	goto j
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r != 0 {
		k = r
		goto a
	}
	z = 0
	h = *(*int32)(unsafe.Add(a, _consts[34]))
	i = h & 2147483647
	if i != 0 {
		goto m
	}
	s = h | 2
n:
	*(*int32)(unsafe.Add(a, _consts[34])) = s
	t = 1
	if uint32(t) < uint32(i) {
		goto o
	}
	j = t
p:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	k = j
	goto a
f:
	p = e + 1
	goto g
h:
	g = f
	goto i
m:
	s = h + 1
	goto n
o:
	j = i
	goto p
b:
	return 0
}
func Fn4289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, l, n, o, c, p, q, r, e int32
	var s, t, u, v, w, x, y, z, A int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 144822002253826
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = Fn4290(m, l0, d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33720
	c = Fn4288(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33721
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33722
	r = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33723
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A + 1
	m.G0 = b + 32
	return e
}
func Fn4868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, c, e, i, j, k, l, n, o, p, q, r, s int32
	var f, t, u int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38924
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l3 == d {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	e = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if l1 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38926
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+116))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = l
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return f
a:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38928
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+184))
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l1, e, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = r
		goto d
	}
b:
	return 0
}
func Fn4880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, b, e, c, d, f, o, g, p, q, r, s, t, u, v int32
	var h, i, w, j, k, x int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l2 <= l1 {
		j = e
		k = -1
		goto c
	}
	c = l1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14919
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14921
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 3
	p = *(*int32)(unsafe.Add(a, uint32(f+o<<(uint(g)%32))+100))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14922
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(f+q<<(uint(g)%32))+104))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l3, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	i = c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = w
	k = i
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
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
g:
	i = -1
	goto f
e:
	h = c + 1
	if l2 != h {
		c = h
		goto d
	}
	goto g
a:
	return 0
}
func Fn4913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, n, o, p, e, q, r int32
	var s, t, u int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4041
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l3 == d {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4042
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	i = Fn4914(m, l3, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4043
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn4915(m, l3, k, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4045
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+116))
	e = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if -1 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4046
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn4915(m, l3, r, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return e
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
}
func Fn5014(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, b, k, c, l, n, o, g, p, h, e, q, r, i, f int32
	var s, t int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15187004358658
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == d {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	g = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3538
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn5005(m, e, h, q, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3539
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != i {
		*(*int32)(unsafe.Add(a, uint32(f)+48)) = -1
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return l0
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
}
func Fn5445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, g, b, h, f, c, i, j, d, k, l, n, o int32
	var p int64
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137949
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == e {
		goto c
	}
	if l3|l2 < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f < l2 {
		goto b
	}
	if f-l2 < l3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137951
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	Fn119(m, c, l1, l2, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p + base.I64_extend_i32_u(l3)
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137952
	d = Fn22911(m, 82572448)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137953
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137954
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
	return
}
func Fn5501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var g, h, b, i, e, f, j, c, k, l, n, o, p, q, d, r int32
	var s, t, u, v, w int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104789
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[35]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = f | 1
	Fn5504(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104790
	c = Fn4163(m, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104792
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		d = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-4975) < 2 {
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
	Fn5505(m, l0, l1, l2, d, l4, l5, l7)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		u = *(*int32)(unsafe.Add(a, _consts[10]))
		v = base.I32_div_s(l0-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l6
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5649(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, b, A, e, B, C, c, d, D, f, E, g, h, p, q int32
	var i, r, F, j, k, s, t, l, n, u, v, G, w, o, H, x int32
	var I, J int32
	_, _ = E, F
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52458730553345
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == y {
		goto a
	}
	B = Fn1741(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12216
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 < d {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	f = d<<2 + D
	if f != 0 {
		goto e
	}
d:
	if d != 0 {
		n = d
		goto b
	}
	E = 0
	g = *(*int32)(unsafe.Add(a, _consts[34]))
	h = g & 2147483647
	if h != 0 {
		goto f
	}
	p = g | 2
g:
	*(*int32)(unsafe.Add(a, _consts[34])) = p
	q = 1
	if uint32(q) < uint32(h) {
		goto h
	}
	i = q
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	u = i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12217
	v = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == v {
		x = v
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 12230
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if o == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+12))
	x = H
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 48
	return u + B + x
a:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
b:
	u = n
	goto j
e:
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if r != 0 {
		n = r
		goto b
	}
	F = 0
	j = *(*int32)(unsafe.Add(a, _consts[34]))
	k = j & 2147483647
	if k != 0 {
		goto l
	}
	s = j | 2
m:
	*(*int32)(unsafe.Add(a, _consts[34])) = s
	t = 1
	if uint32(t) < uint32(k) {
		goto n
	}
	l = t
o:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	n = l
	goto b
f:
	p = g + 1
	goto g
h:
	i = h
	goto i
l:
	s = j + 1
	goto m
n:
	l = k
	goto o
}
func Fn5798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, d, j, k, l, n, c, o, p, q, r, e int32
	var s, t, u, v, w int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 450082507849729
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if j&1 != 0 {
		goto c
	}
	Fn5900(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	if d != l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[38]))
	if l1 != n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104795
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+112))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn5919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, b, e, d, c, n, f, g, h, o, p, q, r, s, t int32
	var u, v, w, i, x int32
	var j int64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 452522049273860
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l1 == k {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if d == 0 {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105362
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	c = Fn22911(m, 82760424)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105363
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	i = w
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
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
func Fn6017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, d, n, o, p, q, r, s int32
	var t, e, u, v int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68108
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68110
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
b:
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-1453) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68110
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	d = l1
e:
	n = Fn5533(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if n != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68111
	p = *(*int32)(unsafe.Add(a, _consts[39]))
	q = Fn8458(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return e
d:
	c = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68110
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	d = c
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68112
	s = Fn8460(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto g
}
func Fn6236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, k, e, f, l, n, o, c, p, g, h, i, q, r int32
	var s, t int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 158029
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158030
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+112))
	c = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158031
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158032
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	q = Fn6199(m, l0, l1, c, h, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return q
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
func Fn6320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, k, e, f, l, n, o, c, p, g, h, i, q, r int32
	var s, t int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 158012
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158013
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+108))
	c = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158014
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158015
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	q = Fn6199(m, l0, l1, c, h, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return q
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
func Fn6655(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l, n, o, p int32
	var q float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 590871535812610
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == e {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137574
	q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	d = Fn13684(m, base.F64_sub(l2, q), l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	c = Fn13685(m, d, l5)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137577
	if c == 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137578
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137579
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+120))
	m.T0[l].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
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
	return
}
func Fn6765(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n, o, p, q, r float64
	_ = i
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190843
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 82797704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190844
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190845
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	n = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	r = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819660148703232
	Fn13485(m, c, base.F64_add(l1, r), q)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = n
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 48
	return c
}
func Fn6885(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, e, f, g, c, d, o, p, q, r, h, i, s, t int32
	var u, v, w, x, j, k, y int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f != 0 {
		j = e
		k = f
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188074
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188075
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if p&1 != 0 {
		goto d
	}
	Fn18312(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188077
	r = 0
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == r {
		goto b
	}
	i = Fn17680(m, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = x
	k = i
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return k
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
func Fn6957(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, e, f, g, c, d, o, p, q, r, h, i, s, t int32
	var u, v, w, x, j, k, y int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f != 0 {
		j = e
		k = f
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101896
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101897
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if p&1 != 0 {
		goto d
	}
	Fn18312(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101899
	r = 0
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == r {
		goto b
	}
	i = Fn17680(m, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = x
	k = i
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return k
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
func Fn7063(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, c, p, g, q, h, e, f, r, s, t, i int32
	var j, k, u, v, w, x, y int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 866204709289985
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == l {
		goto b
	}
	c = Fn3618(m, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201682
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q << 3
	e = *(*int32)(unsafe.Add(a, uint32(g+h)+16))
	if uint32(e+-7665) < 168 {
		goto c
	}
	if uint32(e+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(e+-5855) {
		i = c
		j = g
		k = h
		goto d
	}
c:
	f = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	i = f
	j = t
	k = s << 3
d:
	u = *(*int32)(unsafe.Add(a, uint32(j+k)+212))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn7120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, e, k, c, l, n, o, f, p, h, q, r int32
	var s, t, u int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 898880820477954
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	e = Fn7091(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209289
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209291
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = Fn6761(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209293
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	r = Fn12188(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn7121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, e, k, c, l, n, o, f, p, h, q, r int32
	var s, t, u int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 898915180216322
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	e = Fn7092(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209297
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209299
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = Fn6757(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209301
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	r = Fn12188(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn7126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, e, k, c, l, n, o, f, p, h, q, r int32
	var s, t, u int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 899821418315778
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	e = Fn7092(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209508
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = Fn6761(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209512
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	r = Fn12188(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn7127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, e, k, c, l, n, o, f, p, h, q, r int32
	var s, t, u int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 899855778054146
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	e = Fn7093(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209516
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209518
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = Fn6757(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	r = Fn12188(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn7134(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, c, p, g, q, h, e, f, r, s, t, i int32
	var j, k, u, v, w, x, y int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 867381530329089
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == l {
		goto b
	}
	c = Fn3618(m, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201956
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q << 3
	e = *(*int32)(unsafe.Add(a, uint32(g+h)+16))
	if uint32(e+-7665) < 168 {
		goto c
	}
	if uint32(e+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(e+-5855) {
		i = c
		j = g
		k = h
		goto d
	}
c:
	f = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	i = f
	j = t
	k = s << 3
d:
	u = *(*int32)(unsafe.Add(a, uint32(j+k)+212))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn7177(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, c, p, g, q, h, e, f, r, s, t, i int32
	var j, k, u, v, w, x, y int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 868957783326721
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == l {
		goto b
	}
	c = Fn3618(m, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q << 3
	e = *(*int32)(unsafe.Add(a, uint32(g+h)+16))
	if uint32(e+-7665) < 168 {
		goto c
	}
	if uint32(e+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(e+-5855) {
		i = c
		j = g
		k = h
		goto d
	}
c:
	f = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	i = f
	j = t
	k = s << 3
d:
	u = *(*int32)(unsafe.Add(a, uint32(j+k)+212))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn7295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, c, l, n, o, d, p, e, h, q, f, r, i int32
	var s, t, u, v int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 875288565121026
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203796
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = Fn7253(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	f = Fn6768(m, d, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203800
	if f == i {
		goto b
	}
	s = Fn6761(m, f)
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
func Fn7296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, c, l, n, o, d, p, e, h, q, f, r, i int32
	var s, t, u, v int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 875322924859394
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203804
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = Fn7252(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203806
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	f = Fn6768(m, d, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203808
	if f == i {
		goto b
	}
	s = Fn6757(m, f)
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
func Fn7302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, e, k, c, l, n, o, f, p, h, q, r int32
	var s, t, u int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 876108903874562
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	e = Fn7252(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203987
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = Fn6761(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	r = Fn12188(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn7303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, e, k, c, l, n, o, f, p, h, q, r int32
	var s, t, u int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 876143263612930
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	e = Fn7254(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203995
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203997
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = Fn6757(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203999
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	r = Fn12188(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn7345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, e, k, c, l, n, o, f, p, h, q, r int32
	var s, t, u int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 883406053310466
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	e = Fn7320(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205686
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205688
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = Fn6761(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	r = Fn12188(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn7346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, e, k, c, l, n, o, f, p, h, q, r int32
	var s, t, u int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 883440413048834
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	e = Fn7319(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205694
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = Fn6757(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	r = Fn12188(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn7576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, e, k, c, l, n, o, f, p, h, q, r int32
	var s, t, u int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 906925294223362
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	e = Fn7553(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211162
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+228))
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = Fn6761(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	r = Fn12188(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn7577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, g, d, e, l, c, n, o, p, f, q, h, r int32
	var s, t, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 906959653961730
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == i {
		goto b
	}
	e = Fn7555(m, d, g, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211170
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+228))
	f = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = Fn6757(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211174
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	s = Fn12188(m, e, h)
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
func Fn7814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, k, d, l, c, n, o, p, q, e, r, f int32
	var s, t, u, v int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124090
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn7819(m, l0, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124092
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = Fn3618(m, d, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124093
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124095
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
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-6017) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124095
	f = c
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn7820(m, f, s, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
d:
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124095
	if e == 0 {
		goto b
	}
	f = e
	goto e
}
func Fn7838(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, c, p, f, q, r, g, e, s int32
	var t, u, v, h, w int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 828426176954369
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+112))
	c = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192884
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = q + r
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192885
	e = Fn22911(m, 82840616)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn7802(m, e, g+f, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = e
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return h
c:
	h = c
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
a:
	return 0
}
func Fn8028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, f, n, g, o, c, h, p, q, d, r int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 165467
	e = 89445116
	l = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if l&1 == 0 {
		g = e
		goto b
	}
	c = e
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 165469
	p = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if p&1 != 0 {
		goto e
	}
	Fn18312(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 165471
	d = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto f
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
b:
	Fn18259(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = g
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 165468
	f = 89445120
	n = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if n&1 != 0 {
		c = f
		goto c
	}
	g = f
	goto b
a:
	return 0
f:
	s = Fn18232(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn8154(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, b, j, k, l, d, n, f, o, g, h, p, q, r, s int32
	var t, u, v, w, e, x int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if l0 == c {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126688
	k = Fn1709(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126690
	d = Fn1702(m, l0, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 40 {
		goto d
	}
	if d == 123 {
		goto d
	}
	if d != 91 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126692
	f = Fn1702(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126694
	if f == 40 {
		goto e
	}
	g = 93
f:
	if f == 123 {
		goto g
	}
	h = g
h:
	p = Fn1709(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn1702(m, l0, p+-1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126696
	t = Fn1709(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn1706(m, l0, 1, t+-1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 16
	return e
b:
	e = l0
	goto c
a:
	return 0
e:
	g = 41
	goto f
g:
	h = 125
	goto h
}
func Fn8414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, q, r, c, s int32
	var d, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[45]))
	if l1 == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	if l1 == i {
		goto d
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	if l1 == k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82986
	l = Fn5838(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82983
	d = Fn22911(m, 82573472)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82984
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82985
	Fn22925(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82988
	q = Fn22911(m, 82762728)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82987
	o = Fn22911(m, 82762984)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = o
		goto b
	}
a:
	return 0
}
func Fn8517(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, e, j, d, k, l, n, o, p, q, r int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103632
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82870328)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103633
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int32)(unsafe.Add(a, _consts[48]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = e | 1
	Fn8517(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103634
	d = Fn22911(m, 82661232)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103635
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = Fn25522(m, 82870584)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3810(m, d, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[9]))
		r = *(*int32)(unsafe.Add(a, _consts[10]))
		s = base.I32_div_s(c-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, _consts[49])) = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, b, i, f, g, j, c, k, l, d, n, o, p, q, r int32
	var s, t, u int32
	_ = p
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 383557759401986
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == e {
		goto b
	}
	g = Fn8664(m, b, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89305
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89306
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89307
	d = Fn1572(m, c, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89309
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[50]))
	p = Fn1572(m, d, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89310
	r = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn9349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, e, f, o, p, q, r int32
	var s int32
	var t float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 378579892305922
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+152))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88147
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	f = Fn17957(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88148
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 88150
	if f == 0 {
		goto a
	}
	p = Fn18205(m, f, base.F64_add(t, float64(10)))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return p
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
	return 0
}
func Fn9397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, b, o, f, d, p, q, g, r, s, i, t, u int32
	var c, e, j, k, l, v float64
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73817602916354
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == h {
		goto c
	}
	d = Fn13616(m, f, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto e
	}
	i = d
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return i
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17191
	g = Fn22911(m, 83101624)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto c
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = float64(0)
	if base.F64_ne(c, c) != 0 {
		k = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto b
	}
	l = e
g:
	v = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17193
	Fn13485(m, g, l, base.F64_add(v, float64(0)))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = g
	goto f
d:
	l = k
	goto g
b:
	if base.F64_ge(c, e) != 0 {
		goto h
	}
	j = e
i:
	k = j
	goto d
h:
	j = c
	goto i
}
func Fn9490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, h, i, j, e, k, l, n, o, c, p, q, r int32
	var s, t, u, v int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170458
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170459
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+184))
	e = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170460
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	c = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170462
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+148))
	m.T0[s].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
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
a:
	return
}
func Fn9684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, b, f, c, d, j, k, g, h, l int32
	var n, o, p, q, r, s, t, u float64
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 132857
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l0 == e {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		g = l1
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132858
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132859
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l2 == 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+32))
	o = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	p = *(*float64)(unsafe.Add(a, uint32(c)+16))
	q = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	t = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	u = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_add(t, u)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(s, r)
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(q, p)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(o, n)
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = d
	h = k
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return g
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
func Fn9695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o int32
	var e, f int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135140
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4626322717216342016
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135142
	d = Fn22911(m, 82922584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4621819117588971520
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135144
	l = Fn9684(m, l1, c, d)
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
func Fn9721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o int32
	var f, e int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135211
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4626322717216342016
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135213
	d = Fn22911(m, 82922584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4625478292286210048
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135215
	l = Fn9684(m, l1, c, d)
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
func Fn9785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o int32
	var e, f int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135367
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135369
	d = Fn22911(m, 82922584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4617315517961601024
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135371
	l = Fn9684(m, l1, c, d)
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
func Fn9797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n int32
	var e int64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135401
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82922584)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4626322717216342016
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4627730092099895296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135403
	d = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4626885667169763328
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135405
	k = Fn9684(m, l1, c, d)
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
func Fn9816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o int32
	var e, f int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135448
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135450
	d = Fn22911(m, 82922584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4626322717216342016
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135452
	l = Fn9684(m, l1, c, d)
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
func Fn9851(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, e, i, j, c, k, l, d, n, o, p, q, r int32
	var s, t, u, v int32
	_, _ = p, r
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135508
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn1568(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135509
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135511
	d = Fn1572(m, c, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135512
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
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
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135513
	p = Fn1586(m, d, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135514
	r = Fn2225(m, d, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135515
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
}
func Fn9855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o int32
	var f, e int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135562
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4626322717216342016
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135564
	d = Fn22911(m, 82922584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4618441417868443648
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135566
	l = Fn9684(m, l1, c, d)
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
func Fn9956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, n, o, p, q int32
	var e, f, g, h int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135696
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 82922584)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 4626322717216342016
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	f = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135698
	d = Fn22911(m, 82922584)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135700
	o = Fn9684(m, l1, c, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
}
func Fn9970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o int32
	var e, f int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135728
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4624633867356078080
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135730
	d = Fn22911(m, 82922584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4617315517961601024
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4621819117588971520
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135732
	l = Fn9684(m, l1, c, d)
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
func Fn9982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l, n, o, p int32
	var q, r, s float64
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185523
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82939024)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185524
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	r = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	s = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 185525
	Fn12995(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+32)) = s
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = r
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = q
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn10010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, n, o, p, q int32
	var e, f, g, h int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135782
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 82922584)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	f = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135784
	d = Fn22911(m, 82922584)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135786
	o = Fn9684(m, l1, c, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
}
func Fn10093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	var p, q, r float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173810
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn10089(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173811
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173812
	q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn10091(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173813
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 83101624)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173815
	Fn13485(m, e, p, base.F64_add(q, r))
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return e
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
func Fn10257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, e, o, f, p, q, r int32
	var s, t int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80281
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		c = d
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 1472 {
		c = l1
		goto c
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80282
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	e = Fn21031(m, l2, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80285
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn20805(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80287
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	q = Fn10258(m, c, f, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return q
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
}
func Fn10265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, e, o, f, p, q, r int32
	var s, t int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80259
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		c = d
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 1472 {
		c = l1
		goto c
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80260
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80261
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	e = Fn21031(m, l2, 3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80263
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn20805(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	q = Fn10258(m, c, f, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return q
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
}
func Fn10415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, d, j, k, e, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163386
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82955784)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4624633867356078080
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	e = 2048
	l = base.I32_div_s(c-k, e)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4626322717216342016
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4627448617123184640
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = base.I32_div_s(l0-o, e)
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
}
func Fn10440(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, d, n, o, p, q, h, r, i, c, g, s int32
	var t, u, e, v, w int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 766960899981313
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == j {
		goto c
	}
	d = Fn3606(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-6825) {
		i = d
		goto e
	}
	h = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	i = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178575
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	g = 1
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	if c == s {
		e = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	if c == t {
		e = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	if c == u {
		e = g
		goto b
	}
d:
	e = 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return e
c:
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
func Fn10489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, c, k, e, l, n, o, p, q, r int32
	var s, t int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58878
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58879
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+192))
	c = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58880
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58881
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = Fn12321(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58883
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+192))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return q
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
func Fn10589(m *base.Module) {
	a := m.M
	var g, h, b, i, d, j, k, l, e, n, o, p, f, q, c, r int32
	var s, t, u, v int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99898
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = Fn13438(m, 10)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99899
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = Fn12900(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99900
	e = Fn13437(m, 14)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99901
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = Fn12900(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99902
	f = Fn13437(m, 14)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = Fn12900(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99905
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	return
b:
	t = Fn12937(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = t
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
}
func Fn10645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, g, e, n, f, o, h, i, p, q, r int32
	var s int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 454935820894211
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105924
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105925
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	e = Fn12457(m, g, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105926
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = 0
	h = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if f == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105928
	i = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == 0 {
		goto a
	}
	p = Fn12500(m, e, l2, h, i, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return p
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
	return 0
}
func Fn10749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, h, b, i, j, k, c, d, l, e, g, n, o, p int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97498
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97499
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	j = Fn1709(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97501
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	d = Fn10750(m, c, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97503
	if d != 0 {
		g = d
		goto c
	}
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
	return
c:
	Fn10751(m, g, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97504
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97506
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	g = e
	goto c
}
func Fn10752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, h, b, i, j, k, c, d, l, e, g, n, o, p int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97507
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97508
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	j = Fn1709(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	d = Fn10750(m, c, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97512
	if d != 0 {
		g = d
		goto c
	}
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
	return
c:
	Fn10753(m, g, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97513
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97515
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	g = e
	goto c
}
func Fn11234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, l, e, f, g, h, n, c, o, p, i, j, q, r int32
	var s, t, u int32
	d = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 783131451850756
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 182338
	h = Fn17627(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182339
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	c = Fn12457(m, h, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182340
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	i = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = Fn22911(m, 83110744)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182342
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if c == 0 {
		goto b
	}
	r = Fn12499(m, c, e, i, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
}
func Fn11246(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, j, d, c, k, l, n, o, p, e, q, r, s int32
	var t, u, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157039
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	t = Fn11244(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157041
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157043
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+116))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 1 <= o {
		goto c
	}
	f = float64(0)
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return base.F64_add(t, f)
a:
	return float64(0)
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157045
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = Fn11099(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = base.F64_add(u, float64(6))
	goto d
}
func Fn11265(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, j, d, c, k, l, n, o, p, e, q, r, s int32
	var t, u, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157326
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	t = Fn11262(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157328
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157330
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+116))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 1 <= o {
		goto c
	}
	f = float64(0)
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return base.F64_add(t, f)
a:
	return float64(0)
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157332
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = Fn11099(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = base.F64_add(u, float64(6))
	goto d
}
func Fn11315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, c, n, o, p, q int32
	var r float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157275
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	Fn11216(m, l0, l1, float64(0))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157276
	Fn11313(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157277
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
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+184))
	c = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = Fn11310(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157280
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn11216(m, l0, l1, r)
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
func Fn11324(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r float64
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157551
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	Fn11322(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157552
	Fn11216(m, l0, l1, float64(0))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157553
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157554
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+184))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157555
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	r = Fn11319(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn11216(m, l0, l1, r)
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
func Fn11347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, c, k, d, l, n, o, e, p, q, f, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 551452325969921
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l2 == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	c = Fn390(m, l2, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128397
	d = Fn1732(m, c, 91)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128399
	n = Fn1729(m, c, 93)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn1706(m, c, d+1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128400
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = e
d:
	r = Fn10689(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128401
	q = *(*int32)(unsafe.Add(a, _consts[59]))
	f = q
	goto d
}
func Fn11420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, c, k, d, l, n, o, e, p, q, f, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 551585469956097
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l2 == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[60]))
	c = Fn390(m, l2, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128428
	d = Fn1732(m, c, 91)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128430
	n = Fn1729(m, c, 93)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn1706(m, c, d+1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128431
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = e
d:
	r = Fn10689(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return r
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128432
	q = *(*int32)(unsafe.Add(a, _consts[59]))
	f = q
	goto d
}
func Fn11476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, e, f, o, p, q, r int32
	var s int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128507
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == d {
		c = d
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 460 {
		c = l2
		goto c
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128508
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128509
	e = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	Fn10900(m, f, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128512
	p = Fn8460(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return p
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
func Fn11655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, n, o, p, e, q, r int32
	var s, t, u, v int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127240
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l3 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if j&-2 == 3960 {
		c = l3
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127241
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto c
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127242
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	o = Fn11777(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = base.I32_div_s(l1-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127243
	t = Fn8460(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
}
func Fn11884(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, b, l, c, e, n, o, h, f, g, d, p, q, r int32
	var s int32
	i = l1
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 672690662801409
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == j {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n+-1 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = c
	d = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156626
	if d < 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(p <= d) {
		*(*uint16)(unsafe.Add(a, uint32((g+13)&-2+d<<1))) = uint16(i)
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return
	}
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156624
	Fn11887(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156625
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = f
	d = h
	goto d
a:
	return
}
func Fn12022(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, e, l, n, o, p, f, q, g, r, h, s int32
	var d, t, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 408850821808129
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95194
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if l&1 != 0 {
		goto e
	}
	Fn9366(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	if e != p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95195
	f = 89444872
	q = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if q&1 == 0 {
		h = f
		goto b
	}
	d = f
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return t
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
a:
	return 0
b:
	Fn18259(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = h
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95196
	g = 89445076
	r = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if r&1 != 0 {
		d = g
		goto c
	}
	h = g
	goto b
}
func Fn12039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, b, j, c, k, f, l, d, n, g, o, p, q, r, s int32
	var h, t, u int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41056
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41057
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn1944(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l == c {
		h = f
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41058
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn13613(m, l0, l1, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41060
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	g = Fn13484(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	h = g
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return h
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
}
func Fn12211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, c, f, d, k, g, l, h, n, o, p, q int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27436
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27437
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27438
	f = l1 + 1
	if uint32(c) <= uint32(f) {
		goto a
	}
	d = l0 + 12
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+l1))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27439
	g = l1 + 2
	if uint32(c) <= uint32(g) {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27440
	h = l1 + 3
	if !(uint32(c) <= uint32(h)) {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(d+g))))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		m.G0 = b + 32
		return o | (l<<16 | k<<24 | n<<8)
	}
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
func Fn12377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, c, n, o, p, h, q, d, r, e, s, i, j, t int32
	var u, v, f, g, w int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l1 != 0 {
		goto d
	}
	f = c
	g = 0
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return g
c:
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
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = o + p<<3
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q&-2 != 2170 {
		f = c
		g = n
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25698
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if r&-2 != 2170 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = l1
f:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25701
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == 0 {
		goto c
	}
	t = Fn12226(m, d, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = v
	g = t
	goto b
e:
	e = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	i = e
	goto f
a:
	return 0
}
func Fn12444(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, c, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_, _ = g, q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 757653705850883
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176406
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176407
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176408
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	q = Fn1572(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 176411
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn12458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, e, n, o, p, q, r, d int32
	var s, t, u, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113258
	c = Fn4163(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-4383) < 2 {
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
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(l0)+56)) = l5
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return
a:
	return
}
func Fn12498(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, e, j, d, k, l, c, n, o, p, q, r, s, t int32
	var u, f, g, v int32
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177175990894593
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 41242
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41253
	c = Fn12494(m, l0, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41255
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+68))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = r
	g = t
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 48
	return f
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
b:
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	f = u
	g = e
	goto d
a:
	return 0
}
func Fn12516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, b, i, c, j, k, e, l, n, o, d, p, q, r int32
	var s, t float64
	_ = g
	f = l1
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177508
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = Fn22911(m, 82646704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177509
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	if l3 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177511
	s = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	d = Fn13616(m, l3, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177512
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = base.F64_add(s, t)
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn12574(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, i, b, j, d, h, e, k, l, n, c, o, p, f, q, r int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 704555025170433
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164043
	e = Fn3618(m, d, h+-1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		f = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(c+-7171) < 46 {
		goto a
	}
	if uint32(c+-7223) < 4294962113 {
		goto a
	}
	if uint32(c+-2042) < 4757 {
		goto a
	}
	if uint32(c+-6801) < 262 {
		goto a
	}
	if 103 < uint32(c+-7065) {
		f = e
		goto b
	}
a:
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	f = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return f
d:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn12696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, c, d, j, k, l, n, e, o, f, p, q, r int32
	var s, t, u int32
	var v float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184182
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	v = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	d = Fn12062(m, v)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184183
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184184
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+192))
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184186
	if c == f {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+148))
	m.T0[r].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn12727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, l, n, d, c, o, p, q, e, r, s int32
	var t, g, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184945
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if k&f != 0 {
		goto c
	}
	Fn12726(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184947
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == n {
		goto b
	}
	c = Fn15345(m, d, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184948
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184949
	p = Fn15346(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		g = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184950
	e = Fn15347(m, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = Fn1709(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
}
func Fn12981(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, c float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87384
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn12982(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87385
	if l3 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87386
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+204))
	t = m.T0[k].(func(*base.Module, int32) float64)(m, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87387
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+208))
	u = m.T0[p].(func(*base.Module, int32) float64)(m, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87388
	c = float64(-1)
	Fn12982(m, l0, base.F64_add(base.F64_add(l1, t), c), base.F64_add(base.F64_add(l2, u), c))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
}
func Fn13381(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, c, k, l, n, d, o, e, p, g, q, r int32
	var s, t, u, v int32
	_, _ = h, q
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 123248381526019
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28698
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28700
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28702
	if e == g {
		goto b
	}
	q = Fn1586(m, e, 93)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 28703
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn13585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	var k, l, n, o, p, q, r, s float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41822
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l1 == d {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41823
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l2 == 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	n = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	o = Fn2114(m, k, l)
	a = m.M
	p = Fn2114(m, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41825
	q = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	r = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	s = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83101624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41826
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn13485(m, c, p, base.F64_add(q, base.F64_add(s, r)))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return c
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
func Fn13629(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, e, d, l, n, o, p, q, r, f int32
	var s, t, u, v int32
	_ = t
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 92773
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83110224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92774
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn13628(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	d = Fn4163(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-861) < 86 {
		f = d
		goto b
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92778
	if e != 0 {
		goto c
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
c:
	t = Fn3482(m, e, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
}
func Fn13783(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var g, h, b, i, e, f, j, c, k, l, n, o, p, q, d, r int32
	var s, t, u, v int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92526
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[67]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = f | 1
	Fn13784(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92527
	c = Fn4163(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92528
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		d = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-1) < 2 {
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
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
a:
	return
}
func Fn14097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, p, b, q, h, g, r, i, s, t int32
	var j, c, k, d, l, n, e, f float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 910803649691650
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	c = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	k = base.F64_mul(c, base.F64_convert_i32_s(l1))
	d = float64(0.6666666666666666)
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	i = 0
	n = base.F64_mul(c, base.F64_convert_i32_s(i-l2))
	e = base.F64_mul(c, base.F64_convert_i32_s(l3))
	f = base.F64_mul(c, base.F64_convert_i32_s(i-l4))
	Fn14094(m, g, h, base.F64_add(j, base.F64_mul(base.F64_sub(k, j), d)), base.F64_add(l, base.F64_mul(base.F64_sub(n, l), d)), base.F64_add(e, base.F64_mul(base.F64_sub(k, e), d)), base.F64_add(f, base.F64_mul(base.F64_sub(n, f), d)), e, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*float64)(unsafe.Add(a, uint32(l0)+16)) = f
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = e
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn14315(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, f, c, j, d, k, l, e, n, o, g, p int32
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 243889717903361
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 209529979535361
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d == j {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56787
	l = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 209529979535361
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if e == l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = n
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 48
	return g
a:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	g = o
	goto c
d:
	return 0
}
func Fn14354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, c, l, n, o, d, p, q, r, s int32
	var t, e, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57128
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[68]))
	if g&f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = g | 1
	Fn14234(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	if l0 == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57129
	c = Fn2179(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57131
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	n = Fn1709(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		e = l1
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57132
	d = Fn2179(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	q = Fn1702(m, d, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57135
	s = Fn1917(m, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return e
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
func Fn14355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, f, c, j, k, d, l, n, e, o, p, q, r int32
	var s, t int32
	_, _ = g, r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 100312
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 83713752)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100313
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn24747(m, c, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100314
	d = Fn22911(m, 83713752)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100315
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn24747(m, d, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100316
	e = Fn22911(m, 83713752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn24747(m, e, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100318
	r = Fn516(m, f, l1, c, d, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, f, c, j, k, d, l, n, e, o, p, q, r int32
	var s, t int32
	_, _ = g, r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 100319
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 83713752)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn24747(m, c, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100321
	d = Fn22911(m, 83713752)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn24747(m, d, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100323
	e = Fn22911(m, 83713752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100324
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn24747(m, e, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100325
	r = Fn516(m, f, l1, c, d, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, f, c, j, k, d, l, n, e, o, p, q, r int32
	var s, t int32
	_, _ = g, r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 100326
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 83713752)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100327
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn24747(m, c, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100328
	d = Fn22911(m, 83713752)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100329
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn24747(m, d, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100330
	e = Fn22911(m, 83713752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100331
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn24747(m, e, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100332
	r = Fn516(m, f, l1, c, d, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14540(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, f, d, k, c, l, n, o, p, e, q, r, s, t int32
	var u, v, g, h, w int32
	_, _ = o, r
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if k == i {
		g = f
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51295
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51297
	o = Fn1586(m, c, 60)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51298
	e = Fn1572(m, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51300
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	r = Fn1586(m, e, 62)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 51301
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = v
	h = t
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return h
c:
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
func Fn14657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, b, k, e, c, l, n, o, p, i, q, d, r, f, s int32
	var t, g, u, v int32
	_ = s
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 457126254215170
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106434
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-6041) {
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106435
	d = Fn22911(m, 83162712)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106437
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	s = Fn4068(m, f, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return g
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
func Fn14790(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, f, j, c, k, l, d, n, o, e, p, q, r int32
	var s, t, u, v int32
	_ = q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 522757649465346
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+20)))
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121716
	d = Fn1572(m, c, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121718
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[69]))
	e = Fn1572(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121720
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	q = Fn2225(m, e, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121721
	s = Fn1573(m, c)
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
func Fn14990(m *base.Module) {
	a := m.M
	var e, h, b, i, j, k, d, l, n, o, p, c, q, f, r, g int32
	var s, t, u, v, w int32
	_ = v
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 63633
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 63634
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 63635
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 63636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 83170488)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 63637
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		g = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		t = *(*int32)(unsafe.Add(a, _consts[10]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		v = 0
		*(*int32)(unsafe.Add(a, _consts[73])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15024(m *base.Module) {
	a := m.M
	var e, h, b, i, j, k, d, l, n, o, p, c, q, f, r, g int32
	var s, t, u, v, w int32
	_ = v
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 63845
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82575928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn22907(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 63846
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 63847
	c = Fn22911(m, 82755664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 63848
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 83171784)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 63849
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		g = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		t = *(*int32)(unsafe.Add(a, _consts[10]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		v = 0
		*(*int32)(unsafe.Add(a, _consts[77])) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15119(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, e, o, p, q, r int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 396056114233345
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l2 == f {
		goto b
	}
	c = Fn12971(m, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+180))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92218
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn12225(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92219
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l0 != 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[9]))
		r = *(*int32)(unsafe.Add(a, _consts[10]))
		s = base.I32_div_s(l0-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = e
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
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
func Fn15184(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, e, f, g, c, d, o, p, q, r, h, i, s, t int32
	var u, v, w, x, j, k, y int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f != 0 {
		j = e
		k = f
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99413
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99414
	p = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if p&1 != 0 {
		goto d
	}
	Fn18312(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99416
	r = 0
	h = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if d == r {
		goto b
	}
	i = Fn17680(m, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = i
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = x
	k = i
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return k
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
func Fn15399(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, f, n, o, d, p, q, g, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9684
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = Fn15400(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9685
	c = Fn22911(m, 82646704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9687
	if l0 == 0 {
		goto c
	}
	f = Fn3496(m, l0, 2, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9688
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn3617(m, c, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = c
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return g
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9689
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9690
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = d
		goto d
	}
a:
	return 0
}
func Fn15480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, d, o, p, q, r, c int32
	var s, t, u int32
	_ = l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == l2 {
		goto b
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161096
	l = Fn15481(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161097
	c = Fn22911(m, 82573472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161098
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161099
	Fn22925(m, c)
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
func Fn15569(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, o, e, f, c, g, p, q, h, i, d, r int32
	var s, t, u int32
	_, _, _ = j, p, r
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n != 0 {
		e = 1
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105615
	if l1 == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	e = base.B2i32(o != 0)
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105616
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105618
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if c == 0 {
		goto a
	}
	p = Fn3482(m, c, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105620
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == h {
		goto a
	}
	r = Fn3482(m, d, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn15707(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, e, k, l, n, o, d, p, q, r, s int32
	var t, u, c, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 682307094577153
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158863
	i = Fn21045(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 92 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158864
	e = 1
	k = Fn21045(m, l0, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 112 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158865
	n = Fn21045(m, l0, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 123 {
		c = e
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158866
	d = 0
	p = Fn21045(m, l0, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 92 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158867
	r = Fn21045(m, l0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 120 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158868
	t = Fn21045(m, l0, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = base.B2i32(t == 123)
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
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
a:
	return 0
}
func Fn15854(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var g, h, b, i, d, j, k, l, e, n, o, c, p, q, r, s int32
	var t, f, u, v int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 759710995185665
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[79]))
	k = Fn1714(m, d, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176885
	e = Fn22911(m, 83101624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13485(m, e, float64(10), float64(5))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = e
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176888
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+152))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = s
		goto d
	}
a:
	return 0
}
func Fn16967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, c, k, l, n, e, o, p, q, r, f, s int32
	var t, g, u, v int32
	var w float64
	_ = k
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 642338128920577
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149558
	c = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[80]))
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	if base.B2i32(c == l)|base.B2i32(c == n) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149559
	e = Fn16968(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149560
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = Fn16974(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149562
	if e == 0 {
		goto a
	}
	q = Fn15501(m, e, w)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = q
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return g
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149564
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	s = Fn16975(m, f, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = s
		goto d
	}
b:
	return 0
}
func Fn16983(m *base.Module, l0 int32) float64 {
	a := m.M
	var h, i, b, j, k, l, d, n, o, p, c, q, r, s, t int32
	var e, u, v, f, w, g float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149579
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = Fn16965(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149580
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn16963(m, l0, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149581
	o = Fn16965(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149582
	u = Fn16974(m, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = base.F64_add(e, u)
d:
	g = base.F64_mul(base.F64_add(e, f), float64(0.5))
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149584
	w = Fn16935(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		g = w
		goto e
	}
a:
	return float64(0)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149583
	v = Fn16964(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = v
	goto d
}
func Fn17058(m *base.Module, l0 int32) float64 {
	a := m.M
	var n, o, b, p, q, f, r, h, g, s, d, t, u, v, w, i int32
	var x, y int32
	var c, e, j, k, l float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 639945832136706
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	f = Fn17059(m, l0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149001
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	g = Fn16958(m, f, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149003
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+200))
	c = m.T0[v].(func(*base.Module, int32) float64)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149004
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == i {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(c, c) != 0 {
		k = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	l = e
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return l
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
d:
	l = k
	goto e
c:
	if base.F64_ge(c, e) != 0 {
		goto f
	}
	j = e
g:
	k = j
	goto d
f:
	j = c
	goto g
}
func Fn17078(m *base.Module, l0 int32) float64 {
	a := m.M
	var n, o, b, p, q, f, r, h, g, s, d, t, u, v, w, i int32
	var x, y int32
	var c, e, j, k, l float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 640998099124226
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	f = Fn17079(m, l0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149246
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	g = Fn16958(m, f, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149248
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+200))
	c = m.T0[v].(func(*base.Module, int32) float64)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149249
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == i {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(c, c) != 0 {
		k = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	l = e
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return l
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
d:
	l = k
	goto e
c:
	if base.F64_ge(c, e) != 0 {
		goto f
	}
	j = e
g:
	k = j
	goto d
f:
	j = c
	goto g
}
func Fn17113(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, d, c, e, l, n, o, p, q, r, f int32
	var s, t int32
	var u float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148680
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn17107(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148682
	if c == 0 {
		goto b
	}
	e = Fn17111(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148683
	u = Fn17108(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148685
	if e == 0 {
		goto b
	}
	o = Fn15501(m, e, u)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148687
	if c == 0 {
		goto b
	}
	q = Fn17111(m, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
	goto d
}
func Fn17140(m *base.Module, l0 int32) float64 {
	a := m.M
	var n, o, b, p, q, f, r, h, g, s, d, t, u, v, w, i int32
	var x, y int32
	var c, e, j, k, l float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 639383191420930
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	f = Fn17141(m, l0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148870
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	g = Fn16958(m, f, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148872
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+200))
	c = m.T0[v].(func(*base.Module, int32) float64)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148873
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == i {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(c, c) != 0 {
		k = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	l = e
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return l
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
d:
	l = k
	goto e
c:
	if base.F64_ge(c, e) != 0 {
		goto f
	}
	j = e
g:
	k = j
	goto d
f:
	j = c
	goto g
}
func Fn17162(m *base.Module, l0 int32) float64 {
	a := m.M
	var n, o, b, p, q, f, r, h, g, s, d, t, u, v, w, i int32
	var x, y int32
	var c, e, j, k, l float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 640405393637378
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	f = Fn17163(m, l0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149108
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	g = Fn16958(m, f, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149110
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+200))
	c = m.T0[v].(func(*base.Module, int32) float64)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149111
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == i {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(c, c) != 0 {
		k = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	l = e
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return l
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
d:
	l = k
	goto e
c:
	if base.F64_ge(c, e) != 0 {
		goto f
	}
	j = e
g:
	k = j
	goto d
f:
	j = c
	goto g
}
func Fn17388(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, f, n, o, g, h, d, p, e, q, r int32
	var s, t int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149856
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 82841664)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149857
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn17386(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149858
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn7837(m, c, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149860
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == g {
		goto b
	}
	h = 2
	d = Fn7860(m, c, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149862
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn7838(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149863
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = b + 32
	return s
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
}
func Fn17459(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, f, n, o, p, q, g, d, r, s int32
	var t, h, u, v int32
	var w float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 650129199595522
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn17455(m, l0, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151371
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+120))
	w = m.T0[p].(func(*base.Module, int32, int32) float64)(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151373
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto c
	}
	r = Fn15501(m, d, base.F64_neg(w))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return h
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
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t
	goto d
}
func Fn17505(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, e, q, d, r int32
	var s int32
	var t, u, v float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156166
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+144))
	c = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	e = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156170
	t = *(*float64)(unsafe.Add(a, uint32(e)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	v = *(*float64)(unsafe.Add(a, uint32(d)+24))
	m.G0 = b + 32
	return base.F64_add(v, base.F64_add(t, u))
a:
	return float64(0)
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
func Fn17693(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, d, k, l, n, c, o, p, q, e, r, s int32
	var t, u, v, w, x, f, y int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43720
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	d = Fn17694(m, l0, j, -1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != -1 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43721
	l = Fn25510(m, 83097432)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn22907(m, l, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43722
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if p&1 != 0 {
		goto c
	}
	Fn13372(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[84]))
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43723
	v = Fn17687(m, l0, e, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = base.I32_div_s(v, int32(3))
	f = x + 6
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return f
a:
	return 0
}
func Fn18012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, j, t, k, d, l, u, n, e, f, g, h, i int32
	var o, p, c, v, w int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91662
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l1 == q {
		Fn22909(m)
		a = m.M
		w = m.ExcPending
		if w != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91663
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		t = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
		if j != 0 {
			k = 1
		} else {
			k = -1
		}
		if j == t {
			d = 0
		} else {
			d = k
		}
		if d != 0 {
			c = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91664
			l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+9)))
			u = int32(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
			if l != 0 {
				n = 1
			} else {
				n = -1
			}
			if l == u {
				e = 0
			} else {
				e = n
			}
			if e != 0 {
				c = e
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				if f == g {
					h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
					if h == i {
						o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
						p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
						c = base.B2i32(p < o) - base.B2i32(o < p)
					} else {
						c = base.B2i32(i < h) - base.B2i32(h < i)
					}
				} else {
					c = base.B2i32(g < f) - base.B2i32(f < g)
				}
			}
		}
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return c
	}
}
func Fn18141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, h, c, i, j, k, l, n, o, d, p, q, r int32
	var s, t, u, v int32
	_ = f
	e = l2
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 88735
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82673568)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88736
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 88737
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88738
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		t = *(*int32)(unsafe.Add(a, _consts[10]))
		u = base.I32_div_s(l0-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, d, c, k, l, n, o, e, p, f, q, r, s int32
	var g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 171064
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171065
	g = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171066
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171067
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	e = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171069
	if d == f {
		goto b
	}
	Fn18922(m, d, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn18581(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, l, n, c, o, d, e, p, g, q, r int32
	var s, t int32
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 171143
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = b + 4
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if k&1 != 0 {
		c = f
		goto c
	}
	Fn18312(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171144
	o = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	d = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 697549933510657
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == o {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171146
	g = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == p {
		goto b
	}
	q = Fn18001(m, d, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 48
		return q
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
}
func Fn18635(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, b, n, f, c, g, o, h, p, i, j, d, q, k, r int32
	var s, t, u int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 735620523622404
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	g = Fn18636(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171276
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn13355(m, f, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171277
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171279
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	q = 0
	k = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if d == q {
		goto b
	}
	r = Fn12499(m, d, h, k, j)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)))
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
}
func Fn18780(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, e, d, j, k, l, n, o, p, q int32
	var r, s float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188816
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 83332816)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4617315517961601024
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188817
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83102656)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188818
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188819
	r = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = r
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return c
}
func Fn18955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, c, r, h, f, e, s, i, t, u int32
	var v, w, x, y, d, g, j, k, l, z, A, n float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 171913
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	c = Fn18954(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171914
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171915
	h = 0
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(v, float64(0)) != 0 {
		f = h
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_ne(w, float64(0)) != 0 {
		f = h
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_ne(x, float64(0)) != 0 {
		f = h
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+32))
	f = base.F64_eq(y, float64(0))
b:
	if f == 0 {
		goto f
	}
	i = c
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return i
a:
	return 0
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
f:
	d = *(*float64)(unsafe.Add(a, uint32(c)+24))
	g = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if base.F64_ne(d, d) != 0 {
		k = d
		goto d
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
	l = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171916
	e = Fn22911(m, 83320176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171917
	A = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = base.F64_add(l, float64(8))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = z
	i = e
	goto g
d:
	l = k
	goto h
c:
	if base.F64_ge(d, g) != 0 {
		goto i
	}
	j = g
j:
	k = j
	goto d
i:
	j = d
	goto j
}
func Fn18986(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, c, e, n, d, o, f, p, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171566
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if j&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171568
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == l {
		goto b
	}
	e = Fn18411(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171570
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == 0 {
		goto b
	}
	d = Fn18232(m, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171571
	f = Fn18409(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	q = Fn18001(m, d, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return q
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
}
func Fn19031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, o, p, q, e, r int32
	var s, t, u int32
	var v, w float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 746572690227201
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+192))
	v = m.T0[k].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173827
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+120))
	w = m.T0[p].(func(*base.Module, int32, int32) float64)(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 173828
	e = Fn22911(m, 83101624)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173829
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13485(m, e, w, v)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return e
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
}
func Fn19047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, e, k, c, l, n, o, f, p, q, r int32
	var s, t int32
	var u float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 172246
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn19042(m, l0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172247
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 172248
	e = Fn12062(m, u)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172250
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+160))
	f = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172252
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if e == 0 {
		goto b
	}
	q = Fn12190(m, e, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return q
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
}
func Fn19094(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, c, d, k, f, e, l, n, o, p, q, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171337
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	Fn19063(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171339
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171340
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171341
	f = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	e = Fn19066(m, f, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171343
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	n = Fn18271(m, e, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[9]))
		r = *(*int32)(unsafe.Add(a, _consts[10]))
		s = base.I32_div_s(l0-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn19274(m *base.Module, l0 int32) int64 {
	a := m.M
	var j, k, b, l, d, e, n, o, p, q, c, r, s, t, f, u int32
	var v, w int32
	var g, x, h, i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13274
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[88]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = e | 1
	Fn19273(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13276
	o = Fn1709(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 1 <= o {
		goto d
	}
	i = 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return i
a:
	return 0
d:
	c = 0
	g = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13278
	r = Fn1702(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	x = Fn19272(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = x | g
	f = c + 1
	u = Fn1709(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f < u {
		c = f
		g = h
		goto f
	}
	i = h
	goto e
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
}
func Fn19353(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, e, n, o, p, q, r int32
	var s, t, u int32
	_ = p
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26277
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26279
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	d = Fn1572(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[90]))
	p = Fn1572(m, e, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn1573(m, c)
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
}
func Fn19368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, d, o, p, e, q, f, r, s int32
	var t, g, u, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18762
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = Fn19369(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k&-33 == 91 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18763
	c = Fn19370(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18765
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto c
	}
	o = Fn20388(m, c, d, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return g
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18766
	e = Fn19367(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18767
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn11856(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	s = Fn19934(m, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = s
		goto d
	}
a:
	return 0
}
func Fn19580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, q, r, d, s int32
	var t, u, v, w, x, c, y int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		c = e
		goto a
	}
	if l1 < 1 {
		c = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22660
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+116))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l < l1 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22661
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	d = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, l1+-1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22662
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		c = o
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-1403) < 2 {
		c = d
		goto a
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
b:
	return 0
}
func Fn19708(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, c, k, l, e, n, d, o, p, f, q, g, r int32
	var s, t, u int32
	_, _, _ = h, o, r
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 11972
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn22911(m, 82646704)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11973
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11974
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11975
	e = Fn15397(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	d = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	o = Fn3413(m, c, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11975
	f = Fn15397(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 11978
	g = 0
	r = Fn19677(m, l0, l1, c, g, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn20353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, d, l, n, c, o, p, q int32
	_ = l
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52172
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52173
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = Fn20092(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52174
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52175
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	j = Fn20092(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = 1
		goto d
	}
c:
	d = 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52176
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	c = Fn22911(m, 83387520)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 48
	return c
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
func Fn20356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, d, l, n, c, o, p, q int32
	_ = l
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52177
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52178
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = Fn20092(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52179
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52180
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	j = Fn20092(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	d = 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52181
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	c = Fn22911(m, 83387520)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 48
	return c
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
	d = 1
	goto d
a:
	return 0
}
func Fn20509(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, e, f, q, g, r, h, i, j, k, s int32
	var t int32
	var c int64
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 683737318686728
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = Fn22911(m, 83413128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159196
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = Fn20500(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159197
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn20510(m, d, e, f, q, g, h, i, j, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 48
		return d
	}
a:
	return 0
}
func Fn20538(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, e, f, q, g, r, h, i, j, k, s int32
	var t int32
	var c int64
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 683750203588616
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = Fn22911(m, 83415448)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159199
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = Fn20500(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159200
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn20510(m, d, e, f, q, g, h, i, j, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 48
		return d
	}
a:
	return 0
}
func Fn20553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, e, f, o, g, p, h, q, r, s int32
	var t int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 692280008638468
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	c = Fn20554(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161185
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161187
	e = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if c == 0 {
		goto b
	}
	f = Fn17976(m, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 161188
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161189
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	q = Fn12499(m, l1, f, h, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return q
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
}
func Fn20803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, e, k, l, n, f, o, d, p, q, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44872
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82646704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44873
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3617(m, c, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44876
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = Fn3496(m, c, l1, n-l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44877
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn22911(m, 83434128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return d
}
func Fn21021(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, i, b, j, c, g, k, h, l, n, o, p, q, d, r, s int32
	var t, u, v, w, e, x, y int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192105297215489
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44729
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 3
	l = *(*int32)(unsafe.Add(a, uint32(g+k<<(uint(h)%32))+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44730
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(g+n<<(uint(h)%32))+116))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, p+-1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44731
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1403) < 2 {
		e = d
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return e
c:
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
func Fn21070(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, f, j, c, k, l, d, n, o, e, p, q, r int32
	var s, t, u, v int32
	_ = q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45694157062146
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10641
	d = Fn1572(m, c, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10643
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	e = Fn1572(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10645
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	q = Fn1626(m, e, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10646
	s = Fn1573(m, c)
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
func Fn21260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, f, q, c, r, e, s, g, t, h, i, u, d, v int32
	var w, x, j, y, z, A, B, C, k, l, D int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto b
	}
	k = f
	l = l1
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return l
d:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136999
	c = Fn22911(m, 83285608)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137000
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn12279(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137002
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if e == t {
		goto d
	}
	i = Fn12312(m, e, h, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137003
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		w = *(*int32)(unsafe.Add(a, _consts[9]))
		x = *(*int32)(unsafe.Add(a, _consts[10]))
		j = 2048
		y = base.I32_div_s(c-x, j)
		*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
		z = *(*int32)(unsafe.Add(a, _consts[9]))
		A = *(*int32)(unsafe.Add(a, _consts[10]))
		B = base.I32_div_s(c-A, j)
		*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(d)
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		k = C
		l = c
		goto c
	}
a:
	return 0
}
func Fn21273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, c, o, p, e, q, r, s, f int32
	var t int32
	var g, u, v float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 727301171970049
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+152))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169339
	if c == 0 {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_gt(g, u) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169340
	e = Fn22911(m, 83101624)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169341
	v = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13485(m, e, g, v)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = e
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return f
c:
	f = c
	goto d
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
}
func Fn21327(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, l, n, o, p, q, e, r, s int32
	var t, c, u, v int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41672
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == f {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, _consts[93]))
	if d == i {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[94]))
	if d == k {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[95]))
	if d != l {
		c = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	n = Fn21341(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return c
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41675
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	e = Fn21343(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41676
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = Fn11852(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41674
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	p = Fn21342(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = p
		goto b
	}
a:
	return 0
}
func Fn21446(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, g, k, c, l, n, d, o, p, q, r int32
	var s, t, u int32
	_ = q
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 374306399846403
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87151
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87153
	d = Fn1572(m, c, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87155
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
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
b:
	q = Fn1572(m, d, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 87156
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn21533(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, d, p, g, q, h, i, r, s, c, t, u, v, j int32
	var k, l, w, x, y, z, e, f, A int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 != 0 {
		goto c
	}
	e = d
	f = 0
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return f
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
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = q << 3
	i = g + h
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(r+-4542) < 4294967290 {
		e = d
		f = p
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95158
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(s+-4542) < 4294967290 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = l0
	k = g
	l = h
f:
	w = *(*int32)(unsafe.Add(a, uint32(k+l)+252))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = z
	f = x
	goto b
e:
	c = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	j = c
	k = v
	l = u << 3
	goto f
a:
	return 0
}
func Fn21678(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, e, n, o, p, q, r int32
	_, _ = f, q
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203697
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 83466272)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21717(m, c, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203699
	d = Fn22911(m, 83466272)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203700
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21717(m, d, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203701
	e = Fn22911(m, 83464664)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn21698(m, e, o)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		*(*int32)(unsafe.Add(a, _consts[99])) = e
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var d, t, u, v int32
	_, _, _, _, _ = e, j, l, o, r
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193942
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193944
	j = Fn1626(m, c, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193945
	l = Fn1586(m, c, 32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193946
	o = Fn1626(m, c, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193947
	q = *(*int32)(unsafe.Add(a, _consts[100]))
	r = Fn1572(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193948
	d = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193949
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21690(m, l0, 0, d)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, X, b, Y, h, r, s, t, i, u, v, w, j, x, y, z int32
	var k, A, B, Z, aa, c, ab, ac, ad, ae, af, ag, ah int32
	var l, C, D, d, n, E, F, e, o, G, H, f, p, I, J, g float32
	var K, L, N, O, P, Q, R, S, T, U, V, W float32
	_ = Z
	q = 0
	X = m.G0
	b = X - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 863795232636928
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if q < l1 {
		h = l1
	} else {
		h = q
	}
	r = 255
	if h < r {
		s = h
	} else {
		s = r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201119
	t = 0
	if t < l2 {
		i = l2
	} else {
		i = t
	}
	u = 255
	if i < u {
		v = i
	} else {
		v = u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201120
	w = 0
	if w < l3 {
		j = l3
	} else {
		j = w
	}
	x = 255
	if j < x {
		y = j
	} else {
		y = x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201121
	z = 0
	if z < l4 {
		k = l4
	} else {
		k = z
	}
	A = 255
	if k < A {
		B = k
	} else {
		B = A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201123
	l = base.F32_div(base.F32_convert_i32_s(s), float32(255))
	C = float32(1)
	if base.F32_gt(l, C) != 0 {
		D = C
	} else {
		D = l
	}
	if base.F32_lt(l, float32(0)) != 0 {
		d = float32(0)
	} else {
		d = D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201124
	n = base.F32_div(base.F32_convert_i32_s(v), float32(255))
	E = float32(1)
	if base.F32_gt(n, E) != 0 {
		F = E
	} else {
		F = n
	}
	if base.F32_lt(n, float32(0)) != 0 {
		e = float32(0)
	} else {
		e = F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201125
	o = base.F32_div(base.F32_convert_i32_s(y), float32(255))
	G = float32(1)
	if base.F32_gt(o, G) != 0 {
		H = G
	} else {
		H = o
	}
	if base.F32_lt(o, float32(0)) != 0 {
		f = float32(0)
	} else {
		f = H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201126
	p = base.F32_div(base.F32_convert_i32_s(B), float32(255))
	I = float32(1)
	if base.F32_gt(p, I) != 0 {
		J = I
	} else {
		J = p
	}
	if base.F32_lt(p, float32(0)) != 0 {
		g = float32(0)
	} else {
		g = J
	}
	Z = 0
	aa = m.G0
	c = aa - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 408683318083584
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	K = float32(1)
	if base.F32_gt(d, K) != 0 {
		L = K
	} else {
		L = d
	}
	if base.F32_lt(d, float32(0)) != 0 {
		N = float32(0)
	} else {
		N = base.F32_mul(L, float32(255))
	}
	ac = Fn2100(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 95155
	O = float32(1)
	if base.F32_gt(e, O) != 0 {
		P = O
	} else {
		P = e
	}
	if base.F32_lt(e, float32(0)) != 0 {
		Q = float32(0)
	} else {
		Q = base.F32_mul(P, float32(255))
	}
	ad = Fn2100(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 95156
	R = float32(1)
	if base.F32_gt(f, R) != 0 {
		S = R
	} else {
		S = f
	}
	if base.F32_lt(f, float32(0)) != 0 {
		T = float32(0)
	} else {
		T = base.F32_mul(S, float32(255))
	}
	ae = Fn2100(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 95157
	U = float32(1)
	if base.F32_gt(g, U) != 0 {
		V = U
	} else {
		V = g
	}
	if base.F32_lt(g, float32(0)) != 0 {
		W = float32(0)
	} else {
		W = base.F32_mul(V, float32(255))
	}
	af = Fn2100(m, W)
	a = m.M
	Fn1598(m, l0, ac, ad, ae, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 16
	return
}
func Fn21900(m *base.Module, l0 int32) float32 {
	a := m.M
	var j, k, b, l, e, f, n, o, d, c, p, q, r, s, g, t int32
	var h, u, v int32
	var w, i float32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199698
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[101]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = f | 1
	Fn21856(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199700
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == o {
		goto b
	}
	c = Fn3383(m, d, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	i = float32(0)
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return i
a:
	return float32(0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 744 {
		h = c
		goto f
	}
	g = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
f:
	w = *(*float32)(unsafe.Add(a, uint32(h)+8))
	i = w
	goto e
}
func Fn21956(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, d, l, n, o, p, q, r int32
	var s, t, u int32
	_, _ = o, q
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206870
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206871
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206872
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	d = Fn1572(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206873
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206874
	o = Fn1586(m, d, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206875
	q = Fn1586(m, d, 39)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206876
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
}
func Fn22045(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	var o, p, q, r float32
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 910451462373376
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 898726201655296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn21872(m, l0, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211982
	if l1 != 0 {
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
	o = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = base.F32_add(base.F32_add(l3, l3), base.F32_add(base.F32_add(l2, l2), o))
	p = *(*float32)(unsafe.Add(a, uint32(l1)+24))
	*(*float32)(unsafe.Add(a, uint32(l0)+24)) = base.F32_add(l3, base.F32_add(l2, p))
	q = *(*float32)(unsafe.Add(a, uint32(l1)+28))
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = base.F32_add(l3, base.F32_add(l2, q))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	r = *(*float32)(unsafe.Add(a, uint32(l1)+32))
	*(*float32)(unsafe.Add(a, uint32(l0)+64)) = l3
	*(*float32)(unsafe.Add(a, uint32(l0)+60)) = l2
	*(*float32)(unsafe.Add(a, uint32(l0)+32)) = r
	m.G0 = b + 32
	return
}
func Fn22150(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var k, l, b, n, c, d, o, e, f, p, q, r, s int32
	var g, h, i, j, t float32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 909227396694019
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211697
	Fn14060(m, l1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	e = base.F32_ne(g, float32(0))
	if e != 0 {
		goto d
	}
	f = 211699
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	h = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	i = base.F32_sub(l3, h)
	if e != 0 {
		goto f
	}
	j = i
g:
	t = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	Fn14082(m, l1, l2, j, t, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211700
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn14060(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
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
a:
	return
d:
	f = 211698
	goto e
f:
	j = base.F32_add(g, i)
	goto g
}
func Fn22549(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, c, p, q, e, r, s int32
	var t, u int32
	var d float32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206956
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206957
	i = Fn22911(m, 82675720)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206958
	c = Fn22911(m, 83490080)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206959
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = float32(0)
	Fn22236(m, c, 1, d, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = 0
		r = *(*int32)(unsafe.Add(a, _consts[9]))
		s = *(*int32)(unsafe.Add(a, _consts[10]))
		t = base.I32_div_s(l0-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 5
		*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, e, k, l, h, n, o, f, p, d, q, r, s int32
	var t, u, v, w, x, c, y, z int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l1 == g {
		c = g
		goto a
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = k + l<<3
	n = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(n+-8211) < 4294967294 {
		c = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206354
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(o+-8211) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206355
	d = l1
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q != r {
		c = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != t {
		c = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u != v {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = base.B2i32(w == x)
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
e:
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
	f = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206355
	if f == 0 {
		goto e
	}
	d = f
	goto d
b:
	return 0
}
func Fn23064(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, e, n, f, o, p, q, g, r, c, s, t int32
	var u, h, v, w, x, i, y int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15264
	n = base.I32_div_s(e, int32(1000))
	f = Fn3037(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15265
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = base.I32_div_s(p, int32(1000))
	g = Fn3037(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15266
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	s = Fn3448(m, f, g, c, c, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15267
	u = base.I32_div_s(d, int32(1000))
	h = Fn3037(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15268
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	w = Fn3449(m, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = w
		goto c
	}
a:
	return 0
}
func Fn23637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, j, k, e, l, n, f, o, p, q, r int32
	var s, t int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 37223
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[105]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = d | 1
	Fn23481(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37224
	k = *(*int32)(unsafe.Add(a, _consts[106]))
	e = 1
	Fn23484(m, k, l2, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37225
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37227
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = *(*int32)(unsafe.Add(a, _consts[107]))
	p = Fn23490(m, f, 16, o, b)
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
d:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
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
func Fn23640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, j, k, e, l, n, f, o, p, q, r int32
	var s, t int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 37228
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[105]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = d | 1
	Fn23481(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37229
	k = *(*int32)(unsafe.Add(a, _consts[108]))
	e = 1
	Fn23484(m, k, l2, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37230
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37231
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	p = Fn23490(m, f, 8, o, b)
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
d:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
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
func Fn23643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, j, k, e, l, n, f, o, p, q, r int32
	var s, t int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 37233
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[105]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = d | 1
	Fn23481(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37234
	k = *(*int32)(unsafe.Add(a, _consts[110]))
	e = 1
	Fn23484(m, k, l2, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37235
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37236
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = *(*int32)(unsafe.Add(a, _consts[111]))
	p = Fn23490(m, f, 2, o, b)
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
d:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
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
func Fn23778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, e, k, l, n, o, p, q, r int32
	var f int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38545
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38546
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38547
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38548
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn23737(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38549
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn23740(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38550
	n = Fn2054(m, base.I32_wrap_i64(f^int64(uint64(f)>>32)))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return n
c:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
func Fn23809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, e, l, n, o, p, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37279
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37280
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn23755(m, i, l2, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37281
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37282
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37283
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn23737(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37284
	n = Fn23747(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return n
c:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
func Fn23909(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, n, o, p, q, r, s int32
	var t, u, d, v, w int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20011
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20012
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+104))
	c = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20013
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, _consts[113]))
	n = Fn1952(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20014
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	q = Fn2174(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20015
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	t = Fn2174(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = base.B2i32(t != 0)
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return d
c:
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
func Fn24068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, b, r, G, H, I, J, s, K, l, L, N, h, t, O int32
	var P, Q, R int32
	var u, f, v, c, w, i, x, y, z, j, k, n, S, A, B, T float64
	var U, V, d, C, o, g float64
	var e, D, p, q int64
	_ = E
	E = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34686
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn23967(m, H, l2, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34687
	u = Fn23956(m, l2, 0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if base.F64_le(u, float64(-1)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34688
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	K = *(*int32)(unsafe.Add(a, _consts[118]))
	l = Fn24163(m, s, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto f
	}
	Fn22925(m, l)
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
f:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34691
	f = base.F64_add(u, float64(1))
	e = base.I64_reinterpret_f64(f)
	if 854320534781951 < uint64(e+-4606619468846596096) {
		goto g
	}
	if e != 4607182418800017408 {
		goto h
	}
	g = float64(0)
b:
	O = Fn1980(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return O
d:
	q = p + -4604367669032910848
	h = base.I32_wrap_i64(int64(uint64(q)>>45)) & 127 << 4
	S = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	t = 20
	A = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(q)>>52)) << (uint(t) % 32) >> (uint(t) % 32))
	B = base.F64_add(S, base.F64_mul(A, float64(0.6931471805598903)))
	T = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	U = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	V = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	d = base.F64_mul(T, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(p-q&-4503599627370496), U), V))
	C = base.F64_add(B, d)
	o = base.F64_mul(d, d)
	g = base.F64_add(C, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(A, float64(5.497923018708371e-14)), base.F64_add(d, base.F64_sub(B, C))), base.F64_mul(o, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(d, o), base.F64_add(base.F64_add(base.F64_mul(d, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(o, base.F64_add(base.F64_mul(d, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto b
c:
	g = n
	goto b
h:
	c = base.F64_add(f, float64(-1))
	w = base.F64_mul(c, float64(1.34217728e+08))
	i = base.F64_sub(base.F64_add(c, w), w)
	x = float64(-0.5)
	y = base.F64_mul(base.F64_mul(i, i), x)
	z = base.F64_add(c, y)
	j = base.F64_mul(c, c)
	k = base.F64_mul(c, j)
	n = base.F64_add(z, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(j, float64(0.19999999999320328))), base.F64_mul(k, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(j, float64(-0.12499997863982555))), base.F64_mul(k, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(j, float64(0.09181994006195467))), base.F64_mul(k, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(y, base.F64_sub(c, z)), base.F64_mul(base.F64_add(c, i), base.F64_mul(base.F64_sub(c, i), x)))))
	goto c
g:
	if 9232379236109516800 <= uint64(e+-9218868437227405312) {
		p = e
		goto d
	}
	if base.F64_ne(f, float64(0)) == 0 {
		g = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	if e == 9218868437227405312 {
		g = f
		goto b
	}
	v = math.Float64frombits(uint64(0x7ff8000000000000))
	if e < 0 {
		n = v
		goto c
	}
	D = 9218868437227405312
	if e&D == D {
		n = v
		goto c
	}
	p = base.I64_reinterpret_f64(base.F64_mul(f, float64(4.503599627370496e+15))) + -234187180623265792
	goto d
}
func Fn24217(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, d, e, o, p, q, f, c, g, r, s, t, u int32
	var h, i, v, w, j, x, y int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30156
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[123]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = e | 1
	Fn24220(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30157
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30158
	p = Fn1709(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 1 {
		j = 0
		goto d
	}
	f = 0
	c = f
	g = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30160
	r = Fn24221(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn24222(m, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = g + 1
	i = t + c
	v = Fn1709(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i < v {
		c = i
		g = h
		goto e
	}
	j = h
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return j
a:
	return 0
c:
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
func Fn24354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, d, o, e, p, c, q, f, g, r, s int32
	var h, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = l + n<<3
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(o+-2881) < 4294967294 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38573
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(p+-2881) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38574
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = l1
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38575
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	r = Fn24188(m, e, g, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		h = 1
		goto e
	}
b:
	h = 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return h
f:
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
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38574
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto f
	}
	f = c
	goto d
a:
	return 0
}
func Fn24589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, c, l, n, o, e, p, q, r, f int32
	var s, t, u, v int32
	_ = t
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40004
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn24093(m, l2, d, d, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40005
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40006
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40009
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if 4294967293 < uint32(o+-2657) {
		f = c
		goto c
	}
	e = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto c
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
c:
	Fn24453(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	v = *(*int32)(unsafe.Add(a, _consts[125]))
	m.G0 = b + 32
	return v
d:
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
func Fn24609(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, l, n, d, o, p, q, r, c, s int32
	var t, u, v, w, e, x int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30082
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[123]))
	if g&f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = g | 1
	Fn24220(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	if l0 == 0 {
		c = h
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = l + n<<3
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(o+-2475) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30083
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(p+-1) < 2 {
		c = l0
		goto b
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30084
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	s = Fn24229(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return e
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30085
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(u+-2475) {
		e = l0
		goto c
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
	goto c
}
func Fn24612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, e, o, c, p, d, q, f, g, r, s int32
	var h, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l + n<<3
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(o+-2475) < 4294967294 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30241
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(p+-2475) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30242
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = l1
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30244
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if c == 0 {
		goto c
	}
	r = Fn1714(m, c, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		h = 1
		goto f
	}
b:
	h = 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return h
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
d:
	d = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30242
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	f = d
	goto e
a:
	return 0
}
func Fn24677(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, c, j, d, k, e, l, n, f, o, p, q, r int32
	_, _ = l, o
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 32830
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn2085(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32831
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32832
	d = Fn1709(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l2 <= d {
		goto d
	}
	e = l2 - d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32833
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32834
	l = Fn1586(m, l0, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
c:
	o = Fn1723(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return
	}
a:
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn24738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, o, p, d, q, r, s int32
	var e, t, u, v, w int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119068
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25510(m, 82571160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn22907(m, i, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119069
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+112))
	e = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119070
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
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
a:
	return 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = b + 32
	return w
}
func Fn24993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, c, j, d, e, k, l, f, n, o, p, q, r int32
	var s int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112366
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = c | 1
	Fn24793(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112367
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112368
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	f = 2048
	n = base.I32_div_s(l0-l, f)
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = base.I32_div_s(l1-p, f)
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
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
func Fn24994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, c, j, d, e, k, l, f, n, o, p, q, r int32
	var s int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112369
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = c | 1
	Fn24793(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112370
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112371
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	f = 2048
	n = base.I32_div_s(l0-l, f)
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = base.I32_div_s(l1-p, f)
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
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
func Fn25095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, e, f, g, h, i, j, p, c int32
	var d, k, l, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	e = int32(uint32(l2&503316480+-33554432) >> 25)
	if 9 < uint32(e) {
		goto c
	}
	f = int32(1) << (uint(e) % 32)
	if f&642 != 0 {
		goto d
	}
	if f&9 != 0 {
		l = -4211012
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[126])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn26(m, l0, b+8)
	a = m.M
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = g
	c = -1
	goto a
d:
	if l2&67108864 != 0 {
		goto f
	}
	d = -4211012
g:
	if l2&268435456 != 0 {
		goto h
	}
	k = d
i:
	l = k
	goto b
f:
	d = -4194626
	goto g
h:
	k = d | 4194625
	goto i
e:
	h = -1
	i = 4095
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	j = Fn35(m, l0, int32(uint32(l2^h)>>24)&1, l1, int32(uint32(l2)>>12)&i, n&l, n, l2&i, b+4)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[126])) = j
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = p
	goto a
}
func Fn25276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, e, d, j, f, b int32
	var g, h int64
	i = m.G0
	c = i - 32
	m.G0 = c
	switch l1 + -1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn27(m, l0, j&4095)
	a = m.M
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	e = Fn26(m, l0, c+8)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = e
	goto b
c:
	b = 0
	goto a
g:
	g = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = g & 64
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if g&16386 == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	b = d | 335544320
	goto a
h:
	if h == 0 {
		goto j
	}
	b = d | 268435456
	goto a
i:
	b = d | 67108864
	goto a
j:
	b = d | 134217728
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[126])) = f
	goto b
}
func Fn25326(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, k, l, z, n, A, B, o, p, q, r, C, s int32
	var D, E, t, u, v, F, b, c, d, e, f, w, G, H, I, J int32
	var x, y, K, L int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if -2949121 < l1 {
		if l1 < 2949121 {
			t = l1
			u = g
			v = h
		} else {
			p = l1
			r = h
			s = g
			o = p
			q = r
			C = s
			for {
				D = o + -5898240
				E = 0 - C
				if 8847360 < uint32(o) {
					p = D
					r = E
					s = q
					o = p
					q = r
					C = s
					continue
				}
				break
				break
			}
			t = D
			u = q
			v = E
		}
	} else {
		j = l1
		l = g
		n = h
		i = j
		k = l
		z = n
		for {
			A = i + 5898240
			B = 0 - z
			if uint32(i) < 4286119936 {
				j = A
				l = B
				n = k
				i = j
				k = l
				z = n
				continue
			}
			break
			break
		}
		t = A
		u = B
		v = k
	}
	F = 1
	b = t
	c = u
	d = v
	e = F
	f = F
	w = 68944352
	for {
		G = (f + d) >> (uint(e) % 32)
		H = (f + c) >> (uint(e) % 32)
		I = *(*int32)(unsafe.Add(a, uint32(w)))
		if -1 < b {
			J = b - I
			x = G + c
			y = d - H
		} else {
			J = I + b
			x = c - G
			y = H + d
		}
		K = 1
		L = e + K
		if L != 23 {
			b = J
			c = x
			d = y
			e = L
			f = f << (uint(K) % 32)
			w = w + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	return
}
func Fn25364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, G, d, H, b, i, j, k, I, J, K, e, f, l int32
	var n, o, L, N, O, p, P, Q, q, R, S, T, U, r, V, W int32
	var s, t, X, u, g, Y, v, Z, w, aa, ab, ac, x, ad, ae, y int32
	var af, ag, ah, ai, z, aj, ak, A, B, al, C, D, h int32
	var am, an, ao, ap int64
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if F != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + 11796480
	G = Fn25366(m, l0, 0)
	a = m.M
	h = G
a:
	m.G0 = c + 16
	return h
d:
	d = c + 8
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	Fn25332(m, d, l1)
	a = m.M
	b = l0 + 64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I != 2 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = J + k
	f = i + j
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	l = e + j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = f - k
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if L == o {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(N+O<<3+-8))) = am
h:
	u = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(o)
	g = u
j:
	if g != 0 {
		h = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y<<(uint(v)%32) - n
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z<<(uint(v)%32) - l
	w = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aa == w {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ab+ac<<3+-8))) = ao
l:
	C = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(w)
	D = C
n:
	h = D
	goto a
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = K
	f = i
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(p) <= uint32(P) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = Q + p<<3
	R = *(*int32)(unsafe.Add(a, uint32(q+-8)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(R-S+1) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(q+-4)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(T-U+1) < 3 {
		g = 0
		goto j
	}
b:
	r = Fn25358(m, b, 1)
	a = m.M
	if r != 0 {
		u = r
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(W+s<<3))) = an
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(V+s))) = uint8(t)
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X + t
	goto h
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(x) <= uint32(ad) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = ae + x<<3
	af = *(*int32)(unsafe.Add(a, uint32(y+-8)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(af-ag+1) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ah-ai+1) < 3 {
		D = 0
		goto n
	}
c:
	z = Fn25358(m, b, 1)
	a = m.M
	if z != 0 {
		C = z
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ak+A<<3))) = ap
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+A))) = uint8(B)
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = al + B
	goto l
}
func Fn25400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, g, l, f, c, h, n, e, o, i, p, q, j, r, s int32
	var d int32
	var t, u, v, w int64
	k = m.G0
	b = k - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g < 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = 0
e:
	c = l + f<<3
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	switch h {
	case 0, 1, 3:
		goto f
	case 2:
		goto g
	default:
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = n + f
	switch h {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		j = e
		goto c
	case 3:
		goto k
	default:
		d = e
	}
a:
	if d < g {
		f = d
		goto e
	}
d:
	m.G0 = b + 32
	return
k:
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32))(m, l2, 3, b, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = e
	goto a
c:
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32))(m, l2, 2, b, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = j
	goto a
g:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = q + f
	goto c
f:
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	goto h
j:
	i = 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32))(m, l2, i, b, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = e
	goto a
i:
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32))(m, l2, 0, b, 1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = e
		goto a
	}
b:
	return
}
func Fn25480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, b, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = m.T0[e].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto c
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if uint32(j) <= uint32(i) {
		goto c
	}
f:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(b+-9) < 5 {
		goto g
	}
	if b != 32 {
		goto c
	}
g:
	k = Fn25430(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
	goto a
h:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		goto d
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if uint32(u) <= uint32(t) {
		goto d
	}
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v != 35 {
		goto d
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B == 0 {
		goto a
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if uint32(D) <= uint32(C) {
		goto a
	}
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch E + -10 {
	case 0, 3:
		goto a
	default:
	}
	F = Fn25430(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(F)
		goto k
	}
b:
	return
d:
	goto h
}
func Fn25599(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	var j, k, l, n, o, p, b, q, r int64
	var c, d, e, f, g, h, i, s int32
	_ = s
	j = base.I64_div_s(l1+65535, int64(65536))
	c = Fn91(m, 65536, base.I32_wrap_i64(j)<<16)
	a = m.M
	if c != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[126])) = 48
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = c
	k = base.I64_div_s(l1, int64(16))
	l = base.I64_div_s(base.I64_extend32_s(k)+65535, int64(65536))
	d = Fn91(m, 65536, base.I32_wrap_i64(l)<<16)
	a = m.M
	if d != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[126])) = 48
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = d
	n = base.I64_div_s(l1, int64(2048))
	e = 1
	f = base.I32_wrap_i64(n) + e
	o = base.I64_div_s(base.I64_extend_i32_s(f<<(uint(e)%32))+65535, int64(65536))
	g = Fn91(m, 65536, base.I32_wrap_i64(o)<<16)
	a = m.M
	if g != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[126])) = 48
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = g
	p = base.I64_div_s(base.I64_extend_i32_s(f)+65535, int64(65536))
	h = Fn91(m, 65536, base.I32_wrap_i64(p)<<16)
	a = m.M
	if h != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[126])) = 48
	}
	i = 0
	*(*int64)(unsafe.Add(a, _consts[129])) = l0
	*(*int32)(unsafe.Add(a, _consts[9])) = h
	*(*int64)(unsafe.Add(a, _consts[130])) = l1
	b = 0
	*(*int64)(unsafe.Add(a, _consts[131])) = b
	*(*int32)(unsafe.Add(a, _consts[132])) = i
	*(*int32)(unsafe.Add(a, _consts[133])) = i
	if l0 == b {
	} else {
		s = 0
		q = base.I64_div_s(l0, int64(16))
		*(*uint32)(unsafe.Add(a, _consts[132])) = uint32(q)
		*(*int64)(unsafe.Add(a, _consts[131])) = l0
		r = base.I64_div_s(l0, int64(2048))
		*(*int32)(unsafe.Add(a, _consts[133])) = base.I32_wrap_i64(r) + 1
	}
	return
}
func Fn25672(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	n := m.M
	var d, e, f, g, h, i, j, a int32
	var b, k, c, l, o int64
	d = 82491224
	b = l2 & 9223372036854775807
	k = 9223090561878065152
	if b == k {
		goto b
	}
	e = base.B2i32(uint64(k) < uint64(b))
c:
	if e != 0 {
		a = d
		goto a
	}
	c = l4 & 9223372036854775807
	l = 9223090561878065152
	if c == l {
		goto d
	}
	f = base.B2i32(uint64(c) < uint64(l))
e:
	if f == 0 {
		a = d
		goto a
	}
	if base.B2i32(l3|l1|(c|b) == 0) == 0 {
		goto f
	}
	a = 82491232
a:
	o = *(*int64)(unsafe.Add(n, uint32(a)))
	*(*int64)(unsafe.Add(n, uint32(l0))) = o
	return
b:
	e = base.B2i32(l1 != 0)
	goto c
d:
	f = base.B2i32(l3 == 0)
	goto e
f:
	if l4&l2 < 0 {
		goto g
	}
	if l2 == l4 {
		goto h
	}
	g = base.B2i32(l2 < l4)
i:
	if g == 0 {
		goto j
	}
k:
	a = 82491240
	goto a
j:
	if l1^l3|(l2^l4) == 0 {
		goto l
	}
	j = 82491248
m:
	a = j
	goto a
g:
	if l2 == l4 {
		goto n
	}
	h = base.B2i32(l4 < l2)
o:
	if h != 0 {
		goto k
	}
	if l1^l3|(l2^l4) == 0 {
		goto p
	}
	i = 82491248
q:
	a = i
	goto a
h:
	g = base.B2i32(uint64(l1) < uint64(l3))
	goto i
n:
	h = base.B2i32(uint64(l3) < uint64(l1))
	goto o
p:
	i = 82491232
	goto q
l:
	j = 82491232
	goto m
}
