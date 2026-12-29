package p146

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p145"
	"math"
	"unsafe"
)

func Fn119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, b, f, g, d, c, h, e, p, q, r, i, s, j, k int32
	var l, t, u int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l3+-1 < n {
		l = g
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l2
	h = l3
	e = g ^ -1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143418
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143419
	if c < 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143420
	if d == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c+12))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143421
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = q ^ e&255
	if r <= i {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+i<<2)))
	j = s ^ int32(uint32(e)>>8)
	k = h + -1
	if 0 < k {
		c = c + 1
		h = k
		e = j
		goto e
	}
	l = j ^ -1
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = b + 32
	return
a:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn139(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, i, c, j, d, k, l, n, o, p, e, q, r int32
	var s int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174406
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	Fn134(m, l0, 2, 3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174407
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = c | 1
	Fn140(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174408
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn133(m, l0, 256, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174409
	Fn141(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if 8 < n-o+11 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174410
	Fn134(m, l0, 2, 3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174411
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn133(m, l0, 256, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174412
	Fn141(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 7
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
a:
	return
}
func Fn229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, d, p, q, r, s, t, f, g, h, u int32
	var i, e, v, j, w, x int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94878
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94879
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn220(m, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 32 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94883
	d = Fn22911(m, 82587408)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94884
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn1605(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94885
	Fn22925(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if f != 0 {
		goto d
	}
	g = 12
e:
	h = l1 + g
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if f != 0 {
		goto f
	}
	i = 1
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = u + i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94881
	e = Fn22911(m, 82497816)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94882
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 8729 {
		goto h
	}
	j = c
i:
	Fn236(m, e, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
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
d:
	g = 16
	goto e
f:
	i = -1
	goto g
h:
	j = 32
	goto i
}
func Fn466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, p, q, r, c, s, e int32
	var t, f, u, v int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 115027
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115028
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115029
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = n
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115030
	if l0 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 115031
	goto a
b:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-5419) < 2 {
		e = l0
		goto f
	}
	c = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115031
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	e = c
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f = t
	goto d
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, b, l, n, o, e, p, g, c, q, h, r, s, t, u int32
	var i, v, j, w, d, x, y int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110793
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110794
	e = Fn527(m, l0, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110795
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110796
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	c = Fn24991(m, l0, g, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110797
	if c == h {
		d = 0
		goto b
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if u&-2 == 5366 {
		j = c
		goto e
	}
	i = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		d = r
		goto b
	}
	j = i
e:
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = w
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return d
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
func Fn938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, d, o, p, q, e, r, s, t int32
	var f, u, v, w, x, y, g, z int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 147285
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	l = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if l&c != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147286
	d = Fn536(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147287
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = Fn536(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != p {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 147288
	e = Fn537(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147289
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = Fn537(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != s {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 147290
	f = Fn24951(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147291
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = Fn24951(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != v {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 147292
	x = Fn939(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		g = 1
		goto d
	}
b:
	g = 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return g
a:
	return 0
}
func Fn1027(m *base.Module, l0 float64) float64 {
	a := m.M
	var e, f, b, g, h, d, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, c, D, E, F int32
	_, _, _, _, _, _, _ = e, l, p, s, v, y, B
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 139585
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139586
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = Fn24794(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139587
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = Fn24794(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139588
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = Fn24794(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139589
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = Fn24794(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139590
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = Fn24794(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139591
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = Fn24794(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139592
	c = Fn22911(m, 82591976)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 139594
	Fn22925(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, b, i, f, g, c, d, j, k, l, n, o, p, q, r int32
	var s int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147183
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147184
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f <= 0 {
		goto c
	}
	g = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147185
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if f == 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147186
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if j&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147187
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147188
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if d != 0 {
		goto e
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
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147189
	q = Fn2054(m, l-p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return q
c:
	Fn22930(m)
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
func Fn1151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, b, l, h, n, c, o, d, p, i, q, e, r, s, j int32
	var t, f, u int32
	_ = r
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141500
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = h | 1
	Fn994(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141501
	c = Fn626(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141502
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn997(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141503
	i = Fn627(m, l0, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i == 0 {
		f = d
		goto b
	}
	e = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = Fn1152(m, d, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141503
	j = Fn627(m, l0, l1, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto d
	}
	f = d
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return f
a:
	return 0
}
func Fn1169(m *base.Module) {
	a := m.M
	var f, g, b, h, d, i, c, j, k, e, l, n, o, p, q, r int32
	var s, t int32
	_ = k
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109483
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 82563936)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109484
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109485
	c = Fn22911(m, 82563680)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109486
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	k = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109487
	e = *(*int32)(unsafe.Add(a, _consts[14]))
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
	return
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	s = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
}
func Fn1238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, i, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _, _ = e, r, u, x, A
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134510
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134511
	c = Fn22911(m, 83713752)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134512
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn24747(m, c, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134513
	o = Fn514(m, l0, l1, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134514
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	r = Fn24794(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134515
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	u = Fn24794(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134516
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	x = Fn24794(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134517
	z = *(*int32)(unsafe.Add(a, _consts[24]))
	A = Fn24794(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return l2
a:
	return 0
}
func Fn1255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p int32
	var q, r, s, t float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153871
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153872
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn1247(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153873
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153874
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = Fn1247(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153876
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153877
	if d == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	r = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(q, r)
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	t = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(s, t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153878
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	l = Fn1247(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn1256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p int32
	var q, r, s, t float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153879
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153880
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn1247(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153881
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153882
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = Fn1247(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153883
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153884
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153885
	if d == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	r = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_sub(q, r)
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	t = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_sub(s, t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153886
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	l = Fn1247(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn1615(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, g, h, p, q, d, r, e, s, t, u, v, w int32
	var x, y, i, j, z, k, f, A, c, B, C int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if -1 < h {
		c = g
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	d = h<<2 + q
	if d == p {
		c = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r != 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 480
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = s
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y != 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 481
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	k = i<<2 + z
	if -1 < i {
		goto d
	}
	f = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	c = 1
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return c
f:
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
d:
	f = j
	goto e
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, p, c, f, q, g, h, r, d int32
	var s, t, u, v int32
	_ = l
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 50972
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = Fn4163(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l3|l2 < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50973
	if l1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o-l3 < l2 {
		goto b
	}
	e = 0
	if l3 == e {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50974
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn1749(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50976
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	f = Fn22921(m, c, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f < 1 {
		goto e
	}
	g = f
f:
	h = g
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50977
	d = Fn22911(m, 82571680)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50978
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50979
	Fn22925(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = -1
	goto f
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, c, f, g, b, h, i, j, k, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _ = f, q
	e = l3
	c = l4
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2486786064384
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = Fn25510(m, 82586640)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn22907(m, i, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	if c == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 580
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2534030704640
	s = Fn23117(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e)
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
a:
	return
}
func Fn2349(m *base.Module, l0 int64) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, l, n, o, p, d, q, r int32
	var s, t int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21979
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[25]))
	if f&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = f | 1
	Fn2302(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	if l0 < -2147483648 {
		goto c
	}
	if 2147483648 <= l0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return base.I32_wrap_i64(l0)
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21980
	d = Fn22911(m, 82581424)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21981
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn1605(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21982
	Fn22925(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21983
	c = Fn22911(m, 82581424)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21984
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn1605(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21985
	Fn22925(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, c, p, q, r, h, s, t, i, f, u, j, k, g int32
	var l, v, w, x, d, e, y int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 != l1 {
		goto d
	}
	d = c
	e = 1
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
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
d:
	if l1 == 0 {
		d = c
		e = 0
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = q + r<<3
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(s+-2269) < 4294967294 {
		d = c
		e = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 27501
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(t+-2269) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27502
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	k = l1
	g = i
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27504
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if g == 0 {
		goto c
	}
	v = Fn1714(m, g, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = x
	e = v
	goto a
e:
	f = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27502
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if f == 0 {
		goto c
	}
	k = f
	g = j
	goto f
b:
	return 0
}
func Fn2830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, d, n, o, p, h, q, c, r, e, s, i, j, t int32
	var u, v, w, x, y, f, g, z int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l1 != 0 {
		goto d
	}
	f = d
	g = 0
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return g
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
d:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = o + p<<3
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q&-2 != 7514 {
		f = d
		g = n
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188655
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if r&-2 != 7514 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188656
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = l1
f:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188658
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+80))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = y
	g = w
	goto b
e:
	e = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188656
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	i = e
	goto f
a:
	return 0
}
func Fn3028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, c, k, g, l, n, o, p, f, q, r, s, t, h int32
	var u, v, w, x, d, e, y int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 != l1 {
		goto c
	}
	d = c
	e = 1
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l1 == 0 {
		d = c
		e = 0
		goto a
	}
	k = 0
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(g+l<<3)+16))
	if uint32(n+-3797) < 4294967290 {
		d = c
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50451
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(g+o<<3)+104))
	f = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50453
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	h = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if f == 0 {
		goto d
	}
	v = Fn1714(m, f, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		d = x
		e = v
		goto a
	}
b:
	return 0
}
func Fn3232(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, c, n, o, p, d, q, e, r, h int32
	var s, t, u, v, w, x int32
	_, _ = i, s
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 239749369430019
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55822
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55823
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55824
	p = *(*int32)(unsafe.Add(a, _consts[28]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55826
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55828
	if e == h {
		goto b
	}
	s = Fn1586(m, e, 41)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55829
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
func Fn3294(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, n, o, g, c, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B int32
	var h, d int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55326
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = f | 1
	Fn3285(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55328
	n = Fn3295(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 1
	c = Fn2875(m, n, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55329
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55330
	h = 53
	q = Fn2895(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	if q == s {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55331
	t = Fn2895(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[31]))
	if t != v {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55332
	w = Fn2889(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = h
		goto b
	}
e:
	d = 52
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55333
	y = Fn3372(m, 1, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return y
	}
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
}
func Fn3437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, k, l, n, o, p, q, c, d, r, e, s, t, u int32
	var i, v, w int32
	var g, h int64
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192954
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == f {
		c = f
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if 4294967293 < uint32(o+-7787) {
		c = l1
		goto c
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192955
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn3417(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192957
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	e = Fn3417(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192958
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192959
	if e == 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if g == h {
		goto d
	}
	i = base.B2i32(h < g) - base.B2i32(g < h)
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return i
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
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = t - u
	goto e
}
func Fn3627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, f, c, d, k, l, n, o, p, g, q, h, e, r int32
	var s, t, u, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 < l1 {
		goto c
	}
	if l2 <= l1 {
		h = f
		goto d
	}
	c = l1
	d = (l0+15)&-4 + l1<<2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 852
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 853
	if l1 < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k <= c {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	g = c + 1
	if l2 != g {
		c = g
		d = d + 4
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 854
	e = Fn22911(m, 82573472)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 855
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 856
	Fn22925(m, e)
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
func Fn3666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, c, d, j, k, f, l, n, o, p, e, q, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4367
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	d = int32(uint32(l1) >> 5)
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4368
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k <= d {
		goto e
	}
	f = (c+15)&-4 + d<<2
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4369
	*(*int32)(unsafe.Add(a, uint32(f))) = l & base.I32_rotl(int32(-2), l1&31)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != n+-1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4370
	Fn3667(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
e:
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4371
	e = Fn22911(m, 82571680)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4373
	Fn22925(m, e)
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
func Fn3711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, f, g, d, h, n, c, i, o, j, p, q, r, s int32
	var t, u, k, v int32
	_, _ = q, s
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17789754540036
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if l0 == e {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g+-1 < 1 {
		k = f
		goto c
	}
	d = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4143
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4144
	h = Fn4463(m, l1, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4145
	c = d + -1
	i = Fn3618(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4146
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn3618(m, l0, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4147
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	q = Fn3621(m, l0, c, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4148
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = Fn3621(m, l0, h, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 1 < c {
		d = c
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	k = u
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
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
func Fn3781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, c, f, r, s, t, g, u, v, w, x, y, z int32
	var A, B, C, h, i, j, D, E int32
	var d, e, k, l, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 801986358280194
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == o {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	g = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		j = g
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186728
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186729
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+104))
	d = m.T0[x].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186730
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	e = m.T0[B].(func(*base.Module, int32, int32) float64)(m, c, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186731
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = base.F64_gt(d, e) - base.F64_gt(e, d)
	if h != 0 {
		i = h
		goto d
	}
	k = float64(1)
	l = base.F64_div(k, d)
	n = base.F64_div(k, e)
	i = base.F64_eq(e, e) - base.F64_eq(d, d) + base.F64_gt(l, n) - base.F64_gt(n, l)
d:
	j = i
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return j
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
func Fn3811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, n, o, p, d, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49753
	c = Fn3595(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49755
	o = Fn25510(m, 82571160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = Fn22907(m, o, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49756
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = Fn22907(m, 82491272, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
}
func Fn3849(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, e, l, f, n, g, o, p, q, r, s int32
	var t, u, d, v, w, x int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8693
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn22911(m, 82662792)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8694
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn3595(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8695
	if f == 0 {
		g = h
		goto c
	}
	n = base.I32_div_s(f+-1, int32(32))
	g = n + 1
c:
	o = Fn22907(m, 82492552, g)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[17]))
		s = *(*int32)(unsafe.Add(a, _consts[18]))
		t = base.I32_div_s(c-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8696
	d = Fn22911(m, 82584184)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8697
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8698
	Fn22925(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, p, f, d, g, h, q, i, r int32
	var s int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 8726
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l0 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8727
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	e = Fn2005(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8728
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn3849(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8729
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8730
	Fn3853(m, c, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 8731
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f < 1 {
		goto c
	}
	d = (l1 + 15) & -4
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8732
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn3853(m, c, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = g + -1
	if i != 0 {
		d = d + 4
		g = i
		goto d
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return c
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
func Fn3887(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, i, b, j, k, l, n, o, p, q, c, r, d, s, g, t int32
	var u, h, e, v, w, x, y int32
	_, _ = t, v
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16742
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == f {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16743
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = Fn1709(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if k <= l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16744
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = Fn1709(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16745
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = o - p
	Fn1571(m, c, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d < 1 {
		goto d
	}
	g = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16747
	t = Fn1586(m, c, 32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = g + -1
	if h != 0 {
		g = h
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16749
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	v = Fn1849(m, e, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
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
func Fn4242(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, u, b, v, d, k, l, w, n, e, f, o, g, h, x, y int32
	var p, q, z, i, A, j, r, s, t, B, C int32
	c = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 349756366782466
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == c {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = Fn1709(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l <= k {
		t = c
		goto c
	}
	n = 0
	e = k
	f = n
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81436
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if g == 0 {
		goto b
	}
	x = Fn1702(m, g, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81438
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if h == p {
		goto b
	}
	q = Fn1730(m, h, x, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= q {
		goto e
	}
	j = f
	r = 1
f:
	s = e + 1
	if l != s {
		e = s
		f = j
		o = r
		goto d
	}
	t = j + int32(uint32(q)>>31)
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return t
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
e:
	i = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = f + base.B2i32(o != i) + base.B2i32(A != i)
	r = i
	goto f
}
func Fn4722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, e, c, n, o, p, q, r, d, s, t, u, f, v int32
	var w, x, g, h, y, i, j, z int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l2 < l1 {
		i = e
		j = k
		goto c
	}
	c = l2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58628
	if l4 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58629
	o = Fn4957(m, l4, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58630
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4958(m, l4, q, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58632
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+116))
	f = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, l3, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f <= -1 {
		goto e
	}
	h = c
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = y
	j = h
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return j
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58633
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4958(m, l4, w, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = c + -1
	if l1 <= g {
		c = g
		goto d
	}
	h = f
	goto f
}
func Fn4879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, i, b, j, f, g, k, c, d, l, n, o, p, q, r, s int32
	var t, u, v, h, w, x int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14902
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l3 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14903
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	f = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	g = Fn4880(m, l0, l1, f, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if g < 0 {
		goto c
	}
	d = g
d:
	if l1 < d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14905
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+116))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = p
f:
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
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14907
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+184))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l1, d, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
	goto f
c:
	d = f
	goto d
}
func Fn4892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, d, q, c, r, s int32
	var t, u, v, e, w, x int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 38937
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l3 == f {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38938
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38939
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
d:
	if l1 < d {
		e = -1
		goto e
	}
	q = 257
	*(*uint16)(unsafe.Add(a, uint32(l3)+46)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 38941
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+116))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = u
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return e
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
	p = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	d = p
	goto d
b:
	return 0
}
func Fn5017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, l, n, c, o, p, q, r, f, s, t int32
	var u, d, v, w, x, y, z, g, A, B int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3561
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = Fn5014(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3562
	l = Fn5018(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3563
	c = Fn22911(m, 82590736)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3565
	q = Fn5008(m, e, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3566
	f = Fn5016(m, q, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3568
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	t = Fn1573(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return g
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3570
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+68))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto c
}
func Fn5107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, b, k, c, l, d, n, o, p, q, r, e, s, t int32
	var u, v, f, g, w, x, y int32
	_ = p
	h = l1
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3771
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 82713160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3772
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82654536)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3773
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3661(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3774
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 18378165059584
	Fn4466(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3776
	f = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if l0 == f {
		goto b
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(f == g))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(base.B2i32(w == g))
b:
	if l0 == 0 {
		goto c
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(x)
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(h)
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return c
a:
	return 0
}
func Fn5237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, g, c, l, n, o, e, p, q, d, f, r, h, i int32
	var s, t, u int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l2 < 128 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8799
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = Fn5118(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8800
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8801
	e = n + l*(l1>>7)
	if e < 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= e {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = (c+13)&-2 + e<<1
	i = q
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return s
a:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8802
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8803
	f = l2 + l1
	if f < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r <= f {
		goto a
	}
	h = (d+13)&-2 + f<<1
	i = g
	goto e
b:
	return 0
}
func Fn5326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, e, n, f, o, c, p, q, r, g, s int32
	var t, u, v int32
	var h int64
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156289564934149
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82735896)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36390
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn22911(m, 82736152)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36391
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	f = Fn22911(m, 82736408)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36392
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	c = Fn22911(m, 82736664)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36393
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	q = Fn25510(m, 82734240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = Fn22907(m, q, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36394
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = Fn5314(m, f, d, e, c, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 48
		return t
	}
a:
	return 0
}
func Fn5337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, o, c, f, d, p, q, g, r int32
	var s, t, u, v, w, x, y int32
	_, _ = r, t
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48505
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[5]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48506
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48508
	if d == 0 {
		goto c
	}
	p = Fn1709(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48510
	g = 0
	r = Fn1848(m, c, g, d, g, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48511
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	t = Fn1849(m, c, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48512
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = Fn1573(m, c)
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
func Fn5389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, f, k, l, n, e, o, g, p, q, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 816378793689090
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190079
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190080
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190081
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
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if base.B2i32(uint32(n+-6523) < 2) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190081
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = l1
e:
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190082
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + p
	m.G0 = b + 32
	return 1
d:
	e = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190081
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	g = e
	goto e
b:
	return 0
}
func Fn5410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, f, c, d, n, o, g, p, q, e, r, h, i int32
	var s, t, u, v int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121466
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121470
	h = c
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.G0 = b + 32
	return base.B2i32(i < t)
c:
	Fn22930(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121470
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = e
	i = r
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121467
	if d < 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121469
	if l1 == 0 {
		goto a
	}
	p = Fn5368(m, l1, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto d
	}
	goto g
b:
	return 0
}
func Fn5590(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, k, b, l, d, e, n, j, f, c, o, g, p, q, r, s int32
	var t, u, h, v, w, x, y, z int32
	i = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44525925957634
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == i {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = 0
	j = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10368
	if e == n {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = Fn4067(m, f, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10372
	p = *(*int32)(unsafe.Add(a, _consts[33]))
	if c == g {
		h = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-1) < 2 {
		h = c
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = t
c:
	v = Fn1736(m, p, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return base.B2i32(v != x)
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
func Fn5813(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, d, n, o, p, q, r, f, s, g, t, h int32
	var u, e, v, c, w, x int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 450477644840961
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if n&1 != 0 {
		goto d
	}
	Fn5900(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, _consts[35]))
	if d == p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	if d == q {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[38]))
	if d != r {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104886
	f = 89438952
	s = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if s&1 == 0 {
		e = f
		goto b
	}
	c = f
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = b + 32
	return x
c:
	return 0
b:
	Fn10057(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	c = e
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104888
	h = 89439084
	u = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if u&1 != 0 {
		c = h
		goto a
	}
	e = h
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104887
	g = 89439088
	t = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if t&1 == 0 {
		e = g
		goto b
	}
	c = g
	goto a
g:
	c = l0 + 72
	goto a
}
func Fn6282(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, d, e, r, c, s, f, t, g, l, n, h, u int32
	var v, w, i, j, k, x, y, z, A, B int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 455382497492993
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == o {
		goto b
	}
	e = Fn3477(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106029
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = Fn3478(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	g = t << 3
	l = *(*int32)(unsafe.Add(a, uint32(f+g)+16))
	if uint32(l+-5062) < 4294967261 {
		goto d
	}
	n = l + -5031
	if 24 < uint32(n) {
		i = c
		j = f
		k = g
		goto c
	}
	if int32(1)<<(uint(n)%32)&16908289 == 0 {
		i = c
		j = f
		k = g
		goto c
	}
d:
	h = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	i = h
	j = w
	k = v << 3
c:
	x = *(*int32)(unsafe.Add(a, uint32(j+k)+208))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, i)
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
}
func Fn6703(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, l, n, o, f, p, q, e, r, s int32
	var t, g, u, v, w, x, y int32
	_ = v
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194039
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 82646704)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194041
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+216))
	f = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194042
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3617(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194044
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+216))
	g = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194046
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	v = Fn3482(m, c, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return c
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
}
func Fn6805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, d, o, f, p, e, q, r, s int32
	var g, t, u, v, w int32
	var x, y float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 825140526972931
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+228))
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192119
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	f = Fn22911(m, 82797704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192121
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+228))
	g = m.T0[s].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192123
	x = *(*float64)(unsafe.Add(a, uint32(d)+24))
	y = *(*float64)(unsafe.Add(a, uint32(d)+32))
	Fn6762(m, f, g, x, y)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
a:
	return 0
}
func Fn7140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, f, d, k, e, l, n, o int32
	var p, q, r, s float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202171
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn7141(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202173
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn6848(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202174
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202175
	if d == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202176
	r = *(*float64)(unsafe.Add(a, uint32(d)+16))
	s = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 83039216)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202177
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_add(base.F64_mul(base.F64_sub(s, r), float64(0.5)), float64(0))
		*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_sub(p, q)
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
func Fn7182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, f, d, k, e, l, n, o int32
	var p, q, r, s float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202503
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn7186(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202505
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn6611(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202507
	if d == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202508
	e = Fn22911(m, 83039216)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202509
		r = *(*float64)(unsafe.Add(a, uint32(d)+16))
		s = *(*float64)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(s, r)
		*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_mul(base.F64_sub(p, q), float64(0.5))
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
func Fn7191(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, j, b, k, l, n, o, d, c, p, h, q, r, e, s, t int32
	var f, i, u, v, w, x, y, z, A, B, C int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 205094
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205096
	d = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	c = Fn3618(m, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205098
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	if c == h {
		f = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if base.B2i32(uint32(e+-5771) < 2064)&base.B2i32(uint32(e+-7641) < 4294965510)&base.B2i32(uint32(e+-7833) < 4294967128) != 0 {
		f = c
		goto c
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
c:
	i = 0
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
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
	return
}
func Fn7314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, e, q, f, g, h, i, j, k, r, s int32
	var t, u int32
	var c int64
	_ = l
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 864929104003080
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = Fn22911(m, 82817400)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201383
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201384
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 864980643610624
	Fn7250(m, d, r, e, k, j, i, l1, h, g, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 64
		return d
	}
a:
	return 0
}
func Fn7315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, e, q, f, g, h, i, j, k, r, s int32
	var t, u int32
	var c int64
	_ = l
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 864967758708744
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = Fn22911(m, 82817400)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201392
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = Fn6602(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201393
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 864980643610624
	Fn7250(m, d, r, e, k, j, i, h, l1, g, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 64
		return d
	}
a:
	return 0
}
func Fn7322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, f, d, k, e, l, n, o int32
	var p, q, r, s float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202766
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn7325(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202768
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn6611(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202769
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202770
	if d == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202771
	r = *(*float64)(unsafe.Add(a, uint32(d)+16))
	s = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 83039216)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202772
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_mul(base.F64_sub(s, r), float64(0.5))
		*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_sub(p, q)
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
func Fn7493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, c, k, l, n, f, o, d, p, q, r int32
	var s, t, u float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209013
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	s = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	e = Fn7478(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209015
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+228))
	f = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209016
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if e == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209017
	if f == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209018
	u = *(*float64)(unsafe.Add(a, uint32(f)+24))
	d = Fn22911(m, 83039216)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209019
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = s
		*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_sub(t, u)
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return d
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
func Fn7498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, f, d, k, e, l, n, o int32
	var p, q, r, s float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209020
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn7478(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209022
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn6611(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209023
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209024
	if d == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209026
	r = *(*float64)(unsafe.Add(a, uint32(d)+16))
	s = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 83039216)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209027
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(s, r)
		*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(p, base.F64_mul(q, float64(-0.5)))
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
func Fn7556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, f, d, k, e, l, n, o int32
	var p, q, r, s float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205551
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn7478(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205553
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn6611(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205555
	if d == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205556
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205557
	r = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	e = Fn22911(m, 83039216)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205558
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(p, r)
		*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(s, base.F64_mul(q, float64(-0.5)))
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
func Fn7885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, h, b, i, j, k, l, f, c, d, n, o, g, p, q, r int32
	e = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l4 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124189
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 533318974046208
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	j = Fn7813(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	if l2 < l1 {
		goto b
	}
	if j != 0 {
		goto d
	}
	f = 45
e:
	c = 0
f:
	if c&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124190
	d = Fn7812(m, l0, l1+c, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto h
	}
	Fn7814(m, d, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
g:
	g = c + 1
	if l1+g <= l2 {
		c = g
		goto f
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 48
	return
h:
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124193
	Fn7815(m, l0, l1, l2, l3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
d:
	f = 9472
	goto e
}
func Fn7911(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var j, k, b, l, e, c, n, o, p, q, g, r, f, s, t, u int32
	var d, v, w, x, y, h, z, i, A, B int32
	var C float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 580262966591489
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == j {
		goto a
	}
	c = Fn3618(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135106
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-862) < 26 {
		f = c
		goto c
	}
	g = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	f = g
c:
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 750 {
		i = d
		goto d
	}
	h = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	i = h
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	C = *(*float64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = b + 32
	return C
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
b:
	return float64(0)
}
func Fn7913(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var j, k, b, l, e, c, n, o, p, q, g, r, f, s, t, u int32
	var d, v, w, x, y, h, z, i, A, B int32
	var C float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 580293031362561
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == j {
		goto a
	}
	c = Fn3618(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-862) < 26 {
		f = c
		goto c
	}
	g = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	f = g
c:
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135115
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 750 {
		i = d
		goto d
	}
	h = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	i = h
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	C = *(*float64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = b + 32
	return C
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
b:
	return float64(0)
}
func Fn8166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, f, g, n, o, c, d, e, p, q, h, r int32
	var s, t, u, v, w int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if l == i {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126724
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126725
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn8105(m, l1, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if o == 0 {
		goto d
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126726
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 == c {
		goto b
	}
	if d == 0 {
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126727
	e = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126728
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3617(m, e, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = e
e:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	u = base.I32_div_s(l1-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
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
a:
	return
}
func Fn8651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, d, n, o, p, q, r, s int32
	var t, u, v, w, e, x, y int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64889
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64891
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
b:
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if base.B2i32(uint32(k+-1439) < 12) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64891
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	d = l1
e:
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+148))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64892
	s = *(*int32)(unsafe.Add(a, _consts[39]))
	t = Fn8458(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return e
d:
	c = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64891
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	d = c
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64893
	v = Fn8460(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
	goto g
}
func Fn9432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, h, b, i, e, j, f, k, c, l, g, n, o, p, q, r int32
	var s, t, u int32
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 473404180267012
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l1 == d {
		goto b
	}
	e = Fn17649(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 110224
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110225
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	f = Fn18271(m, l5, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110226
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82918848)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110227
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	n = Fn17999(m, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	t = *(*int32)(unsafe.Add(a, uint32(b)))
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
}
func Fn9506(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, g, k, c, l, n, d, o, p, e, q, f, r int32
	var s, t, u, v, w, x int32
	_ = s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 676981335130114
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157623
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157624
	d = Fn1572(m, c, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157626
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	e = Fn1572(m, d, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157628
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn2225(m, e, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157630
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	s = Fn1586(m, f, 41)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157631
	u = Fn1573(m, c)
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
func Fn9679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, b, n, c, d, o, f, g, p, h, q, r, e, i, j int32
	var s, t, u, v, w, x, y, z int32
	_ = q
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l2 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105402
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if c == o {
		goto a
	}
	g = Fn12312(m, c, f, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105404
	if d == h {
		goto a
	}
	q = Fn3413(m, d, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105406
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == i {
		goto a
	}
	s = Fn12312(m, e, j, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[17]))
		w = *(*int32)(unsafe.Add(a, _consts[18]))
		x = base.I32_div_s(l0-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
		goto d
	}
b:
	return
}
func Fn9924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, o, p int32
	var e, f int64
	_ = g
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 582693918081026
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 135667
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4626322717216342016
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135670
	d = Fn22911(m, 82922584)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	f = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135672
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
func Fn10254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = o, r
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80271
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = Fn20800(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80273
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80274
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80275
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	d = Fn1572(m, c, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80277
	o = Fn1626(m, d, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80278
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	r = Fn1572(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
func Fn10262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = o, r
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80249
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80250
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = Fn20800(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80251
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80252
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80253
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	d = Fn1572(m, c, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80255
	o = Fn1626(m, d, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80256
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	r = Fn1572(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80257
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
func Fn10299(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, e, o, p, q, r int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103315
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83039216)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103317
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103318
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+192))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103319
	e = Fn13825(m, base.F64_sub(l4, l3))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103321
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+120))
	m.T0[r].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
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
func Fn10301(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, e, o, p, q, r int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103344
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83039216)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103345
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103346
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103347
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+192))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103348
	e = Fn13861(m, base.F64_sub(l4, l3))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103350
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+120))
	m.T0[r].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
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
func Fn10438(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, e, c, o, p, q, r, g, s, d, t, u, f int32
	var v, h, i, w, j, x, y int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 766896475471875
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == k {
		goto b
	}
	c = Fn3603(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 178559
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967293 < uint32(r+-6825) {
		d = c
		goto c
	}
	g = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	if t == u {
		goto d
	}
	j = d
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 178560
	f = Fn22911(m, 82957632)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 178561
	Fn10427(m, f, i, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = f
	goto e
}
func Fn10439(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, e, c, o, p, q, r, g, s, d, t, u, f int32
	var v, h, i, w, j, x, y int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 766922245275651
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == k {
		goto b
	}
	c = Fn3603(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 178565
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967293 < uint32(r+-6825) {
		d = c
		goto c
	}
	g = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	if t == u {
		goto d
	}
	j = d
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 178566
	f = Fn22911(m, 82957632)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	i = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 178567
	Fn10427(m, f, i, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = f
	goto e
}
func Fn11195(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, e, j, c, k, f, l, d, n, o, p, q int32
	var r, s, t, u, v float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160664
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = Fn11190(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = Fn17957(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160667
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn11190(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160669
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn18004(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160670
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160671
	if c == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160672
	t = Fn11193(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		u = *(*float64)(unsafe.Add(a, uint32(c)+24))
		v = *(*float64)(unsafe.Add(a, uint32(d)+24))
		m.G0 = b + 32
		return base.F64_add(v, base.F64_add(u, base.F64_add(t, base.F64_add(r, s))))
	}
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
}
func Fn11217(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64) {
	a := m.M
	var g, h, b, i, e, j, c, k, l, n, o, d, p, f, q, r int32
	var s, t, u, v int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 154690
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = Fn13861(m, base.F64_sub(l4, l3))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154691
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154693
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154694
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154696
	if d == f {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+120))
	m.T0[s].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn11458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, c, n, o, p, q, r, d int32
	var s, t, u, v, w int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128521
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l2 == e {
		c = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if j&-2 == 3960 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128522
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-1) < 2 {
		d = l3
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128523
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn10752(m, l1, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128525
	u = Fn8460(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
}
func Fn11461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, c, n, o, p, q, r, d int32
	var s, t, u, v, w int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128526
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l2 == e {
		c = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if j&-2 == 3960 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128527
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-1) < 2 {
		d = l3
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128528
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128529
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn10749(m, l1, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128530
	u = Fn8460(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
}
func Fn11569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, n, o, p, q, r, e int32
	var s, t, u, v, w, x, y, z int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127245
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[5]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127246
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-6775) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127248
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
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+120))
	m.T0[v].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127249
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
func Fn11702(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, d, n, o, p, q, r, s, t, u int32
	var v, e, w, x int32
	var f, g int64
	_, _, _ = h, o, q
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if g == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169661
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169662
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169663
	d = Fn1751(m, c, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169665
	o = Fn1586(m, d, 47)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169666
	q = Fn1751(m, d, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169667
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return e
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169668
	u = Fn2085(m, f)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		e = u
		goto d
	}
a:
	return 0
}
func Fn11732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, d, p, q, r, s, e int32
	var t, u, v, w, x, y, z, f, A, B int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 801273393709057
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+108))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186563
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+128))
	e = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		f = p
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-6857) {
		f = e
		goto b
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return f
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
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = z
	goto b
a:
	return 0
}
func Fn11867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, k, b, l, e, n, f, g, h, i, j, o, c, p, q, r int32
	var s, t, u int32
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l1 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44208
	e = 89440064
	n = 0
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	if f&1 == n {
		i = e
		j = f
		goto a
	}
	c = e
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 16
	return
a:
	*(*int32)(unsafe.Add(a, _consts[48])) = j | 1
	Fn11853(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	c = i
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44209
	g = 89440068
	h = *(*int32)(unsafe.Add(a, _consts[48]))
	if h&1 != 0 {
		c = g
		goto b
	}
	i = g
	j = h
	goto a
d:
	return
}
func Fn11971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, c, k, l, n, d, o, p, q, e, r, s int32
	var f, t, u, v, w int32
	_, _ = g, p
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if j == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44439
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44441
	n = *(*int32)(unsafe.Add(a, _consts[50]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44443
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	p = Fn1572(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44444
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn1573(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44445
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = e
d:
	t = Fn11962(m, l0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44446
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	f = s
	goto d
a:
	return 0
}
func Fn12277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, e, c, l, f, n, o, p, q, g, r, d int32
	var s, t, u, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == h {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 88908
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88909
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn15668(m, l1, e, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88910
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = Fn12278(m, c, l2, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = n
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 88912
	d = Fn22911(m, 82587408)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88913
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88914
	Fn22925(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 88911
	p = Fn12279(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto e
	}
a:
	return 0
}
func Fn12314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, c, k, d, l, n, o, p, q, r, e, g, s int32
	var h, t, u, v, w, x, y, z int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93506
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn12302(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93507
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn4163(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93509
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-1) < 2 {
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
	g = Fn5741(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn9635(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c != 0 {
		goto c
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
c:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
}
func Fn12521(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, k, b, l, e, c, n, o, p, d, q, r, s, t, g, u int32
	var h, v, w, i, x, j, y, z int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 762528493731842
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == f {
		goto a
	}
	c = Fn3477(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177541
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177542
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o < p {
		goto e
	}
	j = 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return j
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
b:
	return 0
d:
	j = v
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177543
	d = Fn3478(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177545
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-7067) {
		h = d
		goto g
	}
	g = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	h = g
g:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[51]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	x = *(*int32)(unsafe.Add(a, _consts[52]))
	if i == x {
		goto c
	}
	if i == w {
		goto c
	}
	goto d
	goto d
}
func Fn12680(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, f, j, e, k, c, l, n, d, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = p, r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186733
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = Fn1568(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186734
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186735
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186736
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186737
	d = Fn1572(m, c, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186738
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186739
	p = Fn1586(m, d, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186740
	r = Fn1626(m, d, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186741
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
func Fn12689(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, n, b, o, e, d, p, g, q, h, c, f, r, s, t, i int32
	var j, k, u, v, w, x int32
	var y float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 829804861456385
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == l {
		goto c
	}
	d = Fn3618(m, e, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193207
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	h = q << 3
	c = *(*int32)(unsafe.Add(a, uint32(g+h)+16))
	if uint32(c+-2042) < 4721 {
		goto a
	}
	if uint32(c+-6765) < 456 {
		goto a
	}
	if uint32(c+-7223) < 4294961929 {
		goto a
	}
	if c&8190 == 1858 {
		goto a
	}
	if uint32(c+-1894) < 38 {
		goto a
	}
	if 105 < uint32(c+-1934) {
		i = d
		j = g
		k = h
		goto d
	}
a:
	f = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	i = f
	j = t
	k = s << 3
d:
	u = *(*int32)(unsafe.Add(a, uint32(j+k)+100))
	y = m.T0[u].(func(*base.Module, int32, int32) float64)(m, i, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return y
c:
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
	return float64(0)
}
func Fn12735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, e, f, o, p, c, q, g, r, d, s, t, u int32
	var v, h, w, i, x, y, j, z, A int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 793778675777537
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == k {
		goto b
	}
	f = Fn394(m, e, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184818
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[53]))
	c = Fn391(m, f, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184819
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r == g {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184820
	d = Fn3618(m, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184823
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-1) < 2 {
		i = d
		goto d
	}
	h = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
d:
	x = Fn1709(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
}
func Fn12808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, e, f, o, p, c, q, g, r, d, s, t, u int32
	var v, h, w, i, x, y, j, z, A int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 793237509898241
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == k {
		goto b
	}
	f = Fn394(m, e, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184692
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[53]))
	c = Fn391(m, f, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184693
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r == g {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184694
	d = Fn3618(m, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184697
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-1) < 2 {
		i = d
		goto d
	}
	h = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
d:
	x = Fn1709(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
}
func Fn13209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, f, n, o, p, e, q, r int32
	var s, t, u, v, w int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109712
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83095144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109713
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82673568)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109714
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn4057(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	e = Fn22911(m, 82646704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[17]))
		u = *(*int32)(unsafe.Add(a, _consts[18]))
		v = base.I32_div_s(c-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13268(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var f, k, b, l, d, g, h, i, j, n, c, o, p, e, q, r int32
	var s, t, u, v, w int32
	_ = r
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 459750479233026
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 107045
	g = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h = 2
	if h < g {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107046
	j = Fn5757(m, base.F64_mul(l1, float64(100)), i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107047
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107048
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107049
	e = Fn1572(m, c, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107051
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	r = Fn1586(m, e, 37)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 107052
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
c:
	i = g
	goto d
a:
	return 0
}
func Fn13378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, c, p, q, r, g, s, t, h, f, u, i, j, k int32
	var l, v, w, x, d, e, y int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 != l1 {
		goto c
	}
	d = c
	e = 1
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l1 == 0 {
		d = c
		e = 0
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = q + r<<3
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(s+-2451) < 4294967294 {
		d = c
		e = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28691
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(t+-2451) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28692
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	j = l1
	k = h
f:
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	v = Fn3990(m, k, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = x
	e = v
	goto a
e:
	f = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28692
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if f == 0 {
		goto d
	}
	j = f
	k = i
	goto f
b:
	return 0
}
func Fn13402(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, e, h, i, j, k, l, c, n, d, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	if l0 != h {
		goto c
	}
	c = 89311436
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = b + 32
	return n
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32084
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32085
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32086
	Fn22925(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = *(*int32)(unsafe.Add(a, _consts[55]))
	if l0 == i {
		c = 89338312
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[56]))
	if l0 == j {
		c = 89319136
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[57]))
	if l0 == k {
		c = 89340280
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[58]))
	if l0 != l {
		goto d
	}
	c = 89313612
	goto a
b:
	return 0
}
func Fn13429(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, o, p, q, e, d, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 27466
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = Fn25510(m, 82571160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn22907(m, i, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27467
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27468
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn2054(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27469
	z = Fn3430(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return z
}
func Fn13649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q int32
	var i, d, e, j, g, f, h float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93113
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l0 == 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93115
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	c = Fn22911(m, 83104688)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = j
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = d
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	g = base.F64_sub(j, e)
	f = float64(3)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_add(e, base.F64_div(g, f))
	h = base.F64_sub(i, d)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(d, base.F64_div(h, f))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(e, base.F64_div(base.F64_add(g, g), f))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_add(d, base.F64_div(base.F64_add(h, h), f))
	m.G0 = b + 32
	return c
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
func Fn13655(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, c, p, f, g, q, r, s, d, h, i int32
	var t, u int32
	var j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 78005196029956
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = e | 1
	Fn13656(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18163
	c = Fn22911(m, 83110488)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18164
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn13657(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18165
	r = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if r&1 != 0 {
		goto c
	}
	Fn12398(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18166
	d = 0
	h = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn13658(m, c, l0, g, i, d, d, h, d)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, c, o, e, f, p, q, r, s, g, h int32
	var t, u int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 78026670866436
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d = *(*int32)(unsafe.Add(a, _consts[59]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = d | 1
	Fn13656(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18168
	c = Fn22911(m, 83110488)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18169
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn13657(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18170
	q = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if q&1 != 0 {
		goto c
	}
	Fn12398(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18171
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn13658(m, c, l0, f, h, l1, l2, g, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, e, l, n, f, g, o, p, q, r int32
	var s int32
	var t, u float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186870
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 83101624)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186871
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186873
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	l = Fn13842(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186874
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186876
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	o = Fn13843(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186877
	u = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn13485(m, c, base.F64_mul(t, base.F64_convert_i32_s(l)), base.F64_mul(u, base.F64_convert_i32_s(o)))
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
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
func Fn14120(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, h, b, i, c, j, k, l, d, n, e, o, p, q int32
	var r, s, g float64
	_ = k
	f = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 685356521357313
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 684707981295617
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == f {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	l = *(*int32)(unsafe.Add(a, _consts[65]))
	if j != l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159573
	d = Fn14166(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159574
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+24))
	g = base.F64_add(r, float64(5))
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 48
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159575
	e = Fn14166(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)+16))
	g = base.F64_add(s, float64(30))
	goto d
b:
	return float64(0)
}
func Fn14225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, n, b, o, c, p, h, i, j, k, d, e, l, f, q, r int32
	var s, t int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if p == g {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = h*l2 + i
	e = c + l3
	l = c + l5
	f = h*l4 + i
d:
	if d != f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136963
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136964
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	Fn7793(m, l1, e, l, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = j + l3
	e = k*l2 + c
	l = k*l4 + c
	f = j + l5
	goto d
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136965
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	Fn7794(m, l1, e, d, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto f
	}
b:
	return
}
func Fn14293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, b, j, k, l, n, o, d, e, c, p, q, r, g, f int32
	var s, t, u, v, w int32
	_, _ = q, s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105729
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105730
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = Fn1573(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105731
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = Fn22911(m, 83140728)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105733
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if e == 0 {
		goto b
	}
	q = Fn3413(m, e, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105735
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == g {
		goto b
	}
	s = Fn3413(m, f, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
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
c:
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	d = o
	goto d
a:
	return
}
func Fn14345(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, e, l, f, n, g, o, c, p, q, r int32
	var s, t, u int32
	_ = q
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 244877560381441
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 209534274502657
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if e == k {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57017
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	g = Fn14256(m, f, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57018
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn14332(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57020
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		s = *(*int32)(unsafe.Add(a, _consts[68]))
		t = *(*int32)(unsafe.Add(a, _consts[69]))
		m.G0 = b + 48
		return base.B2i32(c != s) & base.B2i32(c != t)
	}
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
func Fn14547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, e, n, o, p, q, r, f, s, t int32
	var u, g, v, h, w, x int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44164
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 83152256)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44166
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn1706(m, d, e, e+l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = 0
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r - q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	if l2 < 1 {
		goto c
	}
	g = l2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn14543(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = g + -1
	if h != 0 {
		g = h
		goto d
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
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
func Fn14623(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, g, c, l, n, d, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = p, r
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 180796648325123
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == h {
		goto b
	}
	f = Fn1715(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42096
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42097
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42098
	d = Fn1572(m, c, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42099
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42100
	p = Fn1586(m, d, 33)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42101
	r = Fn1572(m, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42102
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
func Fn14670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, h, b, f, c, i, j, k, d, l, n, o, e, p, q, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2|l1|l3|l4 < g {
		goto b
	}
	if l3 < l1 {
		goto c
	}
	if !(l4 < l2) {
		*(*int32)(unsafe.Add(a, _consts[0])) = f
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 168224
	e = Fn22911(m, 82573472)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168226
	Fn22925(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 168230
	d = Fn22911(m, 82573472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168231
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168232
	Fn22925(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 168227
	c = Fn22911(m, 82573472)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168229
	Fn22925(m, c)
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
func Fn14772(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, b, j, e, c, k, l, n, o, g, p, f, q, d, r int32
	var s, t, u, v, w, x int32
	var y, z float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 565544113668097
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == h {
		goto b
	}
	c = Fn3383(m, e, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131678
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+32))
	if o == 83717536 {
		f = c
		goto c
	}
	g = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131679
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q <= 1 {
		goto d
	}
	y = *(*float64)(unsafe.Add(a, uint32((f+19)&-8)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131681
	if d != 0 {
		goto e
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
e:
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+216))
	z = m.T0[v].(func(*base.Module, int32) float64)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return base.F64_add(y, z)
d:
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
	return float64(0)
}
func Fn15093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, e, l, f, n, o, p, q int32
	var r, s float64
	_ = g
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54284
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83102656)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54286
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 233066400317441
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == k {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54287
	l = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 233070695284737
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	s = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54288
	n = Fn13563(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 48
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
func Fn15136(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, c, k, l, n, o, p, e, f, q, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 48580
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, _consts[70]))
	if d&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = d | 1
	Fn15138(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48581
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48582
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48583
	k = Fn13427(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48584
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48585
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn13413(m, l0, p, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48586
	r = Fn15139(m, f, k, base.B2i32(n == o))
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
func Fn15273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, e, p, q, r, s int32
	var f, t, u, v, w int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80113
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 1470 {
		c = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80114
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80115
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	o = *(*int32)(unsafe.Add(a, _consts[73]))
	e = Fn15667(m, l3, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	r = Fn1736(m, q, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80117
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == f {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+101)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80118
	t = Fn8460(m)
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
}
func Fn15300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, b, l, e, c, n, o, p, q, i, r, d, s, j, t int32
	var f, u, v, g, w, x int32
	_ = u
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 449820514844674
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	c = Fn4067(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104733
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-4977) {
		g = c
		goto c
	}
	i = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i != 0 {
		g = i
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104734
	d = Fn22911(m, 83186928)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104735
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn15292(m, d, j, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104737
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	u = Fn4068(m, f, l1, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = d
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return g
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
func Fn15318(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var g, h, b, i, f, d, j, k, l, n, o, p, c, e, q, r int32
	var s int32
	var t, u float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 136705
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136707
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	d = Fn24721(m, f, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto d
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136709
	e = Fn22911(m, 83102656)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
		t = *(*float64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 136711
		u = *(*float64)(unsafe.Add(a, uint32(c)+24))
		*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(l3, u)
		*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_sub(t, l2)
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return e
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
d:
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 5360 {
		c = d
		goto c
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
	goto c
}
func Fn15339(m *base.Module) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26396
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, _consts[74]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = e | 1
	Fn15339(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26397
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	f = 0
	c = Fn5117(m, p, q, 1, 2, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26398
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn5127(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26399
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn5133(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26400
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = *(*int32)(unsafe.Add(a, _consts[77]))
	h = 0
	i = -1
	j = Fn5102(m, u, h, g, h, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn5103(m, c, d)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		*(*int32)(unsafe.Add(a, _consts[78])) = j
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, i, j, c, k, l, n, o, p, q, r, s int32
	var t, u, v, e, w, x, y, z int32
	_, _, _ = f, s, u
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146949
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = Fn15524(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146950
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn15476(m, l0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146951
	c = Fn22911(m, 82646704)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 9218868437227405311
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146954
	if c != 0 {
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
	return
b:
	s = Fn3482(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146955
	u = Fn15481(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
}
func Fn15563(m *base.Module) {
	a := m.M
	var f, k, b, l, c, n, o, g, p, d, h, i, q, r, e, j int32
	var s, t, u int32
	_ = q
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, _consts[79])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81067
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn22911(m, 82683728)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81068
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn4338(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81069
	g = Fn1902(m, 48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81071
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	d = 49
	h = c
	i = g
c:
	q = Fn4344(m, h, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 58 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81069
	e = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = Fn1902(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81071
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == 0 {
		goto b
	}
	d = d + 1
	h = e
	i = j
	goto c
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
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
}
func Fn15651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, b, h, i, j, k, d, l, n, c, o, p, q, f, r int32
	var s, t int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == e {
		d = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26093
	if l1 == 0 {
		goto b
	}
	j = Fn15600(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26094
	Fn15612(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26095
	c = Fn22911(m, 83202696)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26096
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn15635(m, c, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26097
	Fn15636(m, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26098
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26099
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	Fn15637(m, l2, f, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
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
func Fn15660(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, b, h, i, j, k, d, l, n, c, o, p, q, f, r int32
	var s, t int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == e {
		d = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93625
	if l1 == 0 {
		goto b
	}
	j = Fn15600(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93626
	Fn15612(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93627
	c = Fn22911(m, 83202696)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93628
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn15635(m, c, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93629
	Fn15636(m, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93630
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93631
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	Fn15637(m, l2, f, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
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
func Fn15722(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, e, d, o, h, p, q, r, s, t int32
	var f, u, g, v, w, x, y, z int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 428178174640129
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99695
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	d = Fn3603(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = 0
	if d == h {
		f = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-1898) < 28 {
		f = d
		goto c
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99697
	g = Fn22911(m, 83205520)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	w = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn1605(m, g, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99699
	Fn22925(m, g)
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
func Fn15723(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, f, n, e, o, g, d, p, q, r, s int32
	var t, h, u, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99765
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = Fn15724(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99766
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99767
	f = Fn1732(m, c, 44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99770
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = c
d:
	d = Fn2179(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99771
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99772
	q = Fn1709(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		h = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99773
	s = Fn21098(m, d, -1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99768
	e = Fn1706(m, c, 0, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99770
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	g = e
	goto d
}
func Fn15724(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, d, o, c, p, q, r, s int32
	var t, u, v, w, x, y, e, z, A int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99756
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99757
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	j = Fn2169(m, l0, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = l0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99761
	p = *(*int32)(unsafe.Add(a, _consts[83]))
	q = Fn1952(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99762
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	t = Fn2169(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99764
	v = Fn1709(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn1706(m, c, 1, v+-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return e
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99759
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = Fn1706(m, l0, 0, l+-1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99760
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	c = d
	goto e
a:
	return 0
}
func Fn15725(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, g, l, e, n, d, o, p, q, r, s int32
	var t, u, f, v, w int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99774
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn15724(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99776
	g = Fn1732(m, c, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99777
	e = Fn1703(m, c, g+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99779
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	d = Fn2179(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99780
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99781
	p = Fn1709(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	f = -1
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return f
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99783
	t = Fn15723(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99782
	r = Fn21098(m, d, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
}
func Fn15845(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var i, j, b, k, d, l, e, c, n, o, p, q, g, r, h, s int32
	var t, f, u, v, w, x int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160307
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = Fn22911(m, 83101624)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160309
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = Fn3618(m, e, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1) < 2 {
		h = c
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
	h = g
c:
	s = Fn1709(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160313
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160314
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13485(m, d, base.F64_convert_i32_s(s), base.F64_convert_i32_s(u))
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return d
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
func Fn15874(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var h, i, b, j, c, k, e, l, n, o, p, q, r, s, t, d int32
	var u, v int32
	var f, g float64
	_ = h
	h = 0
	f = float64(0)
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161411
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn15867(m, l0, l1, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, _consts[85]))
	if e == l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = *(*int32)(unsafe.Add(a, _consts[86]))
	if e != n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161413
	if c == 0 {
		goto b
	}
	o = Fn13583(m, c, float64(30), float64(0))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	s = Fn13583(m, c, float64(0), float64(30))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161415
	if c == 0 {
		goto b
	}
	g = float64(30)
	q = Fn13583(m, c, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto c
}
func Fn16153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k, l, n, o, p, q, r float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181534
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = *(*int32)(unsafe.Add(a, _consts[87]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = c | 1
	Fn16080(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181535
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181536
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l0 == 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181537
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l3 == 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181538
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	if l2 == 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	n = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	q = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	r = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	m.G0 = b + 32
	return base.F64_lt(base.F64_add(base.F64_mul(base.F64_sub(j, k), base.F64_sub(l, r)), base.F64_mul(base.F64_sub(q, p), base.F64_sub(o, n))), float64(0))
b:
	return 0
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
}
func Fn16157(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var f, i, b, j, c, k, g, l, n, d, h, e, o, p int32
	var q, r, s, t, u int64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189074
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189075
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if c == 0 {
		goto a
	}
	q = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	r = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189076
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	s = int64(*(*int32)(unsafe.Add(a, uint32(l1)+12)))
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = g | 1
	Fn16080(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189077
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == n {
		goto a
	}
	t = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189078
	if e != h {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		u = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
		m.G0 = b + 32
		return u + (r*q+s)*t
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
	return 0
}
func Fn16371(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, f, g, n, c, o, p, q, r, h, s, i, t int32
	var j, u, v, d, w int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48125
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[89]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = g | 1
	Fn16368(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48126
	c = Fn16375(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48127
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	q = Fn1952(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48128
	h = Fn1732(m, c, 93)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == -1 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48129
	j = h + 1
e:
	u = Fn1706(m, c, 0, j)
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48130
	i = Fn1732(m, c, 58)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == -1 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48131
	j = i
	goto e
}
func Fn16601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, c, n, o, p, d, q, r, s, t, h, u int32
	var f, g, v, w, i, x, y int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 247630634418179
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == j {
		goto a
	}
	c = Fn3477(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57657
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57658
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o < p {
		goto e
	}
	i = 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return i
a:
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
c:
	i = f
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57659
	d = Fn3478(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57661
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-4941) {
		f = d
		goto g
	}
	h = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	f = h
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57663
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	v = Fn1714(m, g, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn16650(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, c, s, g, t, u, v, w, x, y, z int32
	var A, B, C, h, d, D, e, f, i, j, k, E, l, F, G, H int32
	_ = n
	n = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 60626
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
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b+g))) = t
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	w = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = w
	x = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = x
	y = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int32)(unsafe.Add(a, _consts[96]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 60627
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	F = Fn3469(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, _consts[97])) = F
		H = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn16704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, e, p, q, r, s int32
	var f, t, u, v, w int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62632
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 1436 {
		c = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62633
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62634
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	e = Fn15667(m, l3, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62635
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[99]))
	r = Fn1736(m, q, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62636
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == f {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62637
	t = Fn8460(m)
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
}
func Fn16729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, d, n, c, e, o, p, q, r, s int32
	var t, u, v, w, x, f, y, z int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61441
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61442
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
b:
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if l&-2 != 1436 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61442
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = l1
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if e == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61443
	t = Fn8460(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return f
d:
	d = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61442
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	c = d
	goto e
a:
	return 0
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 61447
	v = *(*int32)(unsafe.Add(a, _consts[100]))
	w = Fn8458(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto g
}
func Fn16753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, d, r, s, t int32
	var u, e, v, c, w, x int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 60731
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60732
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[95]))
	j = Fn2174(m, l1, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60733
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	n = Fn2174(m, l1, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 60734
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60735
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	p = Fn16531(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 1 {
		goto f
	}
	d = 89443576
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	c = r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 60736
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 60737
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	t = Fn16531(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 1 {
		goto h
	}
	e = 89443572
i:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	c = v
	goto c
a:
	return 0
e:
	s = *(*int32)(unsafe.Add(a, _consts[101]))
	c = s
	goto c
f:
	d = 89443572
	goto g
h:
	e = 89443576
	goto i
}
func Fn16779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, e, p, q, r, s int32
	var f, t, u, v, w int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62646
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 1436 {
		c = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62647
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62648
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	e = Fn15667(m, l3, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62649
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	r = Fn1736(m, q, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62650
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == f {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62651
	t = Fn8460(m)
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
}
func Fn16787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, e, p, q, r, s int32
	var f, t, u, v, w int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62725
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		c = d
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 1436 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62727
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	e = Fn15667(m, l3, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62729
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[99]))
	r = Fn1736(m, e, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62730
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == f {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62731
	t = Fn8460(m)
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
func Fn16808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, e, p, q, r, s int32
	var f, t, u, v, w int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 59459
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		c = d
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 1436 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59460
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59461
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	o = *(*int32)(unsafe.Add(a, _consts[104]))
	e = Fn15667(m, l3, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	r = Fn1736(m, e, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59464
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == f {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 59465
	t = Fn8460(m)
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
func Fn16874(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, e, l, n, c, d, o, f, g, p, q, h, r int32
	var s, t, u, v, w, x int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62237
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = e | 1
	Fn16875(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62239
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == n {
		goto b
	}
	d = Fn15610(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62240
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62241
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn15447(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62242
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int32)(unsafe.Add(a, _consts[108]))
	h = Fn15447(m, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62243
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[17]))
		u = *(*int32)(unsafe.Add(a, _consts[18]))
		v = base.I32_div_s(l0-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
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
func Fn16939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, c, o, p, q, r, s, t, u, d int32
	var v, e, f, w, x, g, y, z int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148518
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+116))
	c = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(r+-4944) < 6) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-4944) < 6 {
		e = c
		goto d
	}
	d = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	e = d
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148521
	f = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148522
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	w = Fn1714(m, l1, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		g = 1
		goto e
	}
b:
	g = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return g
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
func Fn16988(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, c, k, l, n, o, p, d, q, r, s, t int32
	var e, u, v, w, x, y, z, g, A, B int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 583608746115073
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == h {
		goto b
	}
	c = Fn16992(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135884
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+224))
	d = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	e = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		g = l
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-6227) {
		g = e
		goto c
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return g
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
func Fn17005(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 148193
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148194
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn1583(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148195
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148196
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148197
	d = Fn1572(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148198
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148199
	r = Fn1586(m, d, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148200
	t = Fn1572(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 148201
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
func Fn17197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, b, l, e, c, n, o, d, p, q, g, r, s, t, h int32
	var i, j, u, v, w, x int32
	f = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 645043958317061
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150187
	n = Fn25510(m, 83283184)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = Fn22907(m, n, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = 0
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = q
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150189
	if e == g {
		goto b
	}
	u = Fn18014(m, e, d, j, 0, i, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 48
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
func Fn17215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, g, b, h, i, c, j, k, d, l, n, o, p, e, q, r int32
	var s, t, u, v, w, x, y int32
	var z float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 649364695416833
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l4 == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = 0
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	k = *(*int32)(unsafe.Add(a, _consts[18]))
	d = 2048
	l = base.I32_div_s(l0-k, d)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	p = base.I32_div_s(l0-o, d)
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151194
	if l5 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151196
	e = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	z = Fn17216(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn16956(m, e, z)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn17241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, b, h, i, c, j, k, e, l, n, o, p, f, q, r int32
	var s, t, u, v, w, x, y int32
	var z float64
	_ = z
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151547
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == d {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = 0
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	k = *(*int32)(unsafe.Add(a, _consts[18]))
	e = 2048
	l = base.I32_div_s(l0-k, e)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	p = base.I32_div_s(l0-o, e)
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151549
	if l3 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151551
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	z = Fn17362(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn16956(m, f, float64(21))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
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
func Fn17246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, f, g, h, d, o, i, p, q, r, s int32
	var t, u int32
	var e, v int64
	j = 0
	e = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 583557206507527
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn22911(m, 83273440)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135871
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn22911(m, 83285088)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135872
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	Fn17754(m, d, i, l1, l2)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		v = *(*int64)(unsafe.Add(a, uint32(l0)+12))
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[17]))
		s = *(*int32)(unsafe.Add(a, _consts[18]))
		t = base.I32_div_s(c-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+12)) = v
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn17516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, d, q, r, s int32
	var e, f, t float64
	_ = k
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 187265
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187266
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 804292755718144
	e = Fn17515(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187267
	f = Fn17515(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187268
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187269
	t = *(*float64)(unsafe.Add(a, uint32(d)+24))
	Fn13485(m, c, base.F64_add(base.F64_add(e, e), float64(25)), base.F64_add(base.F64_add(base.F64_add(f, f), float64(32)), t))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 48
	return c
}
func Fn17546(m *base.Module) int32 {
	a := m.M
	var l, n, b, o, d, p, g, h, q, e, r, i, s, j, t, c int32
	var f, u, v int32
	var k int64
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 448824082432005
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	d = Fn22911(m, 83263904)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104501
	g = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = Fn17547(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	e = Fn17547(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104504
	i = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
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
	j = Fn17548(m, e, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104505
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	Fn16896(m, d, g, h, j, f, f, c, c, float64(1), c, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 48
	return d
}
func Fn17551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, f, q, g, h, r, c, s, i, j, k, l int32
	var t, u, v, w, x int32
	var d int64
	var y float64
	_ = n
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 448901391843335
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn17552(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104519
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn17552(m, g, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 83263904)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104521
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn16896(m, c, l, f, h, k, j, i, t, y, u, v)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn17627(m *base.Module) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o, f, p, q, r, e int32
	var s, t, u, v, w, x, y int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26415
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83281504)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26416
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82661232)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = Fn25522(m, 83281768)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3810(m, d, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	e = Fn22911(m, 82674944)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26419
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn4116(m, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[17]))
		w = *(*int32)(unsafe.Add(a, _consts[18]))
		x = base.I32_div_s(c-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn17668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, c, v, w, x, y int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125317
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125318
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, _consts[113]))
	h = Fn1736(m, l1, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125319
	j = *(*int32)(unsafe.Add(a, _consts[114]))
	k = Fn1736(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125320
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	o = Fn1736(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125321
	q = *(*int32)(unsafe.Add(a, _consts[115]))
	r = Fn1736(m, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125322
	c = l1
d:
	v = Fn18377(m, c, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125324
	u = *(*int32)(unsafe.Add(a, _consts[116]))
	c = u
	goto d
a:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125323
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	c = t
	goto d
}
func Fn17708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, c, v int32
	_ = j
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188085207826432
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if g&1 != 0 {
		goto c
	}
	Fn9366(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	i = *(*int32)(unsafe.Add(a, _consts[119]))
	if l1 != i {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43793
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	l = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 187080185479168
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	o = Fn17684(m, l0, l, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = 1
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43794
	r = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 187080185479168
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	s = *(*int32)(unsafe.Add(a, _consts[33]))
	t = Fn17684(m, l0, r, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = base.B2i32(t != 0)
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn17727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, b, j, f, g, k, c, l, n, d, o, p, q, r, h int32
	var s, t, u, v, w int32
	_ = q
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 43931
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43932
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn5742(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43934
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43935
	d = Fn1572(m, c, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43937
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[122]))
	q = Fn1572(m, d, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 43938
	h = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43939
	t = Fn17725(m, l0, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn17899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, j, k, c, d, l, n, o, p, q, r, s, t int32
	var u, v int32
	var e, f, w float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177485
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if j&1 != 0 {
		goto b
	}
	Fn12095(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177486
	c = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = float64(1)
	f = float64(3)
	d = Fn17821(m, e, f, e, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177487
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn17501(m, l0, l1, l1, c, d, l3, l2, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177488
	w = Fn17492(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177489
	p = Fn17489(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[17]))
		t = *(*int32)(unsafe.Add(a, _consts[18]))
		u = base.I32_div_s(l0-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) {
	a := m.M
	var g, h, i, b, j, e, f, k, l, n, o, p, c, q, r, s int32
	var t, u, v, d, w, x, y, z, A int32
	g = l1
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45111
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[125]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = f | 1
	Fn17686(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l4
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(g)
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45112
	c = Fn4163(m, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		d = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-3751) {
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
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[17]))
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
a:
	return
}
func Fn18440(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 141892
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141893
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn1583(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141894
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141895
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141896
	d = Fn1572(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141897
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141898
	r = Fn1586(m, d, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141899
	t = Fn1572(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 141900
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
func Fn18458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32, l8 float64) {
	a := m.M
	var h, i, b, j, c, k, d, e, l, n, o, p, f, q, g, r int32
	var s, t, u, v, w int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 179655
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn18469(m, l0, l2, l3, l4, l5, l6, l7, l8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179657
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	e = Fn13546(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 179658
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179659
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+192))
	f = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179661
	if c == g {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+148))
	m.T0[t].(func(*base.Module, int32, int32))(m, c, f)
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
func Fn18464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, d, o, p, e, q, r int32
	var s, t, u, v, w, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169552
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == g {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	if base.F64_eq(s, float64(0)) != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto e
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+16))
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169553
	v = *(*float64)(unsafe.Add(a, uint32(c)+32))
	w = *(*float64)(unsafe.Add(a, uint32(c)+24))
	j = Fn13583(m, l1, base.F64_add(t, v), base.F64_add(u, w))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return e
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169555
	d = Fn22911(m, 83101624)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = float64(0)
	Fn13485(m, d, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = d
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = Fn13583(m, l1, float64(20), float64(5))
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = l
		goto b
	}
a:
	return 0
}
func Fn18586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 750682973929472
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn18587(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174783
	l = Fn18587(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174784
	s = Fn18587(m, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174785
	y = Fn18587(m, l4)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[17]))
		C = *(*int32)(unsafe.Add(a, _consts[18]))
		D = base.I32_div_s(l0-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn18741(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, e, n, d, o, p, q, r, s, t int32
	var f, g, h float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188820
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83324768)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4619567317775286272
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188821
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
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
	f = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	g = float64(-7)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(f, g)
	h = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(h, g)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188822
	d = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188823
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = f
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return c
}
func Fn18921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, k, c, l, n, o, e, p, f, g, q, h, r, s int32
	var t, i, u, v int32
	var w float64
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 733700673241090
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == d {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+160))
	e = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170830
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn13616(m, f, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170831
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170832
	w = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn12062(m, w)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170834
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	s = Fn12190(m, h, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return i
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
func Fn18949(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, d, f, o, e, p, c, q, r, s int32
	var g, t, u, v, w, x int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171656
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if k&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171658
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == n {
		goto b
	}
	f = Fn18411(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171660
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d == 0 {
		goto b
	}
	e = Fn18232(m, d, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171662
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	g = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == 0 {
		goto b
	}
	u = Fn18317(m, e, g)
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
func Fn19066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, o, p, e, d, q, f, g, r int32
	var s, t, u, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168827
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if k&1 != 0 {
		goto c
	}
	Fn19065(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168828
	c = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168830
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == p {
		goto b
	}
	d = Fn18232(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168832
	if d == f {
		goto b
	}
	g = Fn18001(m, d, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168833
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168834
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = Fn17680(m, l1, g)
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
func Fn19083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, d, h, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171416
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171417
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[5]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171419
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+148))
	m.T0[o].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171421
	if l1 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+216))
	m.T0[t].(func(*base.Module, int32))(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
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
a:
	return
}
func Fn19091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, o, p, e, d, q, f, g, r int32
	var s, t, u, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168835
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if k&1 != 0 {
		goto c
	}
	Fn19065(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168836
	c = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168838
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == p {
		goto b
	}
	d = Fn18232(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168840
	if d == f {
		goto b
	}
	g = Fn18001(m, d, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168841
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168842
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = Fn17680(m, l1, g)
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
func Fn19177(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = b
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	*(*int32)(unsafe.Add(a, _consts[135])) = b
	*(*int32)(unsafe.Add(a, _consts[136])) = b
	*(*int32)(unsafe.Add(a, _consts[137])) = b
	*(*int32)(unsafe.Add(a, _consts[138])) = b
	*(*int32)(unsafe.Add(a, _consts[139])) = b
	*(*int32)(unsafe.Add(a, _consts[140])) = b
	*(*int32)(unsafe.Add(a, _consts[141])) = b
	*(*int32)(unsafe.Add(a, _consts[142])) = b
	*(*int32)(unsafe.Add(a, _consts[143])) = b
	*(*int32)(unsafe.Add(a, _consts[144])) = b
	*(*int32)(unsafe.Add(a, _consts[145])) = b
	*(*int32)(unsafe.Add(a, _consts[146])) = b
	*(*int32)(unsafe.Add(a, _consts[147])) = b
	*(*int32)(unsafe.Add(a, _consts[148])) = b
	*(*int32)(unsafe.Add(a, _consts[149])) = b
	*(*int32)(unsafe.Add(a, _consts[150])) = b
	*(*int32)(unsafe.Add(a, _consts[151])) = b
	*(*int32)(unsafe.Add(a, _consts[152])) = b
	*(*int32)(unsafe.Add(a, _consts[153])) = b
	*(*int32)(unsafe.Add(a, _consts[154])) = b
	*(*int32)(unsafe.Add(a, _consts[155])) = b
	*(*int32)(unsafe.Add(a, _consts[156])) = b
	*(*int32)(unsafe.Add(a, _consts[157])) = b
	*(*int32)(unsafe.Add(a, _consts[158])) = b
	*(*int32)(unsafe.Add(a, _consts[159])) = b
	Fn25600(m, 83346400, 27)
	a = m.M
	return
}
func Fn19257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, b, h, i, e, d, f, j, c, k, s, l, n, t, o int32
	var u, p, v, g, w, x, y, z int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if l3 < i {
		p = h
		goto b
	}
	e = l2
	d = l3
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1502
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1503
	if d < j {
		goto e
	}
	c = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1504
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn1608(m, l1, e, k, 0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto g
	}
	n = 0
h:
	t = Fn25507(m, 2, n, c)
	a = m.M
	if t != 0 {
		goto i
	}
	o = d - c
	if 0 < o {
		e = c + e
		d = o
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = u
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1505
	g = Fn22911(m, 82571424)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	x = *(*int32)(unsafe.Add(a, _consts[160]))
	Fn1605(m, g, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1507
	Fn22925(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	c = d
	goto f
a:
	return
g:
	n = l + 12
	goto h
}
func Fn19263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, b, h, i, e, d, f, j, c, k, s, l, n, t, o int32
	var u, p, v, g, w, x, y, z int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if l3 < i {
		p = h
		goto b
	}
	e = l2
	d = l3
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2688
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2689
	if d < j {
		goto e
	}
	c = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2690
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn1608(m, l1, e, k, 0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto g
	}
	n = 0
h:
	t = Fn25507(m, 1, n, c)
	a = m.M
	if t != 0 {
		goto i
	}
	o = d - c
	if 0 < o {
		e = c + e
		d = o
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = u
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2691
	g = Fn22911(m, 82571424)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2692
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	x = *(*int32)(unsafe.Add(a, _consts[161]))
	Fn1605(m, g, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2693
	Fn22925(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	c = d
	goto f
a:
	return
g:
	n = l + 12
	goto h
}
func Fn19514(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, o, p, q, r, s int32
	var t, u, e, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 19406
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[162]))
	if d&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[162])) = d | 1
	Fn19510(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19407
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19408
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn2179(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[163]))
	l = Fn1952(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19411
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn19287(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19413
	q = *(*int32)(unsafe.Add(a, _consts[164]))
	r = Fn19286(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn1955(m, l0, q, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	e = 1
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return e
a:
	return 0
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
	e = 0
	goto e
}
func Fn19736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, j, b, k, d, l, n, e, o, p, f, g, q, r, s, c int32
	var t, u, v, w int32
	var h int64
	_, _ = i, q
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, _consts[165]))
	if d == l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[166]))
	if d != n {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15743
	e = Fn19733(m, l0, l2, l4, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15744
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if l1 == p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15745
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	q = Fn19677(m, l1, e, g, f, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15740
	c = Fn22911(m, 82587408)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15741
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1610(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15742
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
}
func Fn19747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, f, c, r, g, d, e, h, s int32
	var t, u, v, i, w, x int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15048
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15049
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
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
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1745) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15049
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = l1
	e = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	s = Fn1714(m, e, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		i = 0
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = base.B2i32(u == v)
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return i
d:
	c = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15049
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if c == 0 {
		goto b
	}
	d = c
	e = g
	goto e
a:
	return 0
}
func Fn20082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, q, r, c, s, t, u int32
	var v, d, w, e, x, y, z, f, A, B int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14361
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14362
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+116))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14363
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	c = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-1777) {
		e = c
		goto d
	}
	d = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = d
d:
	x = Fn19924(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
c:
	z = *(*int32)(unsafe.Add(a, _consts[167]))
	f = z
	goto e
a:
	return 0
}
func Fn20084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, q, r, c, s, t, u int32
	var v, d, w, e, x, y, z, f, A, B int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14355
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14356
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+116))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14357
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	c = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14360
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-1777) {
		e = c
		goto d
	}
	d = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = d
d:
	x = Fn19924(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
c:
	z = *(*int32)(unsafe.Add(a, _consts[168]))
	f = z
	goto e
a:
	return 0
}
func Fn20329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, d, c, l, n, o, p, f, q, e, g, r, s int32
	var t, u, v, w, h, x, y int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 250847564922881
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto c
	}
	c = Fn3606(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-3725) {
		e = c
		goto d
	}
	f = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	e = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, _consts[169]))
	if g == r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[170]))
	if g != s {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58408
	t = Fn20335(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 58409
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	v = Fn20335(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < t {
		h = 1
		goto f
	}
b:
	h = 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return h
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
func Fn20330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, d, c, l, n, o, p, f, q, e, g, r, s int32
	var t, u, v, w, h, x, y int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 250877629693953
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto c
	}
	c = Fn3606(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58413
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-3725) {
		e = c
		goto d
	}
	f = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	e = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, _consts[169]))
	if g == r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[170]))
	if g != s {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58415
	t = Fn20335(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 58416
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	v = Fn20335(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == v {
		h = 1
		goto f
	}
b:
	h = 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return h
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
func Fn20500(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, d, o, p, q, g, r, e, f, s, h, i int32
	var t, j, u, v, w, x int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 453084689989635
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == k {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105493
	p = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if p&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105495
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == r {
		goto b
	}
	f = Fn18232(m, e, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105497
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	i = Fn18001(m, f, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105499
	if d == j {
		goto b
	}
	u = Fn17680(m, d, i)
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
func Fn20514(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, e, f, q, g, r, h, i, j, k, s int32
	var t, u, v, w, x int32
	var d int64
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 540805102043144
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	c = Fn22911(m, 83413640)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125917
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125919
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	Fn20511(m, c, e, f, q, g, k, i)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[17]))
		v = *(*int32)(unsafe.Add(a, _consts[18]))
		w = base.I32_div_s(c-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
		x = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn20524(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, e, f, q, g, r, h, i, j, k, s int32
	var t, u, v, w, x int32
	var d int64
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 540753562435591
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = Fn22911(m, 83414416)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 125905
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 125906
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = 0
	Fn20511(m, c, e, f, q, g, k, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[17]))
		v = *(*int32)(unsafe.Add(a, _consts[18]))
		w = base.I32_div_s(c-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn20694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, b, o, p, q, r, s, t, c, u, v, w, x, y, d int32
	var h, i, z, A int32
	var e, f, j, k, l float64
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157598
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 == g {
		c = g
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967293 < uint32(r+-6627) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157599
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 == 0 {
		d = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-6627) {
		d = l2
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157601
	if d == 0 {
		goto d
	}
	f = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = base.F64_gt(e, f) - base.F64_gt(f, e)
	if h != 0 {
		i = h
		goto e
	}
	j = float64(1)
	k = base.F64_div(j, e)
	l = base.F64_div(j, f)
	i = base.F64_eq(f, f) - base.F64_eq(e, e) + base.F64_gt(k, l) - base.F64_gt(l, k)
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return i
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
func Fn20948(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, b, j, c, k, f, l, g, n, o, p, q, r, d, s int32
	var t, u, v, w, x, e, y, z, A int32
	var B float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180089
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn20933(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180090
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180091
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	g = 3
	n = *(*int32)(unsafe.Add(a, uint32(f+l<<(uint(g)%32))+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180092
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(f+o<<(uint(g)%32))+116))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, q+-1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-1) < 2 {
		e = d
		goto b
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
b:
	B = Fn20935(m, l0, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return B
	}
a:
	return float64(0)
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
func Fn21019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, f, k, d, l, n, o, p, q, e, r int32
	var s, t, u, v, w int32
	_ = p
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44710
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44711
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3617(m, c, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44712
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83347544)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44713
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn19194(m, d, l1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44715
	if c != 0 {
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
	p = Fn3413(m, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83434128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	v = base.I32_div_s(e-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return e
}
func Fn21294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, e, f, n, o, g, p, q, d, r int32
	var s, t, u int32
	_ = s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137020
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 83444400)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137021
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn21292(m, c, l1, l2, l3, l4, l0, l6, l7)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[172]))
	if l2 != 1 {
		g = e
		goto b
	}
	if l5 != e {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137023
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	Fn3622(m, f, 0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[172]))
	g = o
b:
	if l5 != g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137025
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto f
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
a:
	return 0
f:
	s = Fn3413(m, d, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137027
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = q
	goto e
}
func Fn21355(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, p, q, r, s int32
	var t, u, v, e, w, x, y int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32217
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 83448696)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[173]))
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	o = *(*int32)(unsafe.Add(a, _consts[174]))
	if d == o {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[175]))
	if d == p {
		goto b
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	u = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32219
	e = Fn22911(m, 82587408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32220
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32221
	Fn22925(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21427(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, c, d, l, f, n, o, p, q, r, e, s int32
	var t, g, u, v, w, x int32
	_ = p
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if k == h {
		goto b
	}
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94425
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == c {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[178]))
	f = Fn21519(m, d, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94427
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = Fn21517(m, f, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94420
	e = Fn22911(m, 83454928)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94421
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = *(*int32)(unsafe.Add(a, _consts[177]))
	g = Fn21408(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94422
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1605(m, e, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94423
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, e)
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
}
func Fn21531(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32, l4 float32, l5 float32) {
	a := m.M
	var O, P, b, Q, R, k, l, n, S, o, p, q, T, r, s, t int32
	var U, u, v, w, V int32
	var x, y, z, A, B, C, D, E, F, G, H, I float32
	var J, g, c, K, h, d, L, i, e, N, j, f float64
	_ = O
	O = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 408683318083584
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	x = float32(1)
	if base.F32_gt(l2, x) != 0 {
		y = x
	} else {
		y = l2
	}
	if base.F32_lt(l2, float32(0)) != 0 {
		z = float32(0)
	} else {
		z = base.F32_mul(y, float32(255))
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	J = base.F64_promote_f32(z)
	g = base.F64_floor(J)
	if base.F64_ge(base.F64_sub(J, g), float64(0.5)) != 0 {
		c = base.F64_add(g, float64(1))
	} else {
		c = g
	}
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		if base.F64_gt(c, float64(0)) != 0 {
			k = 2147483647
		} else {
			k = -2147483648
		}
		if base.F64_ne(c, c) != 0 {
			l = 0
		} else {
			l = k
		}
		n = l
	} else {
		n = base.I32_trunc_sat_f64_s(c)
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95155
	A = float32(1)
	if base.F32_gt(l3, A) != 0 {
		B = A
	} else {
		B = l3
	}
	if base.F32_lt(l3, float32(0)) != 0 {
		C = float32(0)
	} else {
		C = base.F32_mul(B, float32(255))
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	K = base.F64_promote_f32(C)
	h = base.F64_floor(K)
	if base.F64_ge(base.F64_sub(K, h), float64(0.5)) != 0 {
		d = base.F64_add(h, float64(1))
	} else {
		d = h
	}
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		if base.F64_gt(d, float64(0)) != 0 {
			o = 2147483647
		} else {
			o = -2147483648
		}
		if base.F64_ne(d, d) != 0 {
			p = 0
		} else {
			p = o
		}
		q = p
	} else {
		q = base.I32_trunc_sat_f64_s(d)
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95156
	D = float32(1)
	if base.F32_gt(l4, D) != 0 {
		E = D
	} else {
		E = l4
	}
	if base.F32_lt(l4, float32(0)) != 0 {
		F = float32(0)
	} else {
		F = base.F32_mul(E, float32(255))
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	L = base.F64_promote_f32(F)
	i = base.F64_floor(L)
	if base.F64_ge(base.F64_sub(L, i), float64(0.5)) != 0 {
		e = base.F64_add(i, float64(1))
	} else {
		e = i
	}
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		if base.F64_gt(e, float64(0)) != 0 {
			r = 2147483647
		} else {
			r = -2147483648
		}
		if base.F64_ne(e, e) != 0 {
			s = 0
		} else {
			s = r
		}
		t = s
	} else {
		t = base.I32_trunc_sat_f64_s(e)
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95157
	G = float32(1)
	if base.F32_gt(l5, G) != 0 {
		H = G
	} else {
		H = l5
	}
	if base.F32_lt(l5, float32(0)) != 0 {
		I = float32(0)
	} else {
		I = base.F32_mul(H, float32(255))
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	N = base.F64_promote_f32(I)
	j = base.F64_floor(N)
	if base.F64_ge(base.F64_sub(N, j), float64(0.5)) != 0 {
		f = base.F64_add(j, float64(1))
	} else {
		f = j
	}
	if base.F64_lt(base.F64_abs(f), float64(2.147483648e+09)) == 0 {
		if base.F64_gt(f, float64(0)) != 0 {
			u = 2147483647
		} else {
			u = -2147483648
		}
		if base.F64_ne(f, f) != 0 {
			v = 0
		} else {
			v = u
		}
		w = v
	} else {
		w = base.I32_trunc_sat_f64_s(f)
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 16
	return
}
func Fn21656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, l, b, n, f, o, p, d, g, q, h, i, r, s, t int32
	var j, u, e, v, w int32
	c = l1
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if c < 128 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90338
	f = *(*int32)(unsafe.Add(a, _consts[179]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[179])) = f | 1
	Fn21651(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90340
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == p {
		goto e
	}
	g = Fn21503(m, d, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if g&255 == h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90341
	i = Fn22907(m, 82491528, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(g)
	e = i
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return e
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90343
	j = Fn22907(m, 82491528, 1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(c)
		e = j
		goto b
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90342
	s = Fn22907(m, 82491528, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto b
}
func Fn21798(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, f, c, l, n, o, e, p, q, r, s int32
	var g, t, u, v int32
	_, _ = h, r
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91478
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = Fn22911(m, 83464920)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91479
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91480
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91481
	o = *(*int32)(unsafe.Add(a, _consts[181]))
	e = Fn1572(m, c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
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
	r = Fn1626(m, e, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91484
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91485
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn21703(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return d
}
func Fn21859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, f, j, k, c, d, l, e, n, o, p, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 199688
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = *(*int32)(unsafe.Add(a, _consts[182]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = f | 1
	Fn21856(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199689
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199690
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199691
	if d < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= d {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199693
	if e != 0 {
		goto e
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
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	q = Fn21869(m, e, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return base.B2i32(q != s)
c:
	Fn22930(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21883(m *base.Module, l0 int32) {
	a := m.M
	var e, l, b, n, d, o, c, p, q, r, s, t, f, g, u, h int32
	var i, j, k, v, w, x, y, z int32
	_ = v
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 874541240811522
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == e {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn3580(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203621
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203623
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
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
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if base.B2i32(t&-2 == 872) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203623
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = l0 + 20
	j = c
	k = f
e:
	v = Fn3486(m, j, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
d:
	g = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203623
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if g == 0 {
		goto b
	}
	i = l0 + 20
	j = g
	k = h
	goto e
}
func Fn21970(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, f, j, e, k, c, l, n, d, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = p, r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 211789
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = Fn1568(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211790
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211792
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211793
	d = Fn1572(m, c, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211794
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211795
	p = Fn1586(m, d, 61)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211796
	r = Fn1586(m, d, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 211797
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
func Fn22189(m *base.Module) int32 {
	a := m.M
	var l, n, b, o, f, p, g, q, c, r, d, s, h, t, u, i int32
	var j, e, v, w, k, x int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200606
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	f = *(*int32)(unsafe.Add(a, _consts[184]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = f | 1
	Fn22188(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[185]))
	if g != 0 {
		k = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200607
	q = *(*int32)(unsafe.Add(a, _consts[186]))
	c = Fn5116(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200608
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn5127(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200609
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = Fn5133(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200610
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	u = *(*int32)(unsafe.Add(a, _consts[186]))
	i = 0
	j = -1
	e = Fn5102(m, u, i, h, i, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn5103(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = e
	k = e
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return k
a:
	return 0
}
func Fn22392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, d, k, l, f, n, c, o, p, q int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197915
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, _consts[187]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = e | 1
	Fn22516(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197916
	d = Fn22911(m, 83494752)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197917
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197918
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197919
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn22520(m, d, l0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197920
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto e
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
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return c
d:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, d, k, l, f, n, c, o, p, q, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197921
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, _consts[187]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = e | 1
	Fn22516(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197922
	d = Fn22911(m, 83494752)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197923
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197924
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197925
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn22520(m, d, l0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197926
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto e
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
a:
	return 0
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return c
d:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, e, i, c, j, k, d, l, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197296
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, _consts[187]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197297
	c = Fn22911(m, 83486080)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197298
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197299
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k <= 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197301
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto e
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
a:
	return 0
e:
	o = Fn1702(m, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197302
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(o == 73))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return c
d:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, e, i, c, j, k, d, l, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197303
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, _consts[187]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197304
	c = Fn22911(m, 83497312)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197306
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k <= 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197308
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto e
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
a:
	return 0
e:
	o = Fn1702(m, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197309
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(o == 84))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return c
d:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, e, i, c, j, k, d, l, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197310
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, _consts[187]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197311
	c = Fn22911(m, 83487104)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197313
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k <= 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197315
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto e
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
a:
	return 0
e:
	o = Fn1702(m, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197316
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(o == 76))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return c
d:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, l, n, o, i, p, q, h, r, d, c, s, t int32
	var u, v, e, w, x, f, y int32
	g = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l1 == g {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 195294
	l = *(*int32)(unsafe.Add(a, _consts[188]))
	n = Fn1714(m, l, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		f = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 195295
	i = 0
	p = Fn1702(m, l1, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 92 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 195296
	h = Fn1709(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h < 2 {
		e = 0
		goto b
	}
	d = 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 195297
	c = Fn1702(m, l1, d+-1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 195298
	t = Fn1930(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	if c != 64 {
		e = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		e = c
		goto b
	}
	if d < h {
		goto d
	}
	e = c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 195299
	w = Fn1930(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 16
	return f
a:
	return 0
d:
	d = d + 1
	goto e
f:
	if h <= d {
		e = c
		goto b
	}
	goto d
	goto d
}
func Fn22553(m *base.Module) int32 {
	a := m.M
	var l, n, b, o, f, p, g, q, c, r, d, s, h, t, u, i int32
	var j, e, v, w, k, x int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199421
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	f = *(*int32)(unsafe.Add(a, _consts[187]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = f | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[189]))
	if g != 0 {
		k = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199422
	q = *(*int32)(unsafe.Add(a, _consts[190]))
	c = Fn5116(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199423
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn5127(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199424
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = Fn5133(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199425
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	u = *(*int32)(unsafe.Add(a, _consts[191]))
	i = 0
	j = -1
	e = Fn5102(m, u, i, h, i, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199426
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn5103(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = e
	k = e
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return k
a:
	return 0
}
func Fn22600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, e, k, l, n, d, o, p, f, q, r int32
	var s, t, u int32
	var v, w, x, y float32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208229
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83503464)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208231
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21921(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208233
	if d == f {
		goto b
	}
	v = *(*float32)(unsafe.Add(a, uint32(d)+20))
	*(*float32)(unsafe.Add(a, uint32(c)+20)) = v
	w = *(*float32)(unsafe.Add(a, uint32(d)+24))
	*(*float32)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*float32)(unsafe.Add(a, uint32(d)+28))
	*(*float32)(unsafe.Add(a, uint32(c)+28)) = x
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	y = *(*float32)(unsafe.Add(a, uint32(d)+32))
	*(*float32)(unsafe.Add(a, uint32(c)+32)) = y
	m.G0 = b + 32
	return c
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
func Fn22918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, b, s, e, c, t, h, u, i, f, j, k, l, v, n int32
	var w, x, y, z, d, A, B, o, C, p, D, E int32
	var g int64
	_ = x
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 758770397347841
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == q {
		goto b
	}
	c = Fn1707(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176666
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = base.B2i32(l1 != h)
	if l2 != 0 {
		goto c
	}
	f = i
d:
	if l3 != 0 {
		goto e
	}
	j = f
f:
	k = Fn25621(m, (c+13)&-2, u)
	a = m.M
	l = j + -1
	if 6 < uint32(l) {
		n = 68806271
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[192])))
	n = v
g:
	w = Fn25283(m, k, n)
	a = m.M
	Fn88(m, k)
	a = m.M
	g = base.I64_extend_i32_s(w)
	if g == 0 {
		p = h
		goto h
	}
	if l3 == 0 {
		goto i
	}
	x = Fn25563(m, g, 2, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176667
	z = *(*int32)(unsafe.Add(a, _consts[193]))
	d = Fn22908(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	o = *(*int32)(unsafe.Add(a, _consts[193]))
	if o == B {
		goto j
	}
	base.MemoryFill(m, d, int32(0), o)
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(83515568-C) >> 3)
	p = d
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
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
a:
	return 0
c:
	f = i | 2
	goto d
e:
	j = f | 4
	goto f
}
func Fn23021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, t, u, v, w, c, x, g, y, h, i, z, j int32
	var A, e, k, B, d, C, l, D, n, o, E, p, F, f, G, H int32
	var I int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 402743378313217
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l1 == q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93772
	t = Fn3689(m, l1, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93773
	v = Fn3689(m, l1, 5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 29 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn3689(m, l1, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93777
	g = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	y = base.B2i32(c <= g)
	h = c & 3
	i = y & base.B2i32(h == 0)
	if c <= g {
		e = i
		goto c
	}
	if h != 0 {
		e = i
		goto c
	}
	z = base.I32_rem_s(c, int32(100))
	j = 0
	A = base.I32_rem_s(c, int32(400))
	e = base.B2i32(z != j) | base.B2i32(A == j)
c:
	if e != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93778
	k = 1
	Fn3904(m, l1, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	d = Fn3689(m, l1, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93777
	l = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	D = base.B2i32(d <= l)
	n = d & 3
	o = D & base.B2i32(n == 0)
	if d <= l {
		f = o
		goto d
	}
	if n != 0 {
		f = o
		goto d
	}
	E = base.I32_rem_s(d, int32(100))
	p = 0
	F = base.I32_rem_s(d, int32(400))
	f = base.B2i32(E != p) | base.B2i32(F == p)
d:
	if f == 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93779
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	Fn23032(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
e:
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
func Fn23271(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 36255
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = (d + 15) & -4
	k = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	r = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	v = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36256
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	w = Fn2076(m, 0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[17]))
		A = *(*int32)(unsafe.Add(a, _consts[18]))
		B = base.I32_div_s(d-A, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
		C = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn23690(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, c, l, n, d, o, p, f, q, e, r, s, g int32
	var t, h, u, v, w, x, y int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104595338559489
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == i {
		goto b
	}
	l = Fn24661(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	switch l {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24358
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = Fn24662(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24359
	if l2 != 0 {
		goto f
	}
	g = 12
g:
	Fn23682(m, l0, g, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24361
	if l2 != 0 {
		goto h
	}
	h = 17
i:
	u = Fn23686(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn23682(m, l0, h, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24355
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = Fn24662(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24356
	if l2 != 0 {
		goto j
	}
	f = 9
k:
	Fn23682(m, l0, f, o)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	return
j:
	f = 65
	goto k
f:
	g = 66
	goto g
h:
	h = 67
	goto i
}
func Fn23815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, e, l, n, o, p, q, r int32
	var s int32
	var t, u int64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37292
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37293
	i = *(*int32)(unsafe.Add(a, _consts[198]))
	Fn23755(m, i, l2, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37294
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn23737(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37297
	t = Fn23739(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37298
	u = base.I64_rem_s(t+6, int64(7))
	o = Fn2054(m, base.I32_wrap_i64(u)+1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return o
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
func Fn24038(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.M
	var I, J, b, K, v, L, o, N, O, w, P, p, Q, R, S, x int32
	var q, y, i, j, k, l, z, r, e, T int32
	var f, s, c, A, t, B, u, C, n, d, D, g, E, F int64
	var G, H, h float64
	_ = I
	I = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	if base.F64_ne(l1, l1) != 0 {
		goto c
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34828
	v = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	L = *(*int32)(unsafe.Add(a, _consts[200]))
	o = Fn24163(m, v, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34830
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto d
	}
	Fn22925(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34831
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34832
	w = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	P = *(*int32)(unsafe.Add(a, _consts[200]))
	p = Fn24163(m, w, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34834
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto d
	}
	Fn22925(m, p)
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
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	f = base.I64_reinterpret_f64(l2)
	s = f << 1
	if s == 0 {
		goto e
	}
	if base.F64_ne(l2, l2) != 0 {
		goto e
	}
	c = base.I64_reinterpret_f64(l1)
	x = 2047
	q = base.I32_wrap_i64(int64(uint64(c)>>52)) & x
	if q != x {
		goto i
	}
e:
	G = base.F64_mul(l1, l2)
	h = base.F64_div(G, G)
b:
	m.G0 = b + 32
	return h
i:
	A = c << 1
	if uint64(s) < uint64(A) {
		goto j
	}
	if A == s {
		goto k
	}
	H = l1
l:
	h = H
	goto b
j:
	y = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if q == 0 {
		goto m
	}
	B = c&4503599627370495 | 4503599627370496
	j = q
n:
	if y != 0 {
		goto o
	}
	u = f << 12
	k = 0
p:
	if u < 0 {
		goto q
	}
	u = u << 1
	k = k + -1
	goto p
k:
	H = base.F64_mul(l1, float64(0))
	goto l
m:
	t = c << 12
	i = 0
r:
	if !(t < 0) {
		t = t << 1
		i = i + -1
		goto r
	}
	B = c << (uint(base.I64_extend_i32_u(1-i)) % 64)
	j = i
	goto n
f:
	if j < l {
		goto s
	}
	z = l
t:
	n = B
	r = j
u:
	d = n - C
	if r <= l {
		goto v
	}
	if -1 < d {
		goto w
	}
	F = n
x:
	n = F << 1
	r = r + -1
	goto u
q:
	C = f << (uint(base.I64_extend_i32_u(1-k)) % 64)
	l = k
	goto f
o:
	C = f&4503599627370495 | 4503599627370496
	l = y
	goto f
s:
	z = j
	goto t
g:
	g = D
	e = z
y:
	if 4503599627370495 < uint64(g) {
		goto z
	}
	g = g << 1
	e = e + -1
	goto y
A:
	if d != 0 {
		D = d
		goto g
	}
	h = base.F64_mul(l1, float64(0))
	goto b
w:
	if d != 0 {
		F = d
		goto x
	}
	h = base.F64_mul(l1, float64(0))
	goto b
v:
	if -1 < d {
		goto A
	}
	D = n
	goto g
z:
	if 0 < e {
		goto B
	}
	E = int64(uint64(g) >> (uint(base.I64_extend_i32_u(1-e)) % 64))
C:
	h = base.F64_reinterpret_i64(E | c&int64(-9223372036854775807-1))
	goto b
B:
	E = g + -4503599627370496 | base.I64_extend_i32_u(e)<<52
	goto C
}
func Fn24209(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, n, o, d, p, q, e, r, h, s int32
	var t, u, v, c, w, x int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30096
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[201]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[201])) = g | 1
	Fn24220(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	if l0 == 0 {
		c = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = n + o<<3
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(p+-2475) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30097
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(q+-2475) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30098
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = l0
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = s
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
a:
	return 0
g:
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30099
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(t+-1) < 2 {
		c = l0
		goto b
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto b
e:
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30098
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto g
	}
	h = e
	goto f
}
func Fn24359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, c, n, o, e, p, q, r, d int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 150542898692099
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35052
	i = Fn4106(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35053
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35054
	k = Fn4106(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if i != k {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35055
	c = Fn4107(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35056
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35057
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if o != 0 {
		goto f
	}
	d = 1
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return d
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
	d = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35059
	e = Fn4100(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35060
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = Fn4108(m, l1, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn24623(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, e, l, f, g, c, n, o, d, p, q, r, s, t int32
	var u, v, w, x, h, i, y int32
	_, _ = q, s
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31992
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31993
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31994
	d = Fn1572(m, c, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31995
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31996
	q = Fn1586(m, d, 46)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31997
	s = Fn1572(m, d, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 31998
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = u
	i = w
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return h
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
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = x
	i = e
	goto d
a:
	return 0
}
func Fn24698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, d, i, j, k, l, e, n, f, o, p, q, r, s int32
	var t, c, u, v, w, x, y int32
	var z int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34996
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, _consts[202]))
	Fn24665(m, j, l2, g, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34997
	if l2 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34998
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34999
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, _consts[202]))
	f = Fn24668(m, n, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35000
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = Fn24673(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35003
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	u = *(*int32)(unsafe.Add(a, _consts[203]))
	v = Fn24674(m, u, c)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35002
	z = Fn24666(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn24672(m, z)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto d
}
func Fn24701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, l, d, e, n, o, f, p, q, r, s int32
	var t, u, v int32
	var w, x, g int64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 35004
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, _consts[204]))
	Fn24665(m, k, l2, h, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35005
	if l2 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35006
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if d <= 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = Fn24667(m, b, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = w
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35009
	f = Fn24672(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35010
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = *(*int32)(unsafe.Add(a, _consts[203]))
	r = Fn24674(m, q, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return r
	}
a:
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35008
	x = Fn24666(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = x
	goto e
}
func Fn24780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, b, l, d, n, e, c, o, p, q, f, r, i, s, j int32
	var t, g, u int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113017
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l0 == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113018
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = d
	c = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c < o {
		goto d
	}
	j = 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return j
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
f:
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113018
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		e = g
		c = c + 1
		goto c
	}
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113019
	p = Fn1846(m, e, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != l1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn22911(m, 83713752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113021
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn24748(m, f, i, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		j = f
		goto e
	}
b:
	return 0
}
func Fn25114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, p, b, q, G, r, s, H, I, f, t, J, j, u, c, d int32
	var k, v, w, K, L, e, N, x, g, O, y, z, A, B, P, C int32
	var Q, l, R, h, D, E, S, i, n, T, o int32
	F = m.G0
	p = 16
	b = F - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = G - q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = m.G0
	f = I - p
	m.G0 = f
	t = Fn33(m, H, b, s, f+12)
	a = m.M
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[205])) = t
	j = -1
e:
	m.G0 = f + 16
	u = r + l2
	if j == u {
		goto a
	}
	c = j
	d = b
	k = s
	v = u
f:
	if -1 < c {
		goto g
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K | 32
	if k == 2 {
		o = w
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = l2 - L
b:
	m.G0 = b + 16
	return o
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + T
	o = l2
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = J
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = base.B2i32(uint32(e) < uint32(c))
	if uint32(e) < uint32(c) {
		goto h
	}
	x = 0
i:
	g = d + x
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < uint32(c) {
		goto j
	}
	y = 0
k:
	z = c - y
	*(*int32)(unsafe.Add(a, uint32(g))) = O + z
	if uint32(e) < uint32(c) {
		goto l
	}
	A = 4
m:
	B = d + A
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P - z
	C = v - c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = k - N
	R = m.G0
	h = R - 16
	m.G0 = h
	D = -1
	if D < l {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[205])) = 28
	i = D
c:
	m.G0 = h + 16
	if C != i {
		c = i
		d = g
		k = l
		v = C
		goto f
	}
	goto a
h:
	x = 8
	goto i
j:
	y = e
	goto k
l:
	A = 12
	goto m
n:
	E = Fn33(m, Q, g, l, h+12)
	a = m.M
	if E != 0 {
		*(*int32)(unsafe.Add(a, _consts[205])) = E
		i = -1
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = S
	goto c
}
func Fn25231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var e, k, h, B, l, b, a, i, n, o, p, q, r, s, f, t int32
	var j, C, u, v, d, w, g, x, y, z, A int32
	if l3 == 255 {
		if l1 < 1 {
		} else {
			f = l0
			t = l1
			j = l2
			for {
				C = *(*int32)(unsafe.Add(c, uint32(j)))
				u = int32(uint32(C) >> 24)
				v = *(*int32)(unsafe.Add(c, uint32(f)))
				d = 16711935
				w = u * (v & d)
				g = 8
				x = 8388736
				y = int32(uint32(v)>>(uint(g)%32)) & d * u
				*(*int32)(unsafe.Add(c, uint32(f))) = int32(uint32(w+int32(uint32(w)>>(uint(g)%32))&d+x)>>(uint(g)%32))&d | (y+int32(uint32(y)>>(uint(g)%32))&d+x)&-16711936
				z = 4
				A = t + -1
				if A != 0 {
					f = f + z
					t = A
					j = j + z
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
				B = int32(*(*uint8)(unsafe.Add(c, uint32(h)+3)))
				l = B * l3
				b = 8
				a = 16711935
				i = 8388736
				n = int32(uint32(l+int32(uint32(l)>>(uint(b)%32))&a+i)>>(uint(b)%32))&a - l3 + 255
				o = *(*int32)(unsafe.Add(c, uint32(e)))
				p = n * (o & a)
				q = n * (int32(uint32(o)>>(uint(b)%32)) & a)
				*(*int32)(unsafe.Add(c, uint32(e))) = int32(uint32(p+int32(uint32(p)>>(uint(b)%32))&a+i)>>(uint(b)%32))&a | (q+int32(uint32(q)>>(uint(b)%32))&a+i)&-16711936
				r = 4
				s = k + -1
				if s != 0 {
					e = e + r
					k = s
					h = h + r
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25330(m *base.Module, l0 int32) {
	d := m.M
	var q, e, f, a, r, g, h, i, s, n, j, k, l, b, o, t int32
	var u, v, c, p, w, x, y, z int32
	q = 0
	e = *(*int32)(unsafe.Add(d, uint32(l0)))
	f = q - e
	a = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if a <= e {
		if a < f {
			g = -5898240
			h = 0 - a
			i = e
		} else {
			g = q
			h = e
			i = a
		}
	} else {
		if a <= f {
			if 0 < a {
				r = 11796480
			} else {
				r = -11796480
			}
			g = r
			h = f
			i = 0 - a
		} else {
			g = 5898240
			h = a
			i = f
		}
	}
	s = 1
	n = g
	j = s
	k = h
	l = s
	b = i
	o = 68944352
	for {
		t = (j + k) >> (uint(l) % 32)
		u = (j + b) >> (uint(l) % 32)
		v = *(*int32)(unsafe.Add(d, uint32(o)))
		if b < 1 {
			c = n - v
			p = k - u
			w = t + b
		} else {
			c = v + n
			p = u + k
			w = b - t
		}
		x = 1
		y = l + x
		if y != 23 {
			n = c
			j = j << (uint(x) % 32)
			k = p
			l = y
			b = w
			o = o + 4
			continue
		}
		break
		break
	}
	if c < 0 {
		z = 0 - (16-c)&-32
	} else {
		z = (c + 16) & -32
	}
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(d, uint32(l0))) = p
	return
}
func Fn25456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, E, F, b, l, c, d, e, f, g, G, n, o, H, p int32
	var q, r, s, t int32
	var u, v, I, w, h, x, y, z, J, A, i, B float32
	var K float64
	var C, D int64
	if l0 == 0 {
		goto a
	}
	j = 4
	k = 0
	E = Fn25443(m, l1, l2, j, k)
	a = m.M
	if E != 0 {
		goto b
	}
	b = 0
c:
	if b == 0 {
		goto d
	}
	l = l2 * l1
	if l < 1 {
		goto e
	}
	c = 0
	d = l0
	e = b
f:
	f = 0
	g = d
g:
	u = float32(255)
	v = float32(0)
	I = *(*float32)(unsafe.Add(a, uint32(g)))
	K = Fn1564(m, base.F64_promote_f32(I), float64(0.45454543828964233))
	a = m.M
	w = base.F32_add(base.F32_mul(base.F32_demote_f64(K), u), float32(0.5))
	if base.F32_lt(w, v) != 0 {
		goto h
	}
	h = w
i:
	if base.F32_gt(h, float32(255)) != 0 {
		goto j
	}
	x = h
k:
	G = base.I32_trunc_sat_f32_s(x)
	*(*uint8)(unsafe.Add(a, uint32(e+f))) = uint8(G)
	n = f + 1
	if n != 3 {
		f = n
		g = g + 4
		goto g
	}
	o = c<<2 | 3
	y = float32(255)
	z = float32(0)
	J = *(*float32)(unsafe.Add(a, uint32(l0+o<<2)))
	A = base.F32_add(base.F32_mul(J, y), float32(0.5))
	if base.F32_lt(A, z) != 0 {
		goto l
	}
	i = A
m:
	if base.F32_gt(i, float32(255)) != 0 {
		goto n
	}
	B = i
o:
	H = base.I32_trunc_sat_f32_s(B)
	*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(H)
	p = c + 1
	if p != l {
		c = p
		d = d + 16
		e = e + 4
		goto f
	}
e:
	if l0 == 0 {
		goto p
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	q = base.I32_wrap_i64(C)
	r = int32(1) << (uint(q) % 32)
	Fn86(m, l0-r, int32(int64(r)+int64(base.I32_wrap_i64(int64(uint64(C)>>5)))), q)
	a = m.M
p:
	return b
a:
	return 0
d:
	if l0 == 0 {
		goto q
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	s = base.I32_wrap_i64(D)
	t = int32(1) << (uint(s) % 32)
	Fn86(m, l0-t, int32(int64(t)+int64(base.I32_wrap_i64(int64(uint64(D)>>5)))), s)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, _consts[206])) = 68771575
	goto a
b:
	F = Fn83(m, l2*l1*j+k)
	a = m.M
	b = F
	goto c
h:
	h = v
	goto i
j:
	x = u
	goto k
l:
	i = z
	goto m
n:
	B = y
	goto o
}
func Fn25590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, c, j, k, l, t, u, n, o, p, v, q, w, x, y int32
	var f, z, A, B, g, C, D, h, E, r, F, d, G, H, e, I int32
	var i int32
	b = l0
	s = m.G0
	c = s - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[207]))
	if j != 0 {
		l = j
		goto f
	}
	k = 89449904
	*(*int32)(unsafe.Add(a, _consts[207])) = k
	l = k
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if 0 < t {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if u != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[207]))
	if n != 0 {
		p = n
		goto h
	}
	o = 89449904
	*(*int32)(unsafe.Add(a, _consts[207])) = o
	p = o
h:
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v != 0 {
		goto i
	}
	q = 82483192
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = q
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = 1
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, _consts[207])) = x
	if 127 < uint32(b) {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b == y {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f == z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b)
	i = b
e:
	*(*int32)(unsafe.Add(a, _consts[207])) = l
	m.G0 = c + 16
	return i
i:
	q = 82483216
	goto j
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I | 32
	i = -1
	goto e
b:
	if e != -1 {
		i = e
		goto e
	}
	goto a
k:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(C) <= uint32(g+4) {
		goto l
	}
	if g != 0 {
		goto m
	}
	h = 0
n:
	if h < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = E + h
	e = b
	goto b
d:
	A = Fn25123(m, l1, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		e = A
		goto b
	}
o:
	return 0
l:
	r = c + 12
	if r != 0 {
		goto p
	}
	d = 0
q:
	if d < 0 {
		goto a
	}
	G = Fn25121(m, c+12, d, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto o
	}
	if uint32(G) < uint32(d) {
		goto a
	}
	e = b
	goto b
m:
	D = Fn25128(m, g, b, 0)
	a = m.M
	h = D
	goto n
p:
	F = Fn25128(m, r, b, 0)
	a = m.M
	d = F
	goto q
}
