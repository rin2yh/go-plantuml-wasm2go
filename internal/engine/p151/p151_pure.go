package p151

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p150"
	"math"
	"unsafe"
)

func Fn123(m *base.Module) {
	a := m.M
	var g, n, b, o, d, p, c, e, h, i, j, f, k, q, l, r int32
	var s int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 143422
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	d = Fn22907(m, 82492552, 256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	c = g
b:
	e = c
	h = -8
c:
	i = 1
	j = int32(uint32(e) >> (uint(i) % 32))
	if e&i != 0 {
		goto d
	}
	f = j
e:
	k = h + 1
	if k != 0 {
		e = f
		h = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143423
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q <= c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4+c<<2))) = f
	l = c + 1
	if l != 256 {
		c = l
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return
a:
	return
f:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = j ^ -306674912
	goto e
}
func Fn143(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, d, c, e, i, j, f, k, l, n int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if l0 < 256 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174990
	e = int32(uint32(l0)>>7) + 256
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i <= e {
		goto a
	}
	f = c + e + 12
e:
	k = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	m.G0 = b + 32
	return k
a:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174992
	if l0 < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= l0 {
		goto a
	}
	f = c + 12 + l0
	goto e
c:
	return 0
}
func Fn174(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, e, l, f, g, n, d, c, o, p, q, r, s, h int32
	var t int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152187
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = i
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = i
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if n == g {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152188
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152190
	c = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+248))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = s
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	m.G0 = b + 32
	return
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
func Fn187(m *base.Module) {
	a := m.M
	var n, o, b, p, c, q, g, r, h, d, s, e, f, i, j, k int32
	var t, l, u int32
	_ = n
	n = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 662198057697280
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	c = Fn22907(m, 82492552, 17)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 65535
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 140733193404415
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 35180077125631
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 8791798055935
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 2194728288511
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 545460846655
	g = 16
	*(*int64)(unsafe.Add(a, uint32(b+g))) = 133143986191
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 30064771075
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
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
	*(*int32)(unsafe.Add(a, _consts[4])) = c
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 96
	return
}
func Fn319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, o, e, p, q, f, r int32
	var s int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 390343807729665
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	d = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90885
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if -1 < o {
		f = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90886
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	if e&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = e | 1
	Fn277(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	f = q
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return f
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
func Fn390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, f, l, g, d, n, o, p, q, r, s int32
	var e, t, u int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 683367951499265
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l0 == h {
		goto c
	}
	c = Fn391(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159110
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == f {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159111
	g = 0
	d = Fn3618(m, c, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1) < 2 {
		e = d
		goto b
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return e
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
}
func Fn403(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, f, c, i, j, k, d, l, n, o, g, p int32
	e = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 683196152807425
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 683221922611201
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == e {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j < i {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159070
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159072
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = base.B2i32(k+l == n-o)
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 48
	return g
a:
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
	return 0
}
func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, e, n, o, p, q int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 111202
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = c | 1
	Fn503(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111203
	j = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111204
	d = Fn476(m, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111205
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn507(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = Fn476(m, l1, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return e
	}
a:
	return 0
}
func Fn915(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, c, l, n, d, o, e, p, q, f, r, g int32
	var s, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146618
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	l = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if l&c != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146619
	d = Fn536(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn24916(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn919(m, e, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146622
	f = Fn537(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146623
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn24891(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn919(m, g, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn922(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, d, o, e, p, q, f, r, g int32
	var s, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146601
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	l = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if l&c != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146602
	d = Fn536(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn24916(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn24972(m, l0, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146605
	f = Fn537(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146606
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn24891(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146607
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn24972(m, l0, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = u
		m.G0 = b + 32
		return l0
	}
a:
	return 0
}
func Fn928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, e, k, l, d, c, n, o, p, q, r, f int32
	var s, t int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 147178
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if k&e != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147179
	if l0 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147180
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn515(m, l1, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147181
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = Fn24758(m, c, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147182
	q = Fn737(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	f = 1
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return f
a:
	return 0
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
b:
	f = 0
	goto e
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, i, d, e, f, g, j, k, l, n, o, p, q int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121118
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121119
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d <= 0 {
		goto b
	}
	e = (l2 + 15) & -4
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121121
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	j = Fn1062(m, f, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121122
	l = Fn2054(m, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return l
b:
	Fn22930(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
}
func Fn1187(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, l, f, d, e, c, n, g, o, p, q int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154191
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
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
	f = 0
	d = f
	e = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154193
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154194
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+d))) = 0
	g = d + 4
	if g != 16 {
		d = g
		e = e + 1
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
a:
	return
e:
	Fn22930(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
}
func Fn1454(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, d, f, n, e, g, o, p, q int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 113140
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn22911(m, 82560744)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113141
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1451(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113143
	if d == 0 {
		goto b
	}
	Fn1220(m, d, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113145
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	Fn1220(m, e, g)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return c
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
func Fn1572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, c, o, p, q int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2885
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+68))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = Fn1585(m, l0, g, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return o
b:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	c = n
	goto c
a:
	return 0
}
func Fn1604(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, o, p, q, d, r int32
	var s, t, u int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == e {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56539
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+128))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return o + (j - i)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56540
	d = Fn22911(m, 82571424)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56541
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn1605(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56542
	Fn22925(m, d)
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
func Fn1707(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, d, r, h, i, j, e, f, g, s, t int32
	var k, l, u, v, w int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 274
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 275
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = Fn22907(m, 82491784, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h < 1 {
		goto c
	}
	i = 13
	j = -2
	e = (d + i) & j
	f = (c + i) & j
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 276
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= g {
		goto e
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	k = 2
	l = g + 1
	if h != l {
		e = e + k
		f = f + k
		g = l
		goto d
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return d
e:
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
a:
	return 0
}
func Fn1741(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, h, i, c, p, q, j, k, d, e, r, s, f, l int32
	var t, g, u int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		g = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 341
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= p {
		goto d
	}
	g = 0
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	m.G0 = b + 32
	return g
e:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 0
	k = j
	d = (c + 13) & -2
	e = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 342
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= e {
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	f = k*31 + s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 341
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = e + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < t {
		k = f
		d = d + 2
		e = l
		goto f
	}
	g = f
	goto a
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
func Fn1797(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, e, i, c, j, k, l, n, o, p, q, d, r int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137876
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+128))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return o + (i - j)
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137877
	d = Fn22911(m, 82571424)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137878
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137879
	Fn22925(m, d)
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
func Fn1845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, f, c, d, g, e, h, i, j, o, p, q, r, s int32
	var t, u, k, v int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13361643257857
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 <= d {
		k = f
		goto c
	}
	if 1073741822 < d {
		j = 2147483647
		goto d
	}
	g = d << 1
	if l1 < g {
		goto e
	}
	e = l1
f:
	h = 5
	if h < e {
		goto g
	}
	i = h
h:
	j = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = Fn3637(m, c, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = u
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = k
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
e:
	e = g
	goto f
g:
	i = e
	goto h
a:
	return
}
func Fn1854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, e, k, l, d, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 < f {
		goto b
	}
	if l2 < l1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i < l2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3167
	c = Fn22911(m, 82575928)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3168
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1587(m, c, e, l1, l2-l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3169
	d = Fn22911(m, 82571680)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3170
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3171
	Fn22925(m, d)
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
func Fn1877(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -18
	return base.B2i32(uint32(a+-293) < 7396) & base.B2i32(uint32(a+-777) < 4294966836) & (base.B2i32(uint32(a+-1395) < 4294966704) & base.B2i32(uint32(a+-1807) < 4294966886)) & (base.B2i32(uint32(a+-2185) < 4294966920) & base.B2i32(uint32(a+-2239) < 4294967246)) & (base.B2i32(uint32(a+-2269) < 4294967268) & base.B2i32(uint32(a+-2285) < 4294967290)) & (base.B2i32(uint32(a+-3077) < 4294966506) & base.B2i32(uint32(a+-3097) < uint32(b))) & (base.B2i32(uint32(a+-4239) < 4294966170) & base.B2i32(uint32(a+-4311) < 4294967228)) & (base.B2i32(uint32(a+-4393) < 4294967216) & base.B2i32(uint32(a+-4543) < 4294967148)) & (base.B2i32(uint32(a+-4681) < 4294967162) & base.B2i32(uint32(a+-5673) < 4294966306)) & (base.B2i32(uint32(a+-6291) < 4294966684) & base.B2i32(uint32(a+-6457) < 4294967132)) & (base.B2i32(uint32(a+-6783) < 4294966974) & base.B2i32(uint32(a+-6843) < 4294967244)) & (base.B2i32(uint32(a+-6891) < 4294967250) & base.B2i32(uint32(a+-6911) < uint32(b))) & base.B2i32(uint32(a+-7685) < 4294966524)
}
func Fn1888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, d, n, o, p, q, c, r, s, t, e, f, g, u int32
	var v, h, i, j, w int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20879
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20880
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
b:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-2155) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20880
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	e = q
	f = l1
	g = d
e:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	m.G0 = b + 32
	h = e & 255
	if h != 0 {
		goto f
	}
	i = -1
g:
	if h == v {
		goto h
	}
	j = i
i:
	return j
d:
	c = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20880
	if c == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = s
	f = c
	g = t
	goto e
a:
	return 0
f:
	i = 1
	goto g
h:
	j = u
	goto i
}
func Fn2084(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20846
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, c, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20849
	if c != 0 {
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
	d = Fn1752(m, c, 0, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20851
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = Fn1573(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 48
	return p
}
func Fn2085(m *base.Module, l0 int64) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o, p, q, r int32
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20852
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20853
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, c, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20854
	d = Fn1751(m, c, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20856
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	p = Fn1573(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 48
	return p
}
func Fn2094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, o, p, q, c, e, r, s int32
	var f, g int64
	_ = h
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20862
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = b + 12
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l1 != 0 {
		goto b
	}
	c = 0
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 89597312761856
	if c != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 746 {
		c = l1
		e = d
		goto a
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[1]))
		c = o
		e = q
		goto a
	}
d:
	return 0
c:
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	g = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = b + 48
	return base.B2i32(g < f) - base.B2i32(f < g)
}
func Fn2120(m *base.Module, l0 float64, l1 float64) float64 {
	n := m.M
	var e, a, f, b, d, g, h, i, j, k, l, c float64
	var o int32
	e = math.Float64frombits(uint64(0x7ff0000000000000))
	o = *(*int32)(unsafe.Add(n, _consts[1]))
	a = base.F64_abs(l0)
	if base.F64_eq(a, e) != 0 {
		c = e
	} else {
		f = math.Float64frombits(uint64(0x7ff0000000000000))
		b = base.F64_abs(l1)
		if base.F64_eq(b, f) != 0 {
			c = f
		} else {
			if base.F64_gt(a, b) != 0 {
				d = a
			} else {
				d = b
			}
			if base.F64_gt(d, float64(3.273390607896142e+150)) != 0 {
				j = float64(2.409919865102884e-181)
				k = base.F64_mul(a, j)
				l = base.F64_mul(b, j)
				c = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(k, k), base.F64_mul(l, l))), float64(4.149515568880993e+180))
			} else {
				if base.F64_lt(d, float64(3.054936363499605e-151)) == 0 {
					c = base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), base.F64_mul(l1, l1)))
				} else {
					g = float64(4.149515568880993e+180)
					h = base.F64_mul(a, g)
					i = base.F64_mul(b, g)
					c = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(h, h), base.F64_mul(i, i))), float64(2.409919865102884e-181))
				}
			}
		}
	}
	*(*int32)(unsafe.Add(n, _consts[1])) = o
	return c
}
func Fn2183(m *base.Module, l0 int64) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o, p, q, r int32
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 287
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 288
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, c, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 289
	d = Fn1751(m, c, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 291
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	p = Fn1573(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 48
	return p
}
func Fn2228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, b, h, i, c, j, k, d, l, n, o, p, q int32
	_ = f
	e = l2
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i < l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2922
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2923
	if l1 < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(j <= l1) {
		*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+l1<<1))) = uint16(e)
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return
	}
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2919
	d = Fn22911(m, 82571680)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2921
	Fn22925(m, d)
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
func Fn2293(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1421
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1422
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn1944(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1423
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		m.G0 = b + 32
		return l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1424
	d = Fn22911(m, 82573472)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1425
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1426
	Fn22925(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
	return 0
}
func Fn2359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, n, b, c, f, g, h, j, k, l, o, p, q, d, e, r int32
	i = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33882
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l1 == i {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f <= g {
		goto d
	}
	d = c
	e = 1
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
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
	if !(g <= f) {
		d = c
		e = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j < h {
		d = c
		e = f
		goto a
	}
	if h < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33883
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	o = Fn2345(m, l, k, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = q
	e = o * f
	goto a
e:
	d = c
	e = 0 - g
	goto a
b:
	return 0
}
func Fn2362(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, g, h, n, c, o, d, e, p, i, q, r, s, f int32
	var j int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != -2 {
		j = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto c
	}
	f = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	j = f
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 32
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33997
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33998
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o < 1 {
		goto f
	}
	d = 0
	e = (c + 15) & -4
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p != 0 {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33998
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = d + 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i < q {
		d = i
		e = e + 4
		goto g
	}
f:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
func Fn2486(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8082
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82600560)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[14])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8084
	d = Fn22911(m, 82600560)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[15]))
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[11]))
		s = *(*int32)(unsafe.Add(a, _consts[12]))
		t = base.I32_div_s(d-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, _consts[16])) = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn2543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, c, j, k, f, l, d, n, g, o, p, q, r int32
	var s int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16343
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16344
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn2479(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16346
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = Fn3638(m, c, k<<1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16347
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = Fn2476(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16348
	if d == g {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16349
	p = Fn2463(m, d, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return p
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
func Fn2862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, f, l, g, h, n, o, i, p, q, d, r, e, s int32
	var t, c, u, v int32
	var w, x int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == l1 {
		c = f
		goto a
	}
	g = 0
	if l1 == g {
		c = g
		goto a
	}
	h = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = n + o<<3
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(p+-3791) < 4294967294 {
		c = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50170
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(q+-3791) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50171
	e = l1
d:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if w != x {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = base.B2i32(s == t)
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return c
e:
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
	d = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50171
	if d == 0 {
		goto e
	}
	e = d
	goto d
b:
	return 0
}
func Fn2940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, g, k, l, b, h, n, e, o, p, c, q, r, i, j int32
	var s, t int32
	_ = k
	d = l0
	f = l1
	g = l2
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if g|f|l3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54974
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54975
	if d < 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o <= d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+d<<2)))
	i = h
	j = p
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
	return j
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54976
	c = Fn22911(m, 82624016)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
		*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(g)
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(f)
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = r
		j = c
		goto e
	}
b:
	return 0
}
func Fn2970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, e, d, f, g, h, i, j, k, l, n, o, p, q int32
	var r, c, u int32
	s = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 236704237617152
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l1 == s {
		Fn22909(m)
		a = m.M
		u = m.ExcPending
		if u != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		if d&255 == f {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
			i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
			if h == i {
				l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
				n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
				if l == n {
					q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
					c = base.B2i32(r < q) - base.B2i32(q < r)
				} else {
					o = base.I32_extend8_s(l)
					p = base.I32_extend8_s(n)
					c = base.B2i32(p < o) - base.B2i32(o < p)
				}
			} else {
				j = base.I32_extend8_s(h)
				k = base.I32_extend8_s(i)
				c = base.B2i32(k < j) - base.B2i32(j < k)
			}
		} else {
			g = base.I32_extend8_s(f)
			c = base.B2i32(g < d) - base.B2i32(d < g)
		}
		*(*int32)(unsafe.Add(a, _consts[1])) = e
		m.G0 = b + 16
		return c
	}
}
func Fn2980(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, e, d, j, k, f, c, l int32
	var n, o, p, q, g int64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 228268921847809
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto a
	}
	j = int32(*(*int16)(unsafe.Add(a, uint32(d)+14)))
	k = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53150
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[1])) = e
		n = int64(*(*int8)(unsafe.Add(a, uint32(c)+8)))
		o = int64(*(*int8)(unsafe.Add(a, uint32(c)+9)))
		p = int64(*(*int8)(unsafe.Add(a, uint32(c)+10)))
		q = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
		m.G0 = b + 32
		g = q + (o*60000000000 + n*3600000000000 + p*1000000000)
		return k<<6 + f<<11 + j ^ f&-2048 ^ base.I32_wrap_i64(int64(uint64(g)>>32)^g)
	}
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
func Fn3042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, g, c, n, o, p, h, q, r, s, f, t, u, i int32
	var j, v, d, e, w int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 == l1 {
		d = g
		e = c
		goto a
	}
	if l1 != 0 {
		goto c
	}
	d = 0
	e = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return d
d:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = o + p<<3
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q&-2 != 3792 {
		d = n
		e = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50346
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if s&-2 != 3792 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50347
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = l1
	j = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = base.B2i32(r == v)
	e = j
	goto a
e:
	f = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50347
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = f
	j = u
	goto f
b:
	return 0
}
func Fn3086(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var i, j, b, k, d, l, e, n, c, o, p, q, f, g, h, r int32
	var s, t int32
	var u int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53710
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53712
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
b:
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l << 3
	n = *(*int32)(unsafe.Add(a, uint32(d+e)+16))
	if uint32(n+-3803) < 4294967292 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53712
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	f = l1
	g = d
	h = e
e:
	r = *(*int32)(unsafe.Add(a, uint32(g+h)+108))
	u = m.T0[r].(func(*base.Module, int32) int64)(m, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return u
d:
	c = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53712
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	f = c
	g = q
	h = p << 3
	goto e
a:
	return 0
}
func Fn3166(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, e, c, j, k, l, n, o, p, q, r, s, t int32
	var u, v, f, g int32
	_, _, _, _ = h, l, o, q
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if e == 39 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53306
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53307
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53308
	l = Fn1586(m, c, 39)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53309
	o = Fn1586(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53310
	q = Fn1586(m, c, 39)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53311
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = s
	g = u
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 32
	return f
b:
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	f = v
	g = d
	goto c
a:
	return 0
}
func Fn3397(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, d, o, p, q, r int32
	var s int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90964
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if h&1 != 0 {
		goto b
	}
	Fn3279(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90965
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90966
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+140))
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90968
	p = Fn3398(m, l0, d, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	s = base.I32_div_s(d+p+6, int32(7))
	return base.I64_extend_i32_s(s)
}
func Fn3413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, k, d, c, l, n, o, p, q, r, s int32
	var f, t, u int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3268
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn3420(m, l0, j+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3269
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3270
	if d < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= d {
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s + f
	m.G0 = b + 32
	return f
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
func Fn3428(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, p, b, G, q, e, H, c, r, g, I, s, h, t, J int32
	var u, v, K, L, i, j, w, N, O, f, P, Q, d, x, k, R int32
	var y, l, z, S, A, B, T, U, n, o, C, V, W, D, X, Y int32
	var Z int32
	var aa, ab int64
	_, _ = E, P
	E = 0
	F = m.G0
	p = 32
	b = F - p
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 830766934130689
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	q = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	H = m.G0
	c = H - p
	m.G0 = c
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c + q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if e != 0 {
		goto d
	}
	i = 0
	j = g
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193429
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	N = Fn3430(m, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193430
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	P = 0
	Q = m.G0
	d = Q - 32
	m.G0 = d
	x = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	if f != 0 {
		goto e
	}
	n = 0
	o = k
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193431
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	V = Fn3430(m, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193432
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	X = Fn3430(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = Z
	m.G0 = b + 32
	return X ^ (V ^ (n ^ (N ^ i)))
d:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I < 1 {
		i = r
		j = g
		goto b
	}
	s = 1
	h = (e + 19) & -8
	t = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 904
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 905
	J = Fn2088(m, aa)
	a = m.M
	u = J + s*31
	v = t + 1
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v < K {
		s = u
		h = h + 8
		t = v
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = u
	j = L
	goto b
a:
	return 0
e:
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if R < 1 {
		n = x
		o = k
		goto c
	}
	y = 1
	l = (f + 19) & -8
	z = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 904
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	ab = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 905
	S = Fn2088(m, ab)
	a = m.M
	A = S + y*31
	B = z + 1
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B < T {
		y = A
		l = l + 8
		z = B
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = A
	o = U
	goto c
}
func Fn3491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, e, o, f, p, c, q, r, s, g, t int32
	var u, v, h, d, w int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3376
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = -1
	o = *(*int32)(unsafe.Add(a, uint32(n+l<<3)+116))
	f = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f < 1 {
		d = e
		goto b
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3377
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	g = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3378
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = Fn3990(m, l1, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	d = c
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = b + 32
	return d
a:
	return 0
c:
	d = e
	goto b
e:
	h = c + 1
	if f != h {
		c = h
		goto d
	}
	goto c
	goto c
}
func Fn3548(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, o, p, q, f, r, e int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 251556234526721
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	d = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58572
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	e = Fn22911(m, 82651432)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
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
func Fn3556(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, e, o, p, q, c, g, r, f int32
	var s, t, u, v, w, x, y int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 410555923824641
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+104))
	e = m.T0[n].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(c+-1497) < 6794)&base.B2i32(uint32(c+-1509) < 4294967294)&(base.B2i32(uint32(c+-3969) < 4294964840)&base.B2i32(uint32(c+-4347) < 4294966920))&base.B2i32(uint32(c+-6365) < 4294965282)&(base.B2i32(uint32(c+-7025) < 4294966638)&base.B2i32(uint32(c+-8289) < 4294966034)) != 0 {
		f = e
		goto c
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
	f = g
c:
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+116))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = x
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
func Fn3632(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, d, g, r, h, i, e, f, c, s, j, t, u, k int32
	var l, v, w, n, o, x, y int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r < d {
		n = d
		o = g
		goto b
	}
	h = 0
	i = 1
	e = h
	f = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3337
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3338
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= f {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3339
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	t = Fn3988(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = t + i*31
	l = f + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l < v {
		i = k
		e = e + 4
		f = l
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = k
	o = w
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return n
e:
	Fn22930(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
a:
	return 0
}
func Fn3672(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, d, b, h, B, i, C, e, f, j, g, c, D, k, l int32
	var n, o, p, q, r, s, t, u, v, w, E, x, y, F, G int32
	z = 0
	A = m.G0
	d = 32
	b = A - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = B + 31
	C = base.I32_div_s(i, d)
	if i < d {
		x = h
		y = z
		goto b
	}
	e = 0
	f = e
	j = e
	g = e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4420
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4421
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= g {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4422
	l = 4
	n = 1431655765
	o = int32(uint32(k)>>1)&n + k&n
	p = 858993459
	q = int32(uint32(o)>>2)&p + o&p
	r = 117901063
	s = int32(uint32(q)>>(uint(l)%32))&r + q&r
	t = 983055
	u = int32(uint32(s)>>8)&t + s&t
	v = int32(uint32(u)>>16) + u&31 + j
	w = g + 1
	if C != w {
		f = f + l
		j = v
		g = w
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = E
	y = v
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = x
	m.G0 = b + 32
	return y
e:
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
a:
	return 0
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, d, c, h, i, j, k, e, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == f {
		goto b
	}
	if l2 < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87086
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87087
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h <= l2 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l2<<2)))
	e = i + 1
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	m.G0 = b + 32
	return e
a:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87088
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87089
	if l2 < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= l2 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l2<<2)))
	e = k
	goto e
d:
	return 0
}
func Fn3716(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17905718657024
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82655648)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4170
	h = Fn22911(m, 82655904)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4171
	j = Fn22911(m, 82656160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4172
	l = Fn22911(m, 82656416)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4173
	o = Fn22911(m, 82656672)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4174
	q = Fn22911(m, 82656928)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[27])) = q
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn4073(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, d, n, g, o, p, q, c, r, s, h, i int32
	var t, u, e, v int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		c = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3700
	d = Fn22911(m, 82672904)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	c = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3701
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(h+-921) < 4294967271 {
		goto d
	}
	i = h + -898
	if 20 < uint32(i) {
		e = c
		goto b
	}
	if int32(1)<<(uint(i)%32)&1997215 == 0 {
		e = c
		goto b
	}
d:
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	m.G0 = b + 32
	return e
a:
	return 0
}
func Fn4134(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, o, p, q, d, r int32
	var s, t int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 155465
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	Fn4135(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + 1
	m.G0 = b + 32
	return i
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155466
	d = Fn22911(m, 82670264)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155467
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155468
	Fn22925(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4138(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, o, p, q, d, r int32
	var s, t int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 155478
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	Fn4135(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + -1
	m.G0 = b + 32
	return n
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155479
	d = Fn22911(m, 82670264)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155480
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155481
	Fn22925(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, r, f, s, g, e int32
	var t, u, d, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53718
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn3975(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if base.B2i32(uint32(o+-1) < 2) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53719
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-1) < 2 {
		d = c
		goto b
	}
	f = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
c:
	g = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == g {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53720
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = Fn4197(m, e, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn4947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, f, c, p, q, i, g, j, r, h, s, t, k, l int32
	var u, v, w, d, e int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l1 == n {
		d = f
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = p + q<<3
	g = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(g+-1019) < 8 {
		goto b
	}
	j = g + -1049
	if 5 < uint32(j) {
		goto d
	}
	if int32(1)<<(uint(j)%32)&51 != 0 {
		goto b
	}
d:
	if uint32(g+-1053) < 4294967294 {
		d = f
		e = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39203
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if 4294967293 < uint32(r+-1053) {
		k = l1
		l = c
		goto e
	}
	h = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39204
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = h
	l = t
e:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(k)+28)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	d = base.B2i32(u == v)
	e = l
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return d
b:
	d = 0
	e = c
	goto a
f:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn5020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, p, q, r, e int32
	var s, t, u, v int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3571
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82590736)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3572
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3573
	d = Fn5014(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3574
	l = Fn5018(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3575
	o = Fn5008(m, d, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3574
	q = Fn5018(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3576
	e = Fn5016(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = Fn1573(m, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
}
func Fn5051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, e, h, i, j, c, k, l, n, o, p, q, r int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39934605918210
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9299
	if l3 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9301
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	h = Fn4900(m, l3, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn4898(m, l3, e, l1-h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9303
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+116))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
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
func Fn5117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3811
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82732056)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3812
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3813
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = Fn1707(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3814
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3815
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn1707(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3816
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn5088(m, c, d, e, l2, l3, l4, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return c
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
func Fn5236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, i, d, j, c, e, f, k, g, p, q, l, h, r int32
	var s int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if d < j {
		h = n
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = d * (l1 >> 7)
	f = (c+13)&-2 + e<<1
	k = d
	g = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8806
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8807
	if e < 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= g {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if q != 0 {
		goto f
	}
	l = k + -1
	if l != 0 {
		f = f + 2
		k = l
		g = g + 1
		goto d
	}
	h = 0
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
	return h
b:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = 1
	goto a
c:
	return 0
}
func Fn5269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, d, x int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38661
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38662
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+104))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38664
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38666
	q = Fn1919(m, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn1917(m, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = b + 32
	if u != 0 {
		goto c
	}
	d = -1
d:
	return d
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
	d = 1
	goto d
}
func Fn5314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, d, k, e, l, n, o, p, c, q, r int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38639
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = Fn25522(m, 82734240)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = Fn3849(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38640
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn3469(m, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38642
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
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
	o = Fn3896(m, d, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38643
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 82734496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
}
func Fn5368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, e, d, j, k, l, f, n, o, p, q, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 537240279187458
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125088
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	f = m.T0[l].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return r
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
	return 0
}
func Fn5384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, e, d, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	var u float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 832953072484354
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == f {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193939
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+104))
	u = m.T0[k].(func(*base.Module, int32, int32) float64)(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193941
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	q = m.T0[p].(func(*base.Module, int32, float64) int32)(m, c, u)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return q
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
func Fn5929(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, d, l, n, g, e, o, p, f, q, r, h int32
	var s, t int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105386
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	l = Fn5574(m, d, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
d:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105388
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto b
	}
	o = Fn5576(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105390
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	q = Fn5576(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	h = 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return h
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
	h = 1
	goto e
a:
	return 0
}
func Fn5964(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96833
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = d | 1
	Fn5894(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[29]))
	if c == i {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	if c != o {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l1
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return
c:
	return
}
func Fn5989(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 69077
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 69078
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = Fn1702(m, l0, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 69079
	d = Fn1917(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	switch d + -114 {
	case 0:
		c = 89353244
		goto b
	case 1, 2:
		goto d
	case 3:
		goto e
	default:
	}
	if d == 108 {
		goto f
	}
d:
	c = 89353252
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = b + 32
	return l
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
f:
	c = 89353256
	goto b
e:
	c = 89353248
	goto b
}
func Fn6252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, e, q, f, g, d, r, s, t, h int32
	var u, v, w, x, y, z, A, B, C int32
	var i, j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678776631459844
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = Fn22911(m, 82798552)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158042
	if l1 != 0 {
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
	e = Fn6753(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158043
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	h = 2048
	u = base.I32_div_s(c-t, h)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(d)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = base.I32_div_s(c-w, h)
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = C
	m.G0 = b + 32
	return c
}
func Fn6273(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, c, k, d, l, n, o, p, g, q, r, f int32
	var s, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157885
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157886
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, k+-1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157889
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-6771) {
		f = d
		goto b
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		f = g
		goto b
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
b:
	s = Fn6211(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157890
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = e
	goto b
a:
	return 0
}
func Fn6275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, e, q, f, g, d, r, s, t, h int32
	var u, v, w, x, y, z, A, B, C int32
	var i, j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678750861656068
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = Fn22911(m, 82799608)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158036
	if l1 != 0 {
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
	e = Fn6753(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158037
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	h = 2048
	u = base.I32_div_s(c-t, h)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(d)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = base.I32_div_s(c-w, h)
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = C
	m.G0 = b + 32
	return c
}
func Fn6621(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194154
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83119808)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn13869(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194156
	Fn13873(m, c, float64(-4), float64(10))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194157
	d = float64(0)
	Fn13873(m, c, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194158
	Fn13873(m, c, float64(4), float64(10))
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6622(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194159
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83119808)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn13869(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194161
	Fn13873(m, c, float64(-4), float64(-10))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194162
	Fn13873(m, c, float64(4), float64(-10))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194163
	d = float64(0)
	Fn13873(m, c, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6623(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194164
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83119808)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194165
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn13869(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194166
	Fn13873(m, c, float64(-10), float64(-4))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194167
	d = float64(0)
	Fn13873(m, c, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194168
	Fn13873(m, c, float64(-10), float64(4))
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6624(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194169
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83119808)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194170
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn13869(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194171
	Fn13873(m, c, float64(10), float64(-4))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194172
	d = float64(0)
	Fn13873(m, c, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194173
	Fn13873(m, c, float64(10), float64(4))
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, e, n, o, p, q, r int32
	var s, t float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194012
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = Fn6696(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194013
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194015
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)+24))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+228))
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194016
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194017
	t = *(*float64)(unsafe.Add(a, uint32(e)+24))
	o = Fn12063(m, base.F64_sub(s, t))
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return o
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
func Fn6744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, l, n, o, e, p, q, r int32
	var s, t, u, v int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 805229058588674
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn4163(m, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-5063) < 2 {
		e = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187485
	if c != 0 {
		goto c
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
c:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+140))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	m.G0 = b + 32
	return t
}
func Fn6745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, l, n, o, e, p, q, r int32
	var s, t, u, v int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 805246238457858
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn4163(m, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187487
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-5063) < 2 {
		e = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187489
	if c != 0 {
		goto c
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
c:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+180))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	m.G0 = b + 32
	return t
}
func Fn6758(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n int32
	var e, o, p float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	if base.F64_eq(e, float64(2.2250738585072014e-308)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190803
	c = Fn22911(m, 83102656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190805
	o = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_mul(base.F64_add(e, p), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = o
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190806
	d = Fn22911(m, 82591976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190807
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190808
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
func Fn6760(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n int32
	var e, o float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	e = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	if base.F64_eq(e, float64(2.2250738585072014e-308)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190814
	c = Fn22911(m, 83102656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190815
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_mul(base.F64_add(e, o), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(0)
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190816
	d = Fn22911(m, 82591976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190817
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190818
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
func Fn6800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, c, o, p, d, q, r int32
	var s, t, u int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192106
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192107
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+204))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
		o = *(*int32)(unsafe.Add(a, _consts[11]))
		p = *(*int32)(unsafe.Add(a, _consts[12]))
		d = 2048
		q = base.I32_div_s(l0-p, d)
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
		r = *(*int32)(unsafe.Add(a, _consts[11]))
		s = *(*int32)(unsafe.Add(a, _consts[12]))
		t = base.I32_div_s(l0-s, d)
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = u
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn6894(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, e, f, l, g, d, n, o, p, q, r int32
	_, _ = h, l
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 193457
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	c = Fn22911(m, 82804048)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193459
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 831552913145857
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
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
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn6896(m, c, f, e, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 48
	return c
}
func Fn6899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, e, f, g, h, i, j, k, q, r int32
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 812968589656072
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = Fn22911(m, 82803536)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189285
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn6895(m, d, k, j, i, h, g, f, l1, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = r
		m.G0 = b + 48
		return d
	}
a:
	return 0
}
func Fn6900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, e, f, g, h, i, j, k, q, r int32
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 812977179590664
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = Fn22911(m, 82803536)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189287
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn6895(m, d, k, j, i, h, g, l1, f, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = r
		m.G0 = b + 48
		return d
	}
a:
	return 0
}
func Fn6953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, o, p, q, c, e, r, f, s int32
	var g int32
	_ = h
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 182157
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = b + 12
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l1 != 0 {
		goto b
	}
	c = 0
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 782311113097216
	if c != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-7203) {
		c = l1
		e = d
		goto a
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[1]))
		c = o
		e = q
		goto a
	}
d:
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = b + 48
	return base.B2i32(g < f) - base.B2i32(f < g)
}
func Fn6966(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, f, n, e, d, o, p, q int32
	var r, s float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 818272874266625
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190521
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if l&-2 == 4280 {
		e = c
		goto c
	}
	f = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	e = f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190522
	d = Fn22911(m, 83039216)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190523
	r = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = r
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return d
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
	return 0
}
func Fn7037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, c, n, o, d, p, q, r int32
	var s, t int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 204817
	if l1 != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		c = 0
		n = *(*int32)(unsafe.Add(a, _consts[11]))
		o = *(*int32)(unsafe.Add(a, _consts[12]))
		d = 2048
		p = base.I32_div_s(l0-o, d)
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
		q = *(*int32)(unsafe.Add(a, _consts[11]))
		r = *(*int32)(unsafe.Add(a, _consts[12]))
		s = base.I32_div_s(l0-r, d)
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = t
		m.G0 = b + 32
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
func Fn7087(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, e, j, c, k, l, n, o, p, q, r, d, s, f int32
	var g, t int32
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208555
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+124))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = o
	g = q
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 48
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208556
	r = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 895728314482689
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d == r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = s
	g = e
	goto d
b:
	return 0
}
func Fn7265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, c, n, d, o, e, p, q, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203864
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+184))
	c = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203866
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn7263(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203867
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn7264(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203868
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn7266(m, l0, l1, d, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = r
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn7278(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, c, n, d, o, e, p, q, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 204074
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204075
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+184))
	c = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204076
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn7276(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn7277(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204078
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn7279(m, l0, l1, d, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = r
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn7297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, c, n, d, o, e, p, q, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203809
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203810
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+184))
	c = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203811
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn7295(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn7296(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203813
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn7298(m, l0, l1, d, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = r
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn7928(m *base.Module) {
	a := m.M
	var l, n, b, o, c, p, e, q, f, g, d, h, i, j, k, r int32
	var s float64
	_ = l
	l = 0
	n = m.G0
	b = n - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 443545567625216
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	c = Fn22907(m, 82492040, 7)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4616189618054758400
	e = 16
	*(*int64)(unsafe.Add(a, uint32(b+e))) = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4611686018427387904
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
	*(*int32)(unsafe.Add(a, _consts[35])) = c
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 80
	return
}
func Fn7948(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, e, c, o, p, q, r, f, s, g int32
	var t, h, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 425356381126657
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto a
	}
	l = Fn3474(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99038
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	c = Fn3618(m, e, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99041
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967293 < uint32(r+-5681) {
		g = c
		goto d
	}
	f = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	g = f
d:
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if t != 0 {
		h = 1
		goto e
	}
c:
	h = 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return h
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
func Fn8467(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, d, j, k, l, n, e, o, p, c, q, r int32
	var s int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 66678
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if j&d != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	if l0 != l {
		goto c
	}
	e = 89353408
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	m.G0 = b + 32
	return p
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66679
	c = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66680
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66681
	Fn22925(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[38]))
	if l0 != n {
		goto e
	}
	e = 89353404
	goto d
}
func Fn8469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, d, o, e, p, f, q, c, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 66682
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66683
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	j = Fn1702(m, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66684
	l = Fn1702(m, l1, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if j != l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66685
	d = 89436900
	o = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if o&1 == 0 {
		f = d
		goto b
	}
	c = d
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return r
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
a:
	return 0
b:
	Fn5900(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = f
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66686
	e = 89436896
	p = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if p&1 != 0 {
		c = e
		goto c
	}
	f = e
	goto b
}
func Fn8518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, d, l, e, f, n, o, p, g, q, h, r int32
	var s, t int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 445078870949889
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == i {
		goto a
	}
	d = Fn3826(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = d
d:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-2153) < 2 {
		h = f
		goto e
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	h = g
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	s = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	m.G0 = b + 32
	return s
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103629
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103631
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	f = e
	goto d
b:
	return 0
}
func Fn8564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, f, g, h, c, d, p, q, i, j, r, k, l, e int32
	var s, t, u, v int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if 31 < uint32(l1) {
		goto b
	}
	if l1 == 0 {
		k = n
		l = f
		goto c
	}
	g = 0
	h = g
	c = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82332
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto e
	}
	p = Fn8563(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = int32(int64(p<<(uint(c)%32)) | int64(h))
	j = c + 1
	if l1 != j {
		h = i
		c = j
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = i
	l = r
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return k
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82333
	e = Fn22911(m, 82573472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82335
	Fn22925(m, e)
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
func Fn9250(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q int32
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 60966
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82905224)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 60967
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn9247(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 60968
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 193118909497344
	Fn9043(m, c, 1, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9294(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q int32
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 61138
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82907048)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn9293(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 193118909497344
	Fn9043(m, c, 1, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9462(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, l, d, c, n, o, p, q, r, g int32
	var s, t int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110076
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[39]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = f | 1
	Fn9463(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110078
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == l {
		goto b
	}
	c = Fn5061(m, d, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110079
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110080
	o = Fn5018(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		g = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110081
	q = Fn5012(m, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return g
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
func Fn9656(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, e, o, f, g, h, p, q int32
	var i int64
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 464861490315269
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = Fn22911(m, 82921800)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108235
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = e | 1
	Fn9604(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108236
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn9643(m, c, d, h, g, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9657(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, o, e, f, g, h, p, q int32
	var i int64
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 464874375217157
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = Fn22911(m, 82921800)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = d | 1
	Fn9604(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108239
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn9643(m, c, h, g, f, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, f, d, l, g, n, o, e, p, q int32
	var r, s, t float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 464887260119041
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto d
	}
	f = 108245
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = c
f:
	n = Fn9634(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return e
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
g:
	r = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(r, float64(0)) != 0 {
		e = l1
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	if base.F64_ne(s, float64(0)) != 0 {
		e = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108242
	t = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	d = Fn9633(m, c, t)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108244
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	g = d
	goto f
d:
	if l1 != 0 {
		goto g
	}
	f = 108241
	goto e
a:
	return 0
}
func Fn9829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l, n, o, p int32
	var q float64
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185438
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82930640)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185439
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 185440
	Fn12995(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = q
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, e, l, n, o int32
	var d int64
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 581985248477186
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 135502
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 82922584)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135505
	l = Fn9684(m, l1, c, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 48
		return l
	}
a:
	return 0
}
func Fn9910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, e, l, n, o int32
	var d int64
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 582500644552706
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 135622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 82922584)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135625
	l = Fn9684(m, l1, c, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 48
		return l
	}
a:
	return 0
}
func Fn9938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l, n, o, p int32
	var q float64
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185492
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82936664)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185493
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 185494
	Fn12995(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = q
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, e, l, n, o int32
	var d int64
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 580567909269506
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 135172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 82922584)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135175
	l = Fn9684(m, l1, c, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 48
		return l
	}
a:
	return 0
}
func Fn10023(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64) {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135791
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = Fn13684(m, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135793
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	c = Fn13685(m, d, float64(70))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135794
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135795
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135796
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+120))
	m.T0[l].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return
	}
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
func Fn10156(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, c, u int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 300334178107392
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if g&1 != 0 {
		goto c
	}
	Fn10151(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 69928
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	j = Fn1736(m, l0, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 69929
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	n = Fn1736(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	c = p
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 16
	return c
a:
	return 0
d:
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	c = t
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	c = s
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 69930
	q = Fn5742(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto b
}
func Fn10309(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var k, l, b, n, d, c, o, f, p, g, q, e, r, s, t, h int32
	var i, j, u, v, w, x int32
	var y float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 701252195319809
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == k {
		goto b
	}
	c = Fn3618(m, d, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p << 3
	q = *(*int32)(unsafe.Add(a, uint32(f+g)+16))
	if 4294967267 < uint32(q+-1926) {
		h = c
		i = f
		j = g
		goto c
	}
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	h = e
	i = t
	j = s << 3
c:
	u = *(*int32)(unsafe.Add(a, uint32(i+j)+132))
	y = m.T0[u].(func(*base.Module, int32, int32) float64)(m, h, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = b + 32
	return y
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
	return float64(0)
}
func Fn10320(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, j, c, k, l, n, o, p, d, q, r, s int32
	var e, t, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162802
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = Fn10318(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162803
	c = Fn10321(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[50]))
	if c == l {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162805
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162806
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+16))
	f = base.F64_add(e, base.F64_add(t, float64(20)))
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return f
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
func Fn10322(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, j, c, k, l, n, o, p, d, q, r, s int32
	var e, t, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162807
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = Fn10318(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162808
	c = Fn10323(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[50]))
	if c == l {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162811
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+16))
	f = base.F64_add(e, base.F64_add(t, float64(20)))
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return f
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
func Fn10349(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, e, n, o, p int32
	var q, r float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 700650899898369
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+128))
	q = m.T0[k].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163135
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn13895(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163136
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		r = *(*float64)(unsafe.Add(a, uint32(e)+8))
		m.G0 = b + 32
		return base.F64_add(r, base.F64_add(base.F64_add(q, float64(4)), float64(8)))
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
	return float64(0)
}
func Fn10363(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, h, b, i, d, e, j, c, k, l, n, o, g, p, q int32
	var r, s float64
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 800663508353026
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	e = Fn13895(m, d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186421
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+128))
	r = m.T0[n].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186422
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e != g {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		s = *(*float64)(unsafe.Add(a, uint32(e)+8))
		m.G0 = b + 32
		return base.F64_add(base.F64_add(r, s), float64(8))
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
	return float64(0)
}
func Fn10434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, e, c, f, g, l, n, o, h, p, q, r, i, j int32
	var s int32
	d = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == d {
		i = e
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158380
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158381
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn12457(m, f, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158382
	n = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if n&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158383
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	p = Fn7004(m, g, l1, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = r
	j = p
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
	return j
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
a:
	return 0
}
func Fn10435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, e, c, f, g, l, n, o, h, p, q, r, i, j int32
	var s int32
	d = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == d {
		i = e
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158384
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158385
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn12457(m, f, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158386
	n = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if n&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158387
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	p = Fn7004(m, g, l1, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = r
	j = p
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
	return j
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
a:
	return 0
}
func Fn10641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, k, l, n, c, o, d, e, p, q, r int32
	var f int64
	var s float64
	_, _ = g, s
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 195489731444740
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45517
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+184))
	c = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45518
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22907(m, 82492040, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45519
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = Fn10637(m, l0, l1, c, d, float64(-21), float64(0), e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = r
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, e, j, k, l, n int32
	var o, p, q, r float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 529668251844609
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto b
	}
	o = Fn10842(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123324
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+16))
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123325
	r = *(*float64)(unsafe.Add(a, uint32(c)+32))
	e = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123326
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13485(m, e, base.F64_add(base.F64_add(p, base.F64_add(o, q)), float64(20)), r)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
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
func Fn11152(m *base.Module, l0 int32) float64 {
	a := m.M
	var i, j, b, k, d, l, e, n, o, g, h, f, p, q int32
	var c float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160939
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn11118(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160941
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn12854(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = base.F64_convert_i32_s(o)
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto c
	}
	f = base.I32_trunc_sat_f64_s(c)
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return base.F64_convert_i32_s(f - base.B2i32(f&-2147483647 == 1))
a:
	return float64(0)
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
	if base.F64_gt(c, float64(0)) != 0 {
		goto e
	}
	g = -2147483648
f:
	if base.F64_ne(c, c) != 0 {
		goto g
	}
	h = g
h:
	f = h
	goto d
e:
	g = 2147483647
	goto f
g:
	h = 0
	goto h
}
func Fn11153(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, g, b, h, i, j, c, k, d, l, n, o, p int32
	var q, r, s, f float64
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160927
	q = Fn11149(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160929
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn11123(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160931
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn13616(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160932
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+16))
	f = base.F64_add(q, r)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160933
	s = Fn11119(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = s
		goto d
	}
a:
	return float64(0)
}
func Fn11183(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, g, b, h, i, j, c, k, d, l, n, o, p int32
	var q, r, s, f float64
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163952
	q = Fn11182(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163954
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn11123(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163956
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn13616(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163957
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+16))
	f = base.F64_add(q, r)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163958
	s = Fn11119(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = s
		goto d
	}
a:
	return float64(0)
}
func Fn11251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, c, k, d, e, g, l, n, o, h, p, q int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 674898275991554
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157138
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157139
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157140
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = Fn11798(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157142
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if e == 0 {
		goto a
	}
	n = Fn10681(m, e, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		h = 1
		goto d
	}
c:
	h = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return h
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
	return 0
}
func Fn11303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, c, k, d, e, g, l, n, o, h, p, q int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 673588310966274
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156833
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156834
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156835
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = Fn11798(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156837
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if e == 0 {
		goto a
	}
	n = Fn10681(m, e, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		h = 1
		goto d
	}
c:
	h = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return h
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
	return 0
}
func Fn11704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, f, l, g, h, n, o, i, p, q, d, r, e, c int32
	var s, t int32
	var u, v, w, x int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == l1 {
		c = f
		goto a
	}
	g = 0
	if l1 == g {
		c = g
		goto a
	}
	h = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = n + o<<3
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(p+-6857) < 4294967294 {
		c = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169671
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(q+-6857) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169672
	e = l1
d:
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if u != v {
		c = h
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int64)(unsafe.Add(a, uint32(e)+16))
	c = base.B2i32(w == x)
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return c
e:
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
	d = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169672
	if d == 0 {
		goto e
	}
	e = d
	goto d
b:
	return 0
}
func Fn11786(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, c, l, n, o, p, e, q, r int32
	var s, t, u, v int32
	_, _, _ = f, o, r
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106147
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = Fn11784(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106148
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
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106149
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106150
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106151
	o = Fn1586(m, c, 81)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106152
	e = 3
	q = base.I32_div_s(k+e, e)
	r = Fn1626(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106153
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	m.G0 = b + 32
	return t
}
func Fn11870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, d, j, c, k, e, l, f, n, o, p int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13389
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = Fn11933(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if 254 < l2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13390
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13391
	if d < 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k <= d {
		goto a
	}
	f = l2 + 1
e:
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(f)
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return
b:
	return
a:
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13392
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13393
	e = 0
	if d < e {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= d {
		goto a
	}
	f = e
	goto e
}
func Fn12176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, d, l, c, e, n, o int32
	var p, q, r, s, t, u float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25384
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25385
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
c:
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-2209) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25385
	c = l1
f:
	p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(p, q) != 0 {
		e = 0
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	s = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_ne(r, s) != 0 {
		e = 0
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	u = *(*float64)(unsafe.Add(a, uint32(c)+24))
	e = base.F64_eq(t, u)
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return e
e:
	d = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25385
	if d == 0 {
		goto d
	}
	c = d
	goto f
a:
	return 0
}
func Fn12303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, f, l, g, n, o, p, q, e, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == h {
		e = l0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93441
	c = Fn12302(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93442
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93444
	if d == 0 {
		goto c
	}
	Fn3828(m, d, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		e = c
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	e = c
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return e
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
a:
	return 0
}
func Fn12402(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var n, o, b, p, c, q, f, r, g, d, s, e, h, i, j, k int32
	var l, t, u, v, w, x, y, z, A, B, C, D int32
	var E float64
	_ = n
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 82357
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	c = Fn22907(m, 82492296, 3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 16
	*(*float64)(unsafe.Add(a, uint32(b+f))) = base.F64_promote_f32(l3)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_promote_f32(l2)
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_promote_f32(l1)
	r = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = r - f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	h = s
	i = g
c:
	j = (h + 7) & -8
	k = j + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	E = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float32)(unsafe.Add(a, uint32(e))) = base.F32_demote_f64(E)
	l = i + -1
	if l != 0 {
		e = e + 4
		h = k
		i = l
		goto c
	}
b:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 82358
	x = Fn12382(m, c, l4)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[11]))
		B = *(*int32)(unsafe.Add(a, _consts[12]))
		C = base.I32_div_s(l0-B, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
		D = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, _consts[1])) = D
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn12474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, e, f, o, p, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41065
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41066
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
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-3063) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41066
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = l1
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41068
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	o = Fn3499(m, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return o
d:
	d = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41066
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = d
	goto e
a:
	return 0
}
func Fn12479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, d, j, e, k, l, f, c, n, o, p, q int32
	_ = n
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41210
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, _consts[53]))
	if d&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = d | 1
	Fn12459(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41211
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41212
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = int32(*(*int8)(unsafe.Add(a, uint32(l2)+16)))
	Fn12480(m, l0, l1, e, k, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41214
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	n = Fn3482(m, c, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn12507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, c, i, j, k, l, d, n, f, o, p, b, q, r, e int32
	var s, t, u, v, w int32
	g = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 162526
	d = Fn4163(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 162527
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	f = 0
	if d == f {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(b&16382 != 5790)&(base.B2i32(uint32(b+-1932) < 6351)&base.B2i32(uint32(b+-1951) < 4294967279)&(base.B2i32(uint32(b+-1959) < 4294967290)&base.B2i32(uint32(b+-1981) < 4294967276))&(base.B2i32(uint32(b+-4273) < 4294965010)&base.B2i32(uint32(b+-5788) < 4294965783)))&(base.B2i32(uint32(b+-6557) < 4294966533)&base.B2i32(uint32(b+-6871) < 4294966984))&(base.B2i32(uint32(b+-7203) < 4294966966)&base.B2i32(uint32(b+-7249) < 4294967252))&(base.B2i32(uint32(b+-7453) < 4294967094)&base.B2i32(uint32(b+-7799) < 4294966952))&(base.B2i32(uint32(b+-7805) < 4294967294)&base.B2i32(uint32(b+-7963) < 4294967140))&(base.B2i32(uint32(b+-8211) < 4294967054)&base.B2i32(uint32(b+-8279) < 4294967230))&1 != 0 {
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
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = c + 32
	return
a:
	return
}
func Fn12582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, d, e, k, c, f, l, n, o, p int32
	var q, r, s, t float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113415
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	Fn12578(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113417
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn13484(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113418
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	r = *(*float64)(unsafe.Add(a, uint32(c)+16))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113420
	if e == f {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+32))
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	l = Fn13583(m, e, base.F64_add(s, r), base.F64_add(q, t))
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return l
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
func Fn12660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, c, j, k, l, n, d, o, p, q, r int32
	var s, t, u, v int32
	var w float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 823306575937539
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == g {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+108))
	d = m.T0[n].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, c, f, e, w, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191693
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+152))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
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
func Fn12857(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, h, b, i, c, f, j, k, l, n, o, d, p, g, q, r int32
	var s float64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 808630672687106
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	f = Fn12854(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188275
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188276
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[54]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	d = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188277
	if d != g {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		s = *(*float64)(unsafe.Add(a, uint32(d)+8))
		m.G0 = b + 32
		return s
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
	return float64(0)
}
func Fn12938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, d, n, c, e, o, f, g, p, h, q, r, s, i int32
	var t int32
	var j int64
	_ = q
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 705066126278660
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l1 == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164162
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn1573(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164163
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn12844(m, e, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164165
	if c == h {
		goto b
	}
	q = Fn3413(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	i = s
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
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
a:
	return
}
func Fn12951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, e, n, o, p, q, r, d int32
	var s, t, u, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56663
	c = Fn4163(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-2169) < 14 {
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
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = b + 32
	return
a:
	return
}
func Fn13013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, e, k, l, n, d, o, p, f, q, r int32
	var s, t, u int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 101477
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83080312)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101478
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn12186(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101479
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = Fn13488(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = 0
		o = *(*int32)(unsafe.Add(a, _consts[11]))
		p = *(*int32)(unsafe.Add(a, _consts[12]))
		f = 2048
		q = base.I32_div_s(c-p, f)
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
		r = *(*int32)(unsafe.Add(a, _consts[11]))
		s = *(*int32)(unsafe.Add(a, _consts[12]))
		t = base.I32_div_s(c-s, f)
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = u
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209193
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83081160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209194
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209196
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+192))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[11]))
		q = *(*int32)(unsafe.Add(a, _consts[12]))
		r = base.I32_div_s(c-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 32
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
}
func Fn13053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l, n, o, p, q, r int32
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 175175
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 83081424)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175176
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 752366601109504
	Fn12995(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[11]))
		p = *(*int32)(unsafe.Add(a, _consts[12]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = r
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn13341(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q, r int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56616
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83096920)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56617
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56618
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn12950(m, c, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56620
	if c == 0 {
		goto b
	}
	Fn12952(m, c, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[11]))
		o = *(*int32)(unsafe.Add(a, _consts[12]))
		p = base.I32_div_s(c-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return c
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
func Fn13360(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, b, h, i, d, j, k, l, n, o int32
	var p, q, r, s int64
	e = 0
	f = m.G0
	c = f - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	base.MemoryFill(m, c+24, e, int32(40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25522
	b = Fn22911(m, 83097176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(b-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = c + 64
	return b
}
func Fn13362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, b, g, h, i, j, k, l, n, o int32
	var p, q, r, s int64
	d = 0
	e = m.G0
	c = e - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	base.MemoryFill(m, c+24, d, int32(40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25528
	b = Fn22911(m, 83097176)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(b-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = c + 64
	return b
}
func Fn13399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, g, c, n, o, p, h, q, r, s, f, t, u, i int32
	var j, v, d, e, w int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 == l1 {
		d = g
		e = c
		goto a
	}
	if l1 != 0 {
		goto c
	}
	d = 0
	e = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return d
d:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = o + p<<3
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(q+-2505) < 4294967294 {
		d = n
		e = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32020
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(s+-2505) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32021
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = l1
	j = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = base.B2i32(r == v)
	e = j
	goto a
e:
	f = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32021
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = f
	j = u
	goto f
b:
	return 0
}
func Fn13725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, b, i, c, j, k, l, f, n, d, o, p, q, g, r int32
	var s int32
	var t, u float64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 205256487075842
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+160))
	f = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47791
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn22911(m, 83039216)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47792
	t = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	u = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47793
	p = Fn12190(m, d, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return g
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
func Fn13775(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, d, h, i, j, k, c, l, n, o, p, q, r int32
	var s, t int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191296
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191297
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+212))
	m.T0[j].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191299
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	Fn17817(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191300
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+216))
	m.T0[q].(func(*base.Module, int32))(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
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
a:
	return
}
func Fn13788(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, h, b, i, c, f, j, k, l, n, o, d, p, g, q, r int32
	var s float64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 463989611954178
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	f = Fn12854(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108032
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108033
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	d = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108034
	if d != g {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		s = *(*float64)(unsafe.Add(a, uint32(d)+8))
		m.G0 = b + 32
		return s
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
	return float64(0)
}
func Fn13980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	var p, q, r, s float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186880
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186882
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn13851(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186884
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	r = Fn13850(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186885
	s = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn13485(m, c, base.F64_mul(p, q), base.F64_mul(r, s))
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return c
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
func Fn14094(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64, l7 float64) {
	a := m.M
	var i, j, b, k, l, n, o int32
	var c, d, e, f, g, h float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 210143
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 != 0 {
		goto a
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
a:
	c = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	d = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	e = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	f = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	g = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	h = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210144
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	Fn12016(m, l1, base.F64_add(f, base.F64_add(base.F64_mul(l2, h), base.F64_mul(l3, g))), base.F64_add(c, base.F64_add(base.F64_mul(l2, e), base.F64_mul(l3, d))), base.F64_add(f, base.F64_add(base.F64_mul(l4, h), base.F64_mul(l5, g))), base.F64_add(c, base.F64_add(base.F64_mul(l4, e), base.F64_mul(l5, d))), base.F64_add(f, base.F64_add(base.F64_mul(l6, h), base.F64_mul(l7, g))), base.F64_add(c, base.F64_add(base.F64_mul(l6, e), base.F64_mul(l7, d))))
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn14297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, h, i, j, e, k, c, l, n, o, p int32
	var q float64
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105765
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105766
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+184))
	e = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105767
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = Fn14296(m, l0, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105769
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn14298(m, l0, l1, q)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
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
func Fn14351(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, c, k, d, l, n, o, p, q, r, s int32
	var f, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 57083
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, _consts[56]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = e | 1
	Fn14234(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57084
	c = Fn14276(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57085
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57087
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+112))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	if p != 0 {
		goto d
	}
	f = c
e:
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
d:
	f = r
	goto e
}
func Fn14410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, d, c, l, n, o, p, q, h, r, i, e, s int32
	var t, u, f, v, w int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 518101904916481
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto b
	}
	c = Fn4067(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		f = g
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1) < 2 {
		i = c
		goto d
	}
	h = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		f = n
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120632
	e = Fn2179(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120634
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = Fn2187(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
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
a:
	return 0
}
func Fn14427(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, l, n, o, p, q, r, s, e int32
	var c, t int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 474881649016832
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	d = *(*int32)(unsafe.Add(a, _consts[57]))
	if d&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = d | 1
	Fn14316(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110568
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	k = Fn1714(m, j, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	c = 108
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 16
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110569
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	o = Fn1714(m, n, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = 114
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110570
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	r = Fn1714(m, q, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	e = 0
f:
	c = e
	goto b
e:
	e = 99
	goto f
}
func Fn14717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, c, k, l, n, o, p, h, q, e, r, s int32
	var t, u, v, f, w, x int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 565509753929729
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto c
	}
	c = Fn3383(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131669
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		f = g
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+32))
	if p == 83717536 {
		e = c
		goto d
	}
	h = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		f = l
		goto b
	}
	e = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131670
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+72))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = b + 32
	return f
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
}
func Fn14912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n int32
	var o, p, q, r, e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 123469
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn14913(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123470
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123471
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
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123472
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123473
	q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	r = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 123474
	e = float64(10)
	Fn13485(m, d, base.F64_add(base.F64_sub(o, p), e), base.F64_add(base.F64_sub(q, r), e))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return d
}
func Fn14932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, q, r, s int32
	var e, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 131079
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn14773(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131080
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131081
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = Fn14931(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131083
	if c != 0 {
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
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+116))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 131084
	e = 2
	Fn13485(m, d, base.F64_convert_i32_s(k+e), base.F64_convert_i32_s(r+e))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return d
}
func Fn14975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95998
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn5507(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95999
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96000
	h = Fn5540(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96001
	Fn5541(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return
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
c:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	goto d
}
func Fn15161(m *base.Module, l0 int32) {
	a := m.M
	var e, h, b, i, c, j, k, l, n, o, d, f, p, q, r, g int32
	var s, t int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 374418068996098
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967293 < uint32(l+-4507) {
		d = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87177
	f = Fn12957(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87179
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	q = Fn12969(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87180
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == g {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(q)
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return
a:
	return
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
func Fn15261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, e, n, o, p, q, r int32
	var s int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126732
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if j&-2 == 738 {
		c = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = *(*int32)(unsafe.Add(a, _consts[61]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = e | 1
	Fn15235(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126734
	if c != 0 {
		goto d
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
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126735
	q = Fn2054(m, p+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return q
}
func Fn15406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, h, d, c, n, o, p, q, r, s int32
	var e, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 118407953383426
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn15408(m, l0, g, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27571
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto c
	}
	c = Fn3383(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27572
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		e = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+32))
	if q == 83717392 {
		e = c
		goto b
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return e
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
}
func Fn15409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, h, d, c, n, o, p, q, r, s int32
	var e, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 118425133252610
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn15408(m, l0, g, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27575
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto c
	}
	c = Fn3383(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		e = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+32))
	if q == 83717392 {
		e = c
		goto b
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return e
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
}
func Fn15506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o, p, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188203
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83197408)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188204
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 83197664)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn15503(m, d, l1, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188207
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
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+104))
	m.T0[p].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return
}
func Fn15565(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105565
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82648584)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105566
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3962(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105567
	d = Fn22911(m, 82648584)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105568
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3962(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[11]))
		s = *(*int32)(unsafe.Add(a, _consts[12]))
		t = base.I32_div_s(l0-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15567(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, d, f, o, p, e, g, q, r int32
	var s, t int32
	_, _, _ = h, o, q
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105569
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn22911(m, 83200072)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105570
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn15565(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105572
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	o = Fn3482(m, d, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105574
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	q = Fn3482(m, e, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 32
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
}
func Fn15702(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, p, q, d, r int32
	var s int32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 681327842033665
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158635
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158636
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158637
	k = Fn21045(m, l0, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 60 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158638
	n = Fn21045(m, l0, 3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 61 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158639
	p = Fn21045(m, l0, 3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 33 {
		d = c
		goto b
	}
d:
	d = 1
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return d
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
a:
	return 0
}
func Fn15783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, e, c, j, k, l, n, o, f, d, p, q, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 557083028094978
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+128))
	m.T0[n].(func(*base.Module, int32, int32, int32, int32))(m, c, l1, j, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129708
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+128))
	m.T0[r].(func(*base.Module, int32, int32, int32, int32))(m, d, l1, 1, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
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
}
func Fn15816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, i, d, c, j, k, e, g, l, n, o, p, q, r int32
	var s, t int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 686554817232898
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	c = Fn12367(m, d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159853
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == k {
		goto b
	}
	g = Fn12367(m, e, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159855
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+200))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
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
func Fn15980(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, e, k, c, l, n, o, f, p, g, q, r int32
	var s, t, u, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 578106893008897
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto a
	}
	e = Fn15759(m, d, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134605
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-1) < 2 {
		g = c
		goto c
	}
	f = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	g = f
c:
	q = *(*int32)(unsafe.Add(a, _consts[65]))
	r = Fn1714(m, g, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return base.B2i32(r != t)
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
func Fn15986(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, h, i, j, k, e, l, n, o, p, q, r, s int32
	var t, u, c, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 129477
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	i = *(*int32)(unsafe.Add(a, _consts[66]))
	j = Fn1714(m, l0, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129479
	e = 0
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 2 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129480
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	p = Fn1952(m, l0, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129481
	r = Fn1702(m, l0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 129482
	t = Fn15934(m, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = base.B2i32(t != 0)
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	m.G0 = b + 32
	return c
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
func Fn16008(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, e, k, c, l, n, o, f, p, g, q, r int32
	var s, t, u, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 578300166537217
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto a
	}
	e = Fn15759(m, d, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134647
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134650
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-1) < 2 {
		g = c
		goto c
	}
	f = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	g = f
c:
	q = *(*int32)(unsafe.Add(a, _consts[67]))
	r = Fn1714(m, g, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return base.B2i32(r != t)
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
func Fn16064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, h, b, i, c, d, j, e, k, g, l, n, o, p, q, r int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 526550105587714
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	d = Fn18421(m, c, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 122598
	e = Fn22911(m, 83713752)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122600
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == 0 {
		goto b
	}
	g = Fn18424(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn24747(m, e, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn629(m, l1, l2, e, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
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
func Fn16101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, N, b, c, l, O, P, Q, R, d, e, S int32
	var u, v, T, U, n, o, w, f, x, g, p, y, z, A, B, C float64
	var D, h, q, r, E, i, F, j, s, G, H, I, J, K, L, k float64
	t = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	l = 1
	if l2 == t {
		d = c
		e = l
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if O != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188325
	if l1 == 0 {
		goto d
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	v = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	if base.F64_lt(u, v) != 0 {
		d = c
		e = l
		goto a
	}
	if base.F64_ne(u, v) != 0 {
		goto f
	}
	T = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	U = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	if base.F64_lt(T, U) != 0 {
		d = c
		e = l
		goto a
	}
f:
	d = c
	e = 0
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	m.G0 = b + 16
	return e
d:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188326
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188327
	n = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	w = math.Float64frombits(uint64(0x7ff0000000000000))
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	f = base.F64_abs(n)
	if base.F64_eq(f, w) != 0 {
		h = w
		goto b
	}
	x = math.Float64frombits(uint64(0x7ff0000000000000))
	g = base.F64_abs(o)
	if base.F64_eq(g, x) != 0 {
		h = x
		goto b
	}
	if base.F64_gt(f, g) != 0 {
		goto h
	}
	p = g
i:
	if base.F64_gt(p, float64(3.273390607896142e+150)) != 0 {
		goto j
	}
	if base.F64_lt(p, float64(3.054936363499605e-151)) == 0 {
		goto k
	}
	y = float64(4.149515568880993e+180)
	z = base.F64_mul(f, y)
	A = base.F64_mul(g, y)
	h = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(z, z), base.F64_mul(A, A))), float64(2.409919865102884e-181))
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188328
	q = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	r = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	E = math.Float64frombits(uint64(0x7ff0000000000000))
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	i = base.F64_abs(q)
	if base.F64_eq(i, E) != 0 {
		k = E
		goto c
	}
	F = math.Float64frombits(uint64(0x7ff0000000000000))
	j = base.F64_abs(r)
	if base.F64_eq(j, F) != 0 {
		k = F
		goto c
	}
	if base.F64_gt(i, j) != 0 {
		goto l
	}
	s = j
m:
	if base.F64_gt(s, float64(3.273390607896142e+150)) != 0 {
		goto n
	}
	if base.F64_lt(s, float64(3.054936363499605e-151)) == 0 {
		goto o
	}
	G = float64(4.149515568880993e+180)
	H = base.F64_mul(i, G)
	I = base.F64_mul(j, G)
	k = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(H, H), base.F64_mul(I, I))), float64(2.409919865102884e-181))
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	d = R
	e = base.F64_lt(h, k)
	goto a
j:
	B = float64(2.409919865102884e-181)
	C = base.F64_mul(f, B)
	D = base.F64_mul(g, B)
	h = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(C, C), base.F64_mul(D, D))), float64(4.149515568880993e+180))
	goto b
h:
	p = f
	goto i
k:
	h = base.F64_sqrt(base.F64_add(base.F64_mul(n, n), base.F64_mul(o, o)))
	goto b
n:
	J = float64(2.409919865102884e-181)
	K = base.F64_mul(i, J)
	L = base.F64_mul(j, J)
	k = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(K, K), base.F64_mul(L, L))), float64(4.149515568880993e+180))
	goto c
l:
	s = i
	goto m
o:
	k = base.F64_sqrt(base.F64_add(base.F64_mul(q, q), base.F64_mul(r, r)))
	goto c
g:
	return 0
}
func Fn16197(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, j, b, k, f, c, l, n, g, h, d, o, p, q int32
	var r, i float64
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188448
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188450
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	l = Fn16144(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != l {
		i = float64(0)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188452
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	r = Fn16145(m, d, h, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	i = r
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return i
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
	return float64(0)
}
func Fn16251(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var i, j, b, k, l, n, o, d, p, c, e, q, r, s int32
	var f, g, t, h float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184419
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184420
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
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-7243) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184421
	e = Fn16240(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	f = *(*float64)(unsafe.Add(a, uint32(c)+80))
	if e < 0 {
		goto g
	}
	g = base.F64_neg(f)
h:
	h = g
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return h
d:
	d = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184420
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	c = d
	goto e
a:
	return float64(0)
f:
	t = *(*float64)(unsafe.Add(a, uint32(c)+56))
	h = t
	goto i
g:
	g = f
	goto h
}
func Fn16326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, e, k, d, l, f, n, o, p int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22221
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83235008)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22222
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = *(*int32)(unsafe.Add(a, _consts[68]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = e | 1
	Fn16323(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22223
	d = Fn22911(m, 82576512)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22224
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1699(m, d, f, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn16324(m, c, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn16333(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, e, l, f, n, o, p, q int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22229
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83235008)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22230
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22231
	e = Fn22911(m, 82576512)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn1727(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22233
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1710(m, e, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22234
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn16324(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return c
}
func Fn16337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, e, f, o, p, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22242
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22243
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
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-2195) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = l1
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22245
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	o = Fn1735(m, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return o
d:
	d = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = d
	goto e
a:
	return 0
}
func Fn16446(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, e, j, d, k, l, n, o, p, q, f, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 630630048071682
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146831
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, j+-1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146832
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if 4294967293 < uint32(o+-4941) {
		f = d
		goto c
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146834
	if e == 0 {
		goto b
	}
	r = Fn17456(m, e, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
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
func Fn16610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, b, k, c, g, l, d, n, h, o, i, e, p, q, r int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 248060131147778
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 57757
	d = Fn22911(m, 83273712)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57758
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn17462(m, d, l0, h, l2, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57759
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57760
	e = Fn22911(m, 83273976)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return e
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
func Fn16685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, b, e, f, c, g, h, o, p, i, j, q, k, l, r int32
	d = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60152
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if l2 == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 1 {
		k = d
		l = e
		goto c
	}
	c = (l2 + 15) & -4
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60153
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60154
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60155
	o = Fn2174(m, l1, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto e
	}
	i = g + -1
	if i != 0 {
		c = c + 4
		g = i
		goto d
	}
	j = 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = j
	l = q
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return k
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
e:
	j = 1
	goto f
b:
	return 0
}
func Fn16960(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, e, f, g, h, i, j, p, q, r, s int32
	var t int32
	var d int64
	var u float64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 448884211974151
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 83263904)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104515
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	u = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn16896(m, c, j, i, h, g, f, e, p, u, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = t
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn16965(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, k, l, n, o, e, p, f, q, r int32
	_ = j
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 642479862841345
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149591
	c = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[69]))
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	if base.B2i32(c == k)|base.B2i32(c == l) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149592
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 642149150359553
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == n {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if p != 0 {
		goto b
	}
	f = 1
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 48
	return f
a:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
func Fn16966(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, k, l, n, o, e, p, f, q, r int32
	_ = j
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 642462682972161
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149587
	c = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	l = *(*int32)(unsafe.Add(a, _consts[72]))
	if base.B2i32(c == k)|base.B2i32(c == l) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149588
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 642149150359553
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == n {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if p != 0 {
		goto b
	}
	f = 1
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 48
	return f
a:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
func Fn16969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o, p, q, r int32
	_ = l
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 136271
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+116))
	d = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136274
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 613325624836096
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	o = Fn16976(m, c, d, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 48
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
func Fn17012(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var k, l, b, n, c, o, e, f, g, h, i, j, p, q, r, s int32
	var t int32
	var d int64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 449111845240839
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 83263904)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104568
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn16896(m, c, j, i, h, g, f, e, p, l1, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = t
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn17062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, e, f, l, n, o, p, q int32
	var r float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148969
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn17059(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148971
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148973
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn16975(m, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148974
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148976
	if f == 0 {
		goto b
	}
	n = Fn15501(m, f, base.F64_neg(r))
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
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
func Fn17123(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, e, c, d, l, n, o, p, q, r, f int32
	var s, t int32
	var u float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148701
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn17107(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148703
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = Fn17111(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148704
	u = Fn17121(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148706
	if d == 0 {
		goto b
	}
	o = Fn15501(m, d, u)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148707
	q = Fn17113(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = q
		goto d
	}
a:
	return 0
}
func Fn17308(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, f, n, o, g, d, e, p, h, q, r, s int32
	var t int32
	var i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 650760559788034
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == j {
		goto b
	}
	n = Fn16969(m, c, l0, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151519
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn16975(m, d, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151521
	if e == h {
		goto b
	}
	if n != 0 {
		goto c
	}
	i = math.Float64frombits(uint64(0x8000000000000000))
d:
	q = Fn15501(m, e, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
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
c:
	i = float64(-5)
	goto d
}
func Fn17309(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, f, l, n, g, d, e, o, h, p, q, r int32
	var s int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 650786329591810
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == i {
		goto b
	}
	l = Fn16969(m, c, l0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151525
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn16975(m, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151527
	if e == h {
		goto b
	}
	p = Fn15501(m, e, base.F64_mul(base.F64_convert_i32_u(l), float64(5)))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return p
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
func Fn17511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, p, q int32
	var d, e float64
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 187222
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 804108072124416
	d = Fn17510(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187225
	e = Fn17510(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn13485(m, c, base.F64_add(base.F64_add(d, d), float64(54)), base.F64_add(base.F64_add(e, e), float64(60)))
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn17572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, e, f, g, h, i, j, p, q, r, s int32
	var d int64
	var t float64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 449129025110023
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 83263904)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104572
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	t = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	Fn16896(m, c, j, i, h, g, f, e, p, t, q, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn17648(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, l, c, d, n, o, p, q, r, e int32
	var s, t int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43387
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[74]))
	if g&f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = g | 1
	Fn17646(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	if l0 == 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43389
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto c
	}
	d = Fn5061(m, c, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43391
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	o = Fn5022(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	e = 0
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43392
	q = Fn21105(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = base.B2i32(q != 0)
	goto b
}
func Fn17699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, b, e, c, j, k, l, f, n, o, g, h, p, q int32
	d = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == d {
		g = e
		h = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43751
	c = Fn2190(m, l1, 58, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43752
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l2 < k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43753
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= 0 {
		goto b
	}
	f = (c + 15) & -4
f:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = o
	h = n
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 32
	return h
b:
	Fn22930(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43754
	if l2 <= -1 {
		goto b
	}
	f = (c+15)&-4 + l2<<2
	goto f
}
func Fn17795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90676
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = Fn25510(m, 83097432)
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
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90677
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90678
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, p, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	m.G0 = b + 32
	return t
}
func Fn17999(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, c, j, k, l, n, o, f, p, d, q, r int32
	var s int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200085346451458
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn17681(m, l0, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46588
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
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
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+144))
	f = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46589
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn22911(m, 83042416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn12092(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return d
}
func Fn18068(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, e, i, c, j, d, k, l, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89373
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, _consts[77]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = e | 1
	Fn18073(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89374
	c = Fn22911(m, 83202440)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89375
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 83202184)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89376
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = *(*int32)(unsafe.Add(a, _consts[78]))
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn15624(m, d, 1, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89377
	Fn15628(m, c, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn18072(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, e, l, c, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89378
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[77]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = d | 1
	Fn18073(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89379
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	k = *(*int32)(unsafe.Add(a, _consts[78]))
	e = Fn15667(m, l0, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89381
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn22911(m, 83296840)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89382
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn18074(m, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return c
}
func Fn18156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, e, f, o, p, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89026
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89027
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
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-4417) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89027
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = l1
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89029
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	o = Fn1714(m, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return o
d:
	d = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89027
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = d
	goto e
a:
	return 0
}
func Fn18165(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, b, i, f, j, k, c, l, d, n, o, g, p int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 45139
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = *(*int32)(unsafe.Add(a, _consts[80]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = f | 1
	Fn17686(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45140
	Fn18162(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45141
	c = Fn18166(m, l0, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45142
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83297880)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn18160(m, d, 1, b, c, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = d
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return g
a:
	return 0
}
func Fn18176(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, k, l, n, e, f, o, p, q, g, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194261370798081
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[81]))
	l = Fn1736(m, d, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45233
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[82]))
	p = Fn1736(m, f, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto c
	}
	g = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return g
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
	g = 1
	goto d
b:
	return 0
}
func Fn18279(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, e, c, j, k, l, n, o, p, q, r, s int32
	var t, f, u int32
	_, _, _ = g, l, o
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46242
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46243
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46244
	l = Fn1586(m, c, 46)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46245
	o = Fn1572(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46246
	q = Fn1573(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46248
	s = Fn2002(m, d)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = s
		goto c
	}
a:
	return 0
}
func Fn18288(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 170387
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82645600)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 170389
	d = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170390
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[11]))
		s = *(*int32)(unsafe.Add(a, _consts[12]))
		t = base.I32_div_s(l0-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var q, r, c, s, e, t, j, u, v, a, k, d, l, n, o, f int32
	var g, h, p, w, x, i, y, z, A, B, C int32
	_ = q
	q = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 88253
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, _consts[1])) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	e = Fn4163(m, l1)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 88254
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	j = 0
	if e == j {
		i = j
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[3]))
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	a = *(*int32)(unsafe.Add(b, uint32(u+v<<3)+16))
	k = -28
	d = -2
	l = -4
	n = -42
	o = -12
	f = -14
	g = -22
	h = -10
	p = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(k))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(l)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(n))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(o)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(f)))&(base.B2i32(uint32(a+-6901) < uint32(g))&base.B2i32(uint32(a+-6915) < uint32(h)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(k)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(h)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(p)))&(base.B2i32(uint32(a+-7377) < uint32(o))&base.B2i32(uint32(a+-7391) < uint32(l)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(h)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(g)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(n)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(g)))&(base.B2i32(uint32(a+-7797) < uint32(p))&base.B2i32(uint32(a+-7813) < uint32(f)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(f)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		i = e
		goto b
	}
	w = Fn25607(m)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
b:
	y = 0
	z = *(*int32)(unsafe.Add(b, _consts[11]))
	A = *(*int32)(unsafe.Add(b, _consts[12]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(b, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = l6
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = l7
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = i
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[1])) = C
	m.G0 = c + 32
	return
a:
	return
}
func Fn18567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, i, e, c, j, d, k, l, n int32
	var o, p, g, q, r float64
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 734662745915394
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == f {
		goto b
	}
	c = Fn18921(m, e, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171053
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83108928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171054
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
		o = *(*float64)(unsafe.Add(a, uint32(c)+8))
		p = *(*float64)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171055
		g = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		q = *(*float64)(unsafe.Add(a, uint32(c)+24))
		r = *(*float64)(unsafe.Add(a, uint32(c)+32))
		*(*float64)(unsafe.Add(a, uint32(d)+32)) = r
		*(*float64)(unsafe.Add(a, uint32(d)+24)) = q
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(g, p)
		*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(o, g)
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return d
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
	return 0
}
func Fn18661(m *base.Module, l0 int32, l1 float64) float64 {
	d := m.M
	var e, f int32
	var a, c, b float64
	e = 0
	f = *(*int32)(unsafe.Add(d, _consts[1]))
	a = base.F64_div(base.F64_mul(l1, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(a)), float64(0.05)) == e {
		if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), a)), float64(0.05)) == 0 {
			if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), a)), float64(0.05)) == 0 {
				if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), a)), float64(0.05)) == 0 {
					if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), a)), float64(0.05)) != 0 {
						c = float64(0)
					} else {
						c = l1
					}
					b = c
				} else {
					b = float64(4.71238898038469)
				}
			} else {
				b = float64(3.141592653589793)
			}
		} else {
			b = float64(1.5707963267948966)
		}
	} else {
		b = float64(0)
	}
	*(*int32)(unsafe.Add(d, _consts[1])) = f
	return b
}
func Fn19133(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, e, f, c, l, d, n, o, g, p, q, r, s, t int32
	var u, h, i, v int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		h = e
		i = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188211
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188212
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188213
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3617(m, d, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188214
	g = Fn19134(m, l0, l, c, 0, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = u
	i = g
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	m.G0 = b + 32
	return i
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
}
func Fn19209(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, A, b, B, h, C, o, e, D, E, p, q, f, r, s, d int32
	var i, t, F, u, j, G, v, c, k, H, I, l, n, J, w, K int32
	var x, y, L, z, N, O int32
	g = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28919
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	if l0 == g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28920
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	h = Fn1707(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		goto h
	}
	o = 0
i:
	e = Fn1709(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	p = -1
	q = *(*int32)(unsafe.Add(a, _consts[83]))
	if q < 1 {
		c = p
		goto d
	}
	f = E
j:
	r = *(*int32)(unsafe.Add(a, uint32(f*12)+uint32(_consts[84])))
	s = 0
	if e < 1 {
		j = s
		goto b
	}
	d = s
	i = o
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r+d))))
	if t == 0 {
		j = d
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if F != t {
		j = d
		goto b
	}
	u = d + 1
	if e != u {
		d = u
		i = i + 2
		goto k
	}
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r+e))))
	if G != 0 {
		goto e
	}
	c = f
d:
	if c < 0 {
		z = g
		goto m
	}
	k = 0
	if c < k {
		l = k
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[83]))
	if H <= c {
		l = k
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[85])))
	l = I
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28922
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn22907(m, 82491528, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n != 0 {
		goto n
	}
	w = 0
o:
	if c < 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[83]))
	if K <= c {
		goto c
	}
	x = c * 12
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[85])))
	if y == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	base.MemoryCopy(m, w, L, y)
c:
	z = n
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = N
	m.G0 = b + 32
	return z
g:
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
h:
	o = (h + 13) & -2
	goto i
p:
	c = p
	goto d
e:
	v = f + 1
	if v != q {
		f = v
		goto j
	}
	goto p
b:
	if j != e {
		goto e
	}
	goto l
n:
	w = n + 12
	goto o
}
func Fn19286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, l, n, c, o, p, q, r, d, s int32
	var t, e, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19017
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = g | 1
	Fn19285(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19018
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19019
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= l1 {
		e = l1
		goto b
	}
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19021
	o = Fn1702(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn1936(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19019
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	d = c + 1
	s = Fn1709(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d < s {
		c = d
		goto e
	}
	e = d
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return e
a:
	return 0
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
}
func Fn19288(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, e, j, c, k, l, n, o, p, f, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18957
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = e | 1
	Fn19285(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18958
	c = Fn19289(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18959
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18960
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18961
	o = Fn1702(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 64 {
		f = 1
		goto e
	}
b:
	f = 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return f
a:
	return 0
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
}
func Fn19356(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, e, n, o, p, q, r int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26270
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26271
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26272
	d = Fn22911(m, 83355288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26273
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn19348(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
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
	o = Fn3482(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn3707(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
}
func Fn19371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, i, b, j, f, k, c, g, l, n, o, p, d, h, q, r int32
	var s int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18777
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f = Fn20385(m, e, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	c = f
	g = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18778
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18779
	Fn20332(m, l1, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18777
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int32)(unsafe.Add(a, _consts[88]))
	if n == p {
		goto e
	}
	d = c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	h = Fn20385(m, d, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		c = h
		g = d
		goto c
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return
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
a:
	return
e:
	d = g
	goto f
}
func Fn19402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p, q, r int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22337
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	Fn19379(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22338
	h = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn19382(m, l0, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22339
	Fn19379(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22340
	c = Fn19367(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22341
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22342
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+200))
	m.T0[p].(func(*base.Module, int32, int32))(m, l2, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return
}
func Fn20387(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, c, k, l, n, o, d, p, g, q, r, s int32
	var t, u, f, v, w int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521533583785985
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == h {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121431
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121432
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = 0
	if d == g {
		f = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-3725) {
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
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
a:
	return 0
}
func Fn20505(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, h, b, i, c, d, j, k, l, e, n, o, p, q int32
	var r, g float64
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 453295143387138
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105543
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+152))
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105544
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	r = *(*float64)(unsafe.Add(a, uint32(e)+16))
	m.G0 = b + 32
	if p != 0 {
		goto c
	}
	g = float64(1)
d:
	return base.F64_add(r, g)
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
	return float64(0)
c:
	g = float64(-1)
	goto d
}
func Fn20911(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var i, j, b, f, d, c, k, l, n, o, e, p, q, g, r int32
	var s, h float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d != 0 {
		goto c
	}
	g = f
	h = float64(0)
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 32
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn20867(m, l0, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180344
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	e = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180345
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = q
	h = base.F64_add(s, float64(24))
	goto d
a:
	return float64(0)
}
func Fn21018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l, n, d, o, p, q, r int32
	var s, t int32
	_ = l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44704
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44705
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3617(m, c, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44707
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
	l = Fn3413(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44708
	d = Fn22911(m, 83434128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return d
}
func Fn21072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, e, n, o, p, q, r, d int32
	var s, t, u, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10648
	c = Fn4163(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10649
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-1) < 2 {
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
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = b + 32
	return
a:
	return
}
func Fn21104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, b, j, e, k, l, n, o, p, q, f, r, s, c, t int32
	var g, u, h int64
	d = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l0 == d {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29135
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	e = 0
	k = Fn1709(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = Fn21103(m, l0, e, k, l1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29136
	o = Fn1709(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 29137
	u = Fn21103(m, l0, 0, o, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if base.B2i32(u == 0) == 0 {
		c = e
		goto b
	}
	f = 29138
	h = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	r = Fn2076(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = 29139
	h = g
	goto d
a:
	return 0
}
func Fn21151(m *base.Module) {
	a := m.M
	var g, h, b, i, c, j, k, e, f, l, n, o, p, q, r int32
	var d int64
	_ = k
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101652
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83439632)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101653
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, _consts[91]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = f | 1
	Fn21151(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, _consts[92])) = c
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return
a:
	return
}
func Fn21214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _, _, _ = e, k, n, p
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 76552
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	if d&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = d | 1
	Fn21213(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76553
	i = Fn1709(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76554
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76555
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	k = Fn1723(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76556
	n = Fn1723(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76557
	p = Fn1723(m, l0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn21262(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var k, l, b, n, d, o, p, q, f, r, g, s, t, u int32
	var v, c, w, e, h, i, j float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 705414018629633
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == k {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+152))
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164243
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164244
	c = base.F64_mul(v, float64(0.5))
	w = Fn21263(m, b, l1, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = base.F64_add(w, float64(10))
	if base.F64_ne(c, c) != 0 {
		i = c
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
	j = e
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return j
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
	return float64(0)
d:
	j = i
	goto e
b:
	if base.F64_ge(c, e) != 0 {
		goto f
	}
	h = e
g:
	i = h
	goto d
f:
	h = c
	goto g
}
func Fn21336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, d, o, e, p, q, r int32
	var s int32
	_ = l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 42452
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = Fn21369(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42453
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42454
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = Fn3624(m, c, k+-1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42455
	d = Fn21368(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42456
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn21355(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42458
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	Fn21348(m, d, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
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
}
func Fn21588(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, j, k, e, l, n, o, f, p, q, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 403817120137219
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94022
	d = Fn22911(m, 82575928)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94023
	l = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if l&1 != 0 {
		goto c
	}
	Fn2616(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94024
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn2161(m, d, e, o, k, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return d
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
func Fn21597(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var h, i, b, j, c, k, d, l, e, n, f, o, p, g, q, r int32
	var s, t, u int32
	_, _ = h, s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 404018983600129
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
b:
	d = Fn21524(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94070
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn21517(m, d, 32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94072
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn21524(m, e, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94074
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = *(*int32)(unsafe.Add(a, _consts[96]))
	g = Fn21519(m, f, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94076
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = Fn21517(m, g, r)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21598(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var h, i, b, j, c, k, d, l, e, n, f, o, p, g, q, r int32
	var s, t, u int32
	_, _ = h, s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 404061933273089
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
b:
	d = Fn21524(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94080
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn21517(m, d, 32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94082
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn21524(m, e, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94084
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = *(*int32)(unsafe.Add(a, _consts[97]))
	g = Fn21519(m, f, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94086
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = Fn21517(m, g, r)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, d, i, j, k, l, n, o, p, q, e, r int32
	var s int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93839
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[98]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = d | 1
	Fn21557(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93840
	Fn21424(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93841
	p = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if p&1 != 0 {
		goto c
	}
	Fn21711(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93842
	e = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn21410(m, l0, e, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21694(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	_, _, _, _, _ = d, j, n, q, t
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193950
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82590736)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193951
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193952
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn1626(m, c, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193953
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	n = Fn1723(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193954
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = Fn1626(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193955
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193956
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = x
		m.G0 = b + 32
		return v
	}
a:
	return 0
}
func Fn21699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, c, o, d, p, q, r int32
	var s int64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l2 == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if base.B2i32(j&-2 == 314) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193258
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if base.B2i32(n&-2 == 314) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	d = l2
d:
	s = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193260
	Fn21696(m, l0, b, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return
e:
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
	c = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	d = c
	goto d
a:
	return
}
func Fn21723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, b, o, p, q, r, s, t, c, u, v, w, g, h, i int32
	var x, y int32
	var d, e, j, k, l float64
	_ = v
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190188
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if l1 == f {
		c = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 == 3938 {
		c = l1
		goto b
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190189
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	u = *(*int32)(unsafe.Add(a, _consts[103]))
	v = Fn4162(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l0 == c {
		i = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190190
	if c == 0 {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190191
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	g = base.F64_gt(d, e) - base.F64_gt(e, d)
	if g != 0 {
		h = g
		goto e
	}
	j = float64(1)
	k = base.F64_div(j, d)
	l = base.F64_div(j, e)
	h = base.F64_eq(e, e) - base.F64_eq(d, d) + base.F64_gt(k, l) - base.F64_gt(l, k)
e:
	i = h
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = x
	m.G0 = b + 32
	return i
a:
	return 0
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
func Fn21953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, o, p, c, e, f, q, r, s int32
	var t, g, u, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if l3 == h {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206861
	k = Fn1927(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206862
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	o = Fn1919(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206864
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == f {
		goto c
	}
	q = Fn21898(m, l1, c, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return g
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206866
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	s = Fn21894(m, l1, c, e, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto e
}
func Fn21977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206041
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = e | 1
	Fn21978(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206043
	c = Fn22911(m, 83493472)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22288(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[11]))
		o = *(*int32)(unsafe.Add(a, _consts[12]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, c, j, e, k, l, n, o, d, p, f, q int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207871
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	if l1 != 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207872
	c = Fn22911(m, 83481488)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207873
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	e = c
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if l2 != 0 {
		f = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207874
	d = Fn22911(m, 83481488)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207875
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	f = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return
a:
	return
}
func Fn22244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k int32
	var l, n, o, p, q float32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 211584
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn21874(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211585
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 211586
	if l1 == 0 {
		goto a
	}
	l = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*float32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*float32)(unsafe.Add(a, uint32(l1)+28))
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = base.F32_add(l, base.F32_add(n, o))
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211588
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	Fn22250(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = j
		m.G0 = b + 32
		return
	}
b:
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 211587
	if l1 == 0 {
		goto a
	}
	p = *(*float32)(unsafe.Add(a, uint32(l1)+24))
	*(*float32)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*float32)(unsafe.Add(a, uint32(l1)+28))
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = q
	goto d
}
func Fn22368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, q int32
	var g float32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197578
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197579
	c = Fn22911(m, 83498336)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83490080)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197581
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = float32(0)
	Fn22236(m, d, 5, float32(-2.6), g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197582
	f = 3
	Fn22541(m, c, f, f, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn22496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, e, l, n, o, p, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 199229
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[105]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = d | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199230
	c = Fn22911(m, 83502688)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199231
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = *(*int32)(unsafe.Add(a, _consts[106]))
	e = Fn22523(m, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199232
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[11]))
		p = *(*int32)(unsafe.Add(a, _consts[12]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = r
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn22547(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_ = s
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 195304
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82648584)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195305
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82645600)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195306
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3911(m, d, 6)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195307
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195309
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
	return
b:
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	s = Fn3472(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return
}
func Fn22696(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var f, g, b, h, d, e, i, j, k, c, l, n int32
	var o, p float32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209081
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, _consts[110]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = e | 1
	Fn22242(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209082
	if l1 == 0 {
		goto b
	}
	j = 0
	o = *(*float32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209083
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 907810057486337
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	p = *(*float32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = b + 48
	return base.F32_div(o, p)
a:
	return float32(0)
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
func Fn22753(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, g, h, l, c, n, o, d, e, p, f, q, r int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206349
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = *(*int32)(unsafe.Add(a, _consts[112]))
	if h&g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = h | 1
	Fn22582(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206350
	c = Fn2064(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206351
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto c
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
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206352
	e = Fn22911(m, 83501664)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206353
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = 255
	Fn22752(m, e, int32(uint32(d)>>16)&f, int32(uint32(d)>>8)&f, d&f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return e
}
func Fn23032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if -1 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93780
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93781
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	Fn3695(m, l1, 5, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93783
	Fn3904(m, l1, 2, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93784
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn3904(m, l1, 5, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93785
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93786
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	Fn3695(m, l1, 5, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	return
}
func Fn23153(m *base.Module) {
	a := m.M
	var q, c, r, b, s, t, u, d, v, e, w, f, x, g, h, y int32
	var i, j, k, z, l, A, B, C, D, E, n, F int32
	var G, o, p int64
	_, _, _ = q, C, E
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[113]))
	r = *(*int32)(unsafe.Add(a, _consts[114]))
	if c == r {
		goto a
	}
	b = c
b:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[115]))
	u = *(*int32)(unsafe.Add(a, uint32(t+b<<2)))
	d = b + 1
	v = *(*int32)(unsafe.Add(a, _consts[116]))
	if d < v {
		goto c
	}
	e = s
d:
	*(*int32)(unsafe.Add(a, _consts[113])) = e
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	f = w + u<<2
	x = 0
	G = int64(*(*int32)(unsafe.Add(a, _consts[12])))
	o = base.I64_extend_i32_s(f) - G
	p = base.I64_div_s(o, int64(2048))
	g = 16
	h = (base.I32_wrap_i64(o-p<<11)<<(uint(g)%32) + 65536) >> (uint(g) % 32)
	y = *(*int32)(unsafe.Add(a, _consts[117]))
	i = base.I32_wrap_i64(p)
	j = y + i<<1
	k = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	if k == x {
		goto e
	}
	if k <= h {
		goto f
	}
e:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(h)
f:
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	l = z + i
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = A | 2
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(B)
	C = Fn23155(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	F = *(*int32)(unsafe.Add(a, _consts[114]))
	if n != F {
		b = n
		goto b
	}
a:
	return
c:
	e = d
	goto d
g:
	return
}
func Fn23314(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, i, d, j, b, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	_ = e
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 144560009248768
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 8)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		b = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[118]))
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[11]))
		p = *(*int32)(unsafe.Add(a, _consts[12]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[119]))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[120]))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
		v = *(*int32)(unsafe.Add(a, _consts[121]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
		w = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, _consts[1])) = w
		x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
		m.G0 = c + 16
		return d
	}
a:
	return 0
}
func Fn23511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, d, e, j, k, f, l, c, n, o, p, q, r int32
	var s int32
	_, _ = g, p
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34680
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[122]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = e | 1
	Fn23481(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34681
	if l2 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34682
	f = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	l = *(*int32)(unsafe.Add(a, _consts[125]))
	c = Fn24163(m, f, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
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
d:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	r = *(*int32)(unsafe.Add(a, _consts[123]))
	m.G0 = b + 32
	return r
}
func Fn24095(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 161898792222720
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = *(*int32)(unsafe.Add(a, _consts[126]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = c | 1
	Fn23996(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	if uint32(l0+-9) < 5 {
		goto a
	}
	if l0 == 32 {
		goto a
	}
	if l0&-4 == 28 {
		goto a
	}
	if l0 == 133 {
		goto a
	}
	if l0 == 160 {
		goto a
	}
	if l0 == 5760 {
		goto a
	}
	if 4294967284 < uint32(l0+-8203) {
		goto a
	}
	d = l0 + -8232
	if 7 < uint32(d) {
		goto d
	}
	if int32(1)<<(uint(d)%32)&131 != 0 {
		goto a
	}
d:
	if l0 == 12288 {
		goto a
	}
	if l0 != 8287 {
		e = 0
		goto e
	}
a:
	e = 1
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 16
	return e
c:
	return 0
}
func Fn24287(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, e, f, n, g, o, c, p, q, h, i, d, r int32
	var s int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30247
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[127]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = f | 1
	Fn24220(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30248
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30249
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = Fn1709(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g < 1 {
		d = 1
		goto b
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30250
	p = Fn1702(m, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p&-2048 == 55296 {
		goto f
	}
	h = 1
	i = c + h
	if g == i {
		d = h
		goto b
	}
	c = i
	goto e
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
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return d
f:
	d = 0
	goto b
}
func Fn24332(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, e, n, o, c, p, f, d, q, g, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l0 == h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = k + l<<3
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(n+-2551) < 4294967294 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30924
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(o+-2551) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30925
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = l0
e:
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30926
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if q != 0 {
		g = 1
		goto f
	}
a:
	g = 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return g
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
d:
	c = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30925
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = c
	goto e
c:
	return 0
}
func Fn24436(m *base.Module, l0 float64, l1 float64) float64 {
	c := m.M
	var N, O, a, p, z, q, A, i, j, k, l, B, r, f, P, s int32
	var g, t, d, C, u, D, v, E, n, e, F, h, G, H int64
	var I, J, b, w, K, L, o, x, y float64
	N = 0
	O = m.G0
	a = O - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = N
	p = *(*int32)(unsafe.Add(c, _consts[1]))
	*(*int32)(unsafe.Add(c, _consts[1])) = a
	*(*int32)(unsafe.Add(c, uint32(a))) = p
	g = base.I64_reinterpret_f64(l1)
	t = g << 1
	if t == 0 {
		goto b
	}
	if base.F64_ne(l1, l1) != 0 {
		goto b
	}
	d = base.I64_reinterpret_f64(l0)
	z = 2047
	q = base.I32_wrap_i64(int64(uint64(d)>>52)) & z
	if q != z {
		goto f
	}
b:
	I = base.F64_mul(l0, l1)
	b = base.F64_div(I, I)
a:
	w = base.F64_div(base.F64_sub(l0, b), l1)
	if base.F64_eq(b, float64(0)) != 0 {
		o = w
		goto g
	}
	K = float64(0)
	if base.F64_lt(b, K)^base.F64_lt(l1, K) != 0 {
		goto h
	}
	L = w
i:
	o = L
g:
	if base.F64_eq(o, float64(0)) != 0 {
		goto j
	}
	x = base.F64_floor(o)
	if base.F64_gt(base.F64_sub(o, x), float64(0.5)) == 0 {
		y = x
		s = p
		goto c
	}
	y = base.F64_add(x, float64(1))
	s = p
c:
	*(*int32)(unsafe.Add(c, _consts[1])) = s
	m.G0 = a + 16
	return y
f:
	C = d << 1
	if uint64(t) < uint64(C) {
		goto k
	}
	if C == t {
		goto l
	}
	J = l0
m:
	b = J
	goto a
k:
	A = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if q == 0 {
		goto n
	}
	D = d&4503599627370495 | 4503599627370496
	j = q
o:
	if A != 0 {
		goto p
	}
	v = g << 12
	k = 0
q:
	if v < 0 {
		goto r
	}
	v = v << 1
	k = k + -1
	goto q
l:
	J = base.F64_mul(l0, float64(0))
	goto m
n:
	u = d << 12
	i = 0
s:
	if !(u < 0) {
		u = u << 1
		i = i + -1
		goto s
	}
	D = d << (uint(base.I64_extend_i32_u(1-i)) % 64)
	j = i
	goto o
d:
	if j < l {
		goto t
	}
	B = l
u:
	n = D
	r = j
v:
	e = n - E
	if r <= l {
		goto w
	}
	if -1 < e {
		goto x
	}
	H = n
y:
	n = H << 1
	r = r + -1
	goto v
r:
	E = g << (uint(base.I64_extend_i32_u(1-k)) % 64)
	l = k
	goto d
p:
	E = g&4503599627370495 | 4503599627370496
	l = A
	goto d
t:
	B = j
	goto u
e:
	h = F
	f = B
z:
	if 4503599627370495 < uint64(h) {
		goto A
	}
	h = h << 1
	f = f + -1
	goto z
B:
	if e != 0 {
		F = e
		goto e
	}
	b = base.F64_mul(l0, float64(0))
	goto a
x:
	if e != 0 {
		H = e
		goto y
	}
	b = base.F64_mul(l0, float64(0))
	goto a
w:
	if -1 < e {
		goto B
	}
	F = n
	goto e
A:
	if 0 < f {
		goto C
	}
	G = int64(uint64(h) >> (uint(base.I64_extend_i32_u(1-f)) % 64))
D:
	b = base.F64_reinterpret_i64(G | d&int64(-9223372036854775807-1))
	goto a
C:
	G = h + -4503599627370496 | base.I64_extend_i32_u(f)<<52
	goto D
h:
	L = base.F64_add(w, float64(-1))
	goto i
j:
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 30494
	P = *(*int32)(unsafe.Add(c, uint32(a)))
	y = base.F64_copysign(float64(0), base.F64_div(l0, l1))
	s = P
	goto c
}
func Fn24454(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, e, o, p, q, r int32
	var s int32
	_ = o
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150383984902146
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 144177757159424
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	c = Fn24119(m, l1, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35016
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == j {
		goto b
	}
	l = Fn3917(m, d, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35018
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	o = Fn4068(m, e, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + 1
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 48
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
func Fn24749(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, e, l, f, n, o, p, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109205
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83713752)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109206
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109208
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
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
	f = Fn1573(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109209
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1721(m, d, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109210
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn24748(m, c, d, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
}
func Fn24757(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l, n, o, d, p, q, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109236
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn24756(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109238
	e = Fn1732(m, c, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109242
	k = Fn1706(m, c, 0, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return k
	}
a:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109239
	d = Fn22911(m, 82591976)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109240
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109241
	Fn22925(m, d)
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
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112276
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, _consts[128]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = c | 1
	Fn24793(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112277
	if l1 != 0 {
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
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112278
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn24726(m, l0+1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = base.I32_div_s(l1-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = k
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return
}
func Fn25214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	g := m.M
	var f, h, i, j, c, a, k, l, n, d, o, p, b, q, e, r int32
	var s, t int32
	if l3 != 255 {
		if l1 < 1 {
		} else {
			j = 255 - l3
			c = 8
			a = 16711935
			k = int32(uint32(l2)>>(uint(c)%32)) & a * l3
			l = 8388736
			n = l2 & a * l3
			d = l0
			o = l1
			for {
				p = *(*int32)(unsafe.Add(g, uint32(d)))
				b = 16711935
				q = p & b * j
				e = 8
				r = 8388736
				s = int32(uint32(p)>>(uint(e)%32)) & b * j
				*(*int32)(unsafe.Add(g, uint32(d))) = (k+int32(uint32(k)>>(uint(c)%32))&a+l)&-16711936 | int32(uint32(n+int32(uint32(n)>>(uint(c)%32))&a+l)>>(uint(c)%32))&a + int32(uint32(q+int32(uint32(q)>>(uint(e)%32))&b+r)>>(uint(e)%32))&b + (s+int32(uint32(s)>>(uint(e)%32))&b+r)&-16711936
				t = o + -1
				if t != 0 {
					d = d + 4
					o = t
					continue
				}
				break
				break
			}
		}
	} else {
		if l1 == 0 {
		} else {
			f = l0
			h = l1
			for {
				*(*int32)(unsafe.Add(g, uint32(f))) = l2
				i = h + -1
				if i != 0 {
					f = f + 4
					h = i
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, v, b, g, k, l, n, w, e, o, x, p, y, c, h, q int32
	var z, r, d, s, A, t, u, f, B, C, i int32
	j = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = l2 - base.B2i32(g != j)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == j {
		y = m.G0
		c = y - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		h = Fn30(m, n, c+8, 1, c+4)
		a = m.M
		if h == 0 {
			z = *(*int32)(unsafe.Add(a, uint32(c)+4))
			r = z
		} else {
			if h == 76 {
				q = 8
			} else {
				q = h
			}
			*(*int32)(unsafe.Add(a, _consts[130])) = q
			r = -1
		}
		m.G0 = c + 16
		d = r
	} else {
		w = m.G0
		e = w - 16
		m.G0 = e
		o = Fn30(m, n, b, 2, e+12)
		a = m.M
		if o == 0 {
			x = *(*int32)(unsafe.Add(a, uint32(e)+12))
			p = x
		} else {
			*(*int32)(unsafe.Add(a, _consts[130])) = o
			p = -1
		}
		m.G0 = e + 16
		d = p
	}
	s = 0
	if s < d {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(u) < uint32(d) {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + (d - u)
			B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if B == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
				C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))) = uint8(C)
			}
			i = l2
		} else {
			i = d
		}
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		if d != 0 {
			t = 32
		} else {
			t = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = A | t
		i = s
	}
	m.G0 = b + 16
	return i
}
func Fn25340(m *base.Module, l0 int32) {
	a := m.M
	var s, k, l, n, b, t, u, g, h, o, e, p, i, q, f, j int32
	var v, w, c, x, y, r, d, z, A, B, C int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s|k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l < n {
		goto c
	}
	b = n
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t + u<<2
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if b < o {
		f = g
		goto a
	}
	e = h
	p = o
e:
	if p == b {
		r = k
		d = e
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q <= b {
		e = i
		p = q
		goto e
	}
g:
	f = e + 12
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v <= j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = w + j<<4
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = y
	d = c
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z + r
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A + B
b:
	return
h:
	Fn95(m, l0+4236, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = l
	goto d
i:
	return
}
func Fn25346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	g := m.M
	var G, H, I, au, a, b, h, i, j, J, k, K, L, N, l, c int32
	var O, n, P, Q, R, S, o, p, q, T, r, U, V, W, s, d int32
	var X, t, Y, Z, aa, ab, u, v, w, ac, x, ad, ae, af, y, e int32
	var ag, z, ah, ai, aj, ak, A, B, C, al, D, am, an, ao, E, f int32
	var ap, F, aq, ar, as, at, av int32
	var aw, ax, ay, az int64
	G = 10
	H = l6 & G
	I = l5 & G
	if H|I != 0 {
		goto b
	}
	Fn25345(m, l0, l1, l2, l3, l4)
	g = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
b:
	if I == H {
		goto c
	}
	a = *(*int32)(unsafe.Add(g, uint32(l0)+104))
	b = *(*int32)(unsafe.Add(g, uint32(l0)+96))
	if l5&8 == 0 {
		R = l1
		S = l2
		goto d
	}
	h = b - l2
	i = l3 - l1
	j = l4 - l2
	J = j >> 31
	k = j ^ J - J
	if 1 <= k {
		goto e
	}
	l = 2147483647
f:
	c = 0
	O = h>>31 | 1
	if i < c {
		goto g
	}
	n = O
h:
	if j < 0 {
		goto i
	}
	P = n
j:
	if 0 < P {
		goto k
	}
	Q = c - l
l:
	R = Q + l1
	S = b
d:
	if l5&2 == 0 {
		aa = R
		ab = S
		goto m
	}
	o = a - l2
	p = l3 - l1
	q = l4 - l2
	T = q >> 31
	r = q ^ T - T
	if 1 <= r {
		goto n
	}
	s = 2147483647
o:
	d = 0
	X = o>>31 | 1
	if p < d {
		goto p
	}
	t = X
q:
	if q < 0 {
		goto r
	}
	Y = t
s:
	if 0 < Y {
		goto t
	}
	Z = d - s
u:
	aa = Z + l1
	ab = a
m:
	if uint32(l6) < 8 {
		aj = l3
		ak = l4
		goto v
	}
	u = b - l2
	v = l3 - l1
	w = l4 - l2
	ac = w >> 31
	x = w ^ ac - ac
	if 1 <= x {
		goto w
	}
	y = 2147483647
x:
	e = 0
	ag = u>>31 | 1
	if v < e {
		goto y
	}
	z = ag
z:
	if w < 0 {
		goto A
	}
	ah = z
B:
	if 0 < ah {
		goto C
	}
	ai = e - y
D:
	aj = ai + l1
	ak = b
v:
	if l6&2 == 0 {
		as = aj
		at = ak
		goto E
	}
	A = a - l2
	B = l3 - l1
	C = l4 - l2
	al = C >> 31
	D = C ^ al - al
	if 1 <= D {
		goto F
	}
	E = 2147483647
G:
	f = 0
	ap = A>>31 | 1
	if B < f {
		goto H
	}
	F = ap
I:
	if C < 0 {
		goto J
	}
	aq = F
K:
	if 0 < aq {
		goto L
	}
	ar = f - E
M:
	as = ar + l1
	at = a
E:
	Fn25345(m, l0, aa, ab, as, at)
	g = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	return
a:
	return
e:
	K = 31
	L = i >> (uint(K) % 32)
	N = h >> (uint(K) % 32)
	aw = base.I64_div_s(base.I64_extend_i32_s(i^L-L)*base.I64_extend_i32_s(h^N-N)+base.I64_extend_i32_u(int32(uint32(k)>>1)), base.I64_extend_i32_u(k))
	l = base.I32_wrap_i64(aw)
	goto f
g:
	n = c - O
	goto h
i:
	P = c - n
	goto j
k:
	Q = l
	goto l
n:
	U = 31
	V = p >> (uint(U) % 32)
	W = o >> (uint(U) % 32)
	ax = base.I64_div_s(base.I64_extend_i32_s(p^V-V)*base.I64_extend_i32_s(o^W-W)+base.I64_extend_i32_u(int32(uint32(r)>>1)), base.I64_extend_i32_u(r))
	s = base.I32_wrap_i64(ax)
	goto o
p:
	t = d - X
	goto q
r:
	Y = d - t
	goto s
t:
	Z = s
	goto u
w:
	ad = 31
	ae = v >> (uint(ad) % 32)
	af = u >> (uint(ad) % 32)
	ay = base.I64_div_s(base.I64_extend_i32_s(v^ae-ae)*base.I64_extend_i32_s(u^af-af)+base.I64_extend_i32_u(int32(uint32(x)>>1)), base.I64_extend_i32_u(x))
	y = base.I32_wrap_i64(ay)
	goto x
y:
	z = e - ag
	goto z
A:
	ah = e - z
	goto B
C:
	ai = y
	goto D
F:
	am = 31
	an = B >> (uint(am) % 32)
	ao = A >> (uint(am) % 32)
	az = base.I64_div_s(base.I64_extend_i32_s(B^an-an)*base.I64_extend_i32_s(A^ao-ao)+base.I64_extend_i32_u(int32(uint32(D)>>1)), base.I64_extend_i32_u(D))
	E = base.I32_wrap_i64(az)
	goto G
H:
	F = f - ap
	goto I
J:
	aq = f - F
	goto K
L:
	ar = E
	goto M
}
func Fn25540(m *base.Module, l0 int32) int64 {
	a := m.M
	var ar, b, as, e, f, r, B, g, C, D, at, au, av, h, i, E int32
	var j, aw, F, ax, G, H, c, I, J, k, K, ay, l, s, L, az int32
	var n, t, N, aA, o, O, d, u, P, Q, R, v, S, p, T, aB int32
	var w, U, V, W, X, q, aC, Y, Z, aD, aa, x int32
	var ab, ac, aE, aF, aG, aH, ad, ae, af, ag, aI, ah, ai, aj, ak, y int64
	var al, z, am, an, A, ao, ap, aJ, aK, aL, aM, aN, aO, aq int64
	ar = m.G0
	b = ar - 64
	m.G0 = b
	as = m.G0
	e = as - 16
	m.G0 = e
	ab = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < 12 {
		ac = ab
		D = f
	} else {
		r = 12
		B = base.I32_div_s(f, r)
		g = f - B*r
		if g < 0 {
			C = g + r
		} else {
			C = g
		}
		ac = base.I64_extend_i32_s(B+g>>31) + ab
		D = C
	}
	aE = Fn25531(m, ac, e+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = Fn25532(m, D, at)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	aG = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	aH = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = e + 16
	h = b + 48
	i = b + 52
	E = b + 12
	j = b + 56
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
	}
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
	}
	if E == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
	}
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 82483420
	}
	ad = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ax == G {
		ae = ad
	} else {
		ae = base.I64_extend_i32_s(aw - F)
	}
	if G < 0 {
		af = ad
	} else {
		af = ae
	}
	ag = aH + (aE + base.I64_extend_i32_s(au) + base.I64_extend_i32_s(av+-1)*86400 + aF*3600 + aG*60) - (af + base.I64_extend_i32_s(F))
	H = b + 12
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
	}
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
	}
	if H == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
	}
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 82483420
	}
	aI = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	ah = ag + aI
	c = b + 16
	I = -1
	if uint64(ah+-67908586878892801) < 18310926899920143615 {
		x = I
	} else {
		ai = ah + -951868800
		aj = 86400
		ak = base.I64_div_s(ai, aj)
		y = ai - ak*aj
		al = 63
		z = y>>(uint(al)%64) + ak
		am = 146097
		an = base.I64_div_s(z, am)
		A = z - an*am
		J = base.I32_wrap_i64(A)
		if A < 0 {
			k = J + 146097
		} else {
			k = J
		}
		K = 36524
		ay = base.I32_div_u_s(k, K)
		if uint32(k+-146096) < uint32(K) {
			l = 3
		} else {
			l = ay
		}
		s = l*-36524 + k
		L = 1461
		az = base.I32_div_s(s, L)
		if uint32(s+-36525) < uint32(L) {
			n = 24
		} else {
			n = az
		}
		t = n*-1461 + s
		N = 365
		aA = base.I32_div_s(t, N)
		if uint32(t+-1460) < uint32(N) {
			o = 3
		} else {
			o = aA
		}
		O = 31
		ao = base.I64_rem_s(z+3, int64(7))
		d = o*-365 + t
		if d < O {
			p = 0
			T = d
		} else {
			u = 0
			P = O
			Q = d
			for {
				R = u + 1
				v = Q - P
				S = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[132]))))
				if S <= v {
					u = R
					P = S
					Q = v
					continue
				}
				break
				break
			}
			p = R
			T = v
		}
		aB = base.B2i32(9 < uint32(p))
		ap = (A>>(uint(al)%64)+an)*400 + base.I64_extend_i32_s(n<<2+l*100+o) + base.I64_extend_i32_u(aB)
		if uint64(ap+-2147483548) < 18446744069414584320 {
			x = I
		} else {
			w = 0
			if d < 306 {
				U = d + base.B2i32(o == w)&(base.B2i32(l == w)|base.B2i32(n != w)) + 59
			} else {
				U = d + -306
			}
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
			V = base.I32_wrap_i64(ao)
			if ao < 0 {
				W = V + 7
			} else {
				W = V
			}
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = T + 1
			X = base.I32_wrap_i64(y)
			if y < 0 {
				q = X + 86400
			} else {
				q = X
			}
			aC = base.I32_div_u_s(q, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(ap) + 100
			Y = 60
			Z = base.I32_div_u_s(q, Y)
			aD = base.I32_rem_u_s(Z, Y)
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
			if 9 < uint32(p) {
				aa = -10
			} else {
				aa = 2
			}
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa + p
			*(*int32)(unsafe.Add(a, uint32(c))) = q - Z*60
			x = 0
		}
	}
	if x < 0 {
		*(*int32)(unsafe.Add(a, _consts[130])) = 61
		aq = -1
	} else {
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aJ
		aK = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aO
		aq = ag
	}
	m.G0 = b + 64
	return aq
}
func Fn25554(m *base.Module, l0 int32) int32 {
	a := m.M
	var aV, d, q, X, Y, g, r, aW, Z, s, b, t, aa, aX, aY, aZ int32
	var a0, ab, u, v, ac, ad, ae, af, a1, a2, w, a3, h, ag, i, ah int32
	var ai, x, y, z, aj, A, ak, B, al, a4, a5, j, am, k, an, ao int32
	var C, D, E, ap, F, aq, G, ar, as, at, a6, e, a7, H, c, I int32
	var au, J, K, av, L, aw, ax, l, ay, az, aA, aB, aC, aD, aE, aF int32
	var N, n, a8, aG, a9, O, f, P, ba, o, aH, p, aI, aJ, Q, R int32
	var S, aK, T, aL, U, aM, aN, aO, bb, V int32
	var aP, W, aQ, aR, aS, aT, aU int64
	aV = m.G0
	d = aV - 16
	m.G0 = d
	q = Fn25551(m, -1, 4)
	a = m.M
	X = 10240
	if q < X {
		goto i
	}
	Y = X
j:
	if q == -1 {
		goto k
	}
	g = Y
l:
	r = Fn84(m, g+16, 4)
	a = m.M
	if r == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(g)<<5 | 4
	Z = r + 16
n:
	s = g
	b = Z
o:
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	if b != 0 {
		goto p
	}
	aa = Fn55(m, t)
	a = m.M
	if aa != 0 {
		ab = aa
		goto c
	}
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = 48
	u = aX
d:
	if u == b {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, _consts[130]))
	if v == 68 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, _consts[134]))
	if ac != 0 {
		ae = ac
		goto s
	}
	ad = 89449904
	*(*int32)(unsafe.Add(a, _consts[134])) = ad
	ae = ad
s:
	if 76 < uint32(v) {
		goto t
	}
	af = v
u:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[135]))))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	w = Fn25110(m, a1+68806348, a2)
	a = m.M
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	ag = Fn25635(m, w)
	a = m.M
	i = Fn25617(m, w, ag)
	a = m.M
	ah = 1
	ai = Fn83(m, i<<(uint(ah)%32)+4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	if i < ah {
		goto e
	}
	x = w
	y = ag
	z = ai
	aj = i
v:
	A = Fn25613(m, z, x, y, h+8)
	a = m.M
	if A == -1 {
		goto e
	}
	ak = 0
	if ak < A {
		goto w
	}
	B = ak
x:
	al = aj + -1
	if al != 0 {
		x = x + B
		y = y - B
		z = z + 2
		aj = al
		goto v
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = i
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = a4 ^ -1
f:
	m.G0 = d + 16
	return V
i:
	Y = q
	goto j
k:
	g = 1024
	goto l
m:
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = 48
	Z = aW
	goto n
y:
	P = 68766910
	ba = m.G0
	o = ba - 16
	m.G0 = o
	aH = Fn25635(m, P)
	a = m.M
	p = Fn25617(m, P, aH)
	a = m.M
	aI = 1
	aJ = Fn83(m, p<<(uint(aI)%32)+4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	if p < aI {
		goto g
	}
	Q = P
	R = aH
	S = aJ
	aK = p
z:
	T = Fn25613(m, S, Q, R, o+8)
	a = m.M
	if T == -1 {
		goto g
	}
	aL = 0
	if aL < T {
		goto A
	}
	U = aL
B:
	aM = aK + -1
	if aM != 0 {
		Q = Q + U
		R = R - U
		S = S + 2
		aK = aM
		goto z
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = p
	m.G0 = o + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	if b == 0 {
		goto C
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	aN = base.I32_wrap_i64(aU)
	aO = int32(1) << (uint(aN) % 32)
	Fn86(m, b-aO, int32(int64(aO)+int64(base.I32_wrap_i64(int64(uint64(aU)>>5)))), aN)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = bb ^ -1
	goto f
r:
	e = s << 1
	if e != 0 {
		goto D
	}
	Fn88(m, b)
	a = m.M
	f = 0
a:
	if f != 0 {
		s = e
		b = f
		goto o
	}
	goto y
q:
	a5 = m.G0
	j = a5 - 16
	m.G0 = j
	am = Fn25635(m, b)
	a = m.M
	k = Fn25617(m, b, am)
	a = m.M
	an = 1
	ao = Fn83(m, k<<(uint(an)%32)+4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	if k < an {
		goto h
	}
	C = b
	D = am
	E = ao
	ap = k
E:
	F = Fn25613(m, E, C, D, j+8)
	a = m.M
	if F == -1 {
		goto h
	}
	aq = 0
	if aq < F {
		goto F
	}
	G = aq
G:
	ar = ap + -1
	if ar != 0 {
		C = C + G
		D = D - G
		E = E + 2
		ap = ar
		goto E
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = k
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	if b == 0 {
		goto H
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	as = base.I32_wrap_i64(aP)
	at = int32(1) << (uint(as) % 32)
	Fn86(m, b-at, int32(int64(at)+int64(base.I32_wrap_i64(int64(uint64(aP)>>5)))), as)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = a6
	goto f
c:
	u = ab
	goto d
p:
	aY = Fn25635(m, t)
	a = m.M
	if !(uint32(aY+1) <= uint32(s)) {
		aZ = 0
		*(*int32)(unsafe.Add(a, _consts[130])) = 68
		u = aZ
		goto d
	}
	a0 = Fn60(m, b, t)
	a = m.M
	ab = a0
	goto c
t:
	af = 0
	goto u
w:
	B = A
	goto x
F:
	G = F
	goto G
D:
	if b == 0 {
		a7 = Fn83(m, e)
		a = m.M
		f = a7
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	H = base.I32_wrap_i64(W)
	c = int32(1) << (uint(H) % 32)
	I = int32(int64(c) + int64(e))
	au = I + 4
	if uint32(au) < uint32(I) {
		goto I
	}
	J = au
J:
	if uint32(c) < uint32(J) {
		goto K
	}
	K = c
L:
	av = b - c
	L = base.I32_wrap_i64(int64(uint64(W) >> 5))
	aw = int32(int64(c) + int64(L))
	ax = aw + 4
	if uint32(c) < uint32(ax) {
		goto M
	}
	l = c
N:
	if 32768 < uint32(l) {
		goto O
	}
	ay = base.I32_clz(K + -1)
	if ay == 0 {
		goto b
	}
	aQ = 1
	az = 32
	aR = 65535
	if base.I32_wrap_i64(aQ<<(uint(base.I64_extend_i32_u(az-base.I32_clz(l+-1))&aR)%64)) != base.I32_wrap_i64(aQ<<(uint(base.I64_extend_i32_u(az-ay)&aR)%64)) {
		goto b
	}
P:
	O = int32(int64(av) + int64(c))
Q:
	*(*int64)(unsafe.Add(a, uint32(O+-8))) = W&31 | base.I64_extend_i32_u(e)<<5
	f = O
	goto a
I:
	J = -1
	goto J
K:
	K = J
	goto L
b:
	aE = Fn84(m, I, H)
	a = m.M
	if aE == 0 {
		goto R
	}
	aF = int32(int64(aE) + int64(c))
	if uint32(e) < uint32(L) {
		goto S
	}
	N = L
T:
	if N == 0 {
		goto U
	}
	n = 0
V:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	*(*uint8)(unsafe.Add(a, uint32(aF+n))) = uint8(a8)
	aG = n + 1
	if uint32(aG) < uint32(N) {
		n = aG
		goto V
	}
U:
	Fn86(m, av, aw, H)
	a = m.M
	O = aF
	goto Q
O:
	aS = 1
	aA = 32
	aB = 65539
	aC = 16
	aD = -1
	aT = 65535
	if base.I32_wrap_i64(aS<<(uint(base.I64_extend_i32_u(aA-base.I32_clz(int32(uint32(l+aB)>>(uint(aC)%32))+aD))&aT)%64)) == base.I32_wrap_i64(aS<<(uint(base.I64_extend_i32_u(aA-base.I32_clz(int32(uint32(K+aB)>>(uint(aC)%32))+aD))&aT)%64)) {
		goto P
	}
	goto b
M:
	l = ax
	goto N
R:
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = 48
	f = a9
	goto a
S:
	N = e
	goto T
A:
	U = T
	goto B
}
