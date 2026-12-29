package p139

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p138"
	"math"
	"unsafe"
)

func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, c, d, o, p, q, e, r, s, g, f, t, u int32
	var h, v, w, x, i, y, z, j, A, B int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104118
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	e = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2+c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104119
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if s < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn22911(m, 82503560)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104121
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn325(m, f, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = f
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return j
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104124
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if i&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = i | 1
	Fn277(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	j = z
	goto f
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104122
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104123
	h = c + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l2+h <= v-w {
		c = h
		goto d
	}
	goto c
	goto c
}
func Fn452(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, c, f, g, o, p, q, r, s, t, u int32
	var v, w, x, y, e, d, h, z, A, B int32
	_, _, _ = p, s, v
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121253
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if l&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121254
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121255
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&12 != 0 {
		goto e
	}
	if f&3 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121256
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = Fn24794(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121257
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = Fn24794(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121258
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = Fn24794(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121259
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A & -4097
	m.G0 = b + 32
	return e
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
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = y
	goto c
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	e = x
	goto c
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, g, q, h, i, e, r, s, j, t, f int32
	var u, v, w, x, c, y, d, z, A int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110957
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if o&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110958
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110959
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q == 2 {
		goto f
	}
	h = l2
g:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110963
	e = Fn530(m, l0, l1, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		d = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if s == l3 {
		h = e
		goto g
	}
	d = e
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110960
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn528(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
	f = 0
h:
	if f != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110961
	u = Fn529(m, l0, l1, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
j:
	if c != 0 {
		goto k
	}
	d = 0
	goto b
d:
	d = c
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110962
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	w = Fn530(m, l0, l1, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if y == l3 {
		f = c
		goto h
	}
	goto d
	goto d
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, e, c, l, n, o, p, q, f, r, d, s int32
	var t, u, v, w, g, x, y, z, A, B, C, D int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120740
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120741
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= 0 {
		goto b
	}
	e = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120742
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto f
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120743
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r <= 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120744
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto g
	}
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120745
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x <= 2 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120746
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	Fn563(m, l1, f, g, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return A
b:
	Fn22930(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5331) < 2 {
		f = c
		goto c
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		f = p
		goto c
	}
a:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-5335) < 2 {
		g = d
		goto d
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
	goto d
}
func Fn834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, i, p, d, q, r, s, e, f, c, t, u, v int32
	var w, x, y, g, j, z, k, A, B, h, C int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 116543
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if i&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = i | 1
	Fn820(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116544
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116545
	q = Fn24761(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	h = l0
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return h
a:
	return 0
e:
	h = 0
	goto d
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
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s < 1 {
		goto e
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116547
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = Fn24729(m, f, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 116549
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto i
	}
	g = 0
f:
	j = Fn834(m, g, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		h = j
		goto d
	}
	k = e + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A <= k {
		goto e
	}
	e = k
	goto h
i:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if w&-2 == 5362 {
		g = c
		goto f
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
	goto f
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, l, n, c, o, p, f, q, r, s, d int32
	var t, u, v, g, w, x, y, z, A, B int32
	_, _ = h, x
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 116672
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = e | 1
	Fn820(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116673
	l = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116674
	c = Fn22911(m, 82553200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116675
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1344(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116676
	f = Fn837(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116677
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l2 != 0 {
		goto d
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
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	d = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116678
	g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	w = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	x = Fn826(m, d, l0, g, c, f, w, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116679
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	z = Fn1538(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return z
}
func Fn1191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, c, d, j, e, k, l, f, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 653028302520322
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152046
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152047
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j <= 0 {
		goto a
	}
	e = (d + 15) & -4
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152048
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152049
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= 0 {
		goto a
	}
	f = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152050
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n <= 1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152051
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152052
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q <= 2 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152053
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152054
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t <= 3 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 152055
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(v <= 3) {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	Fn22930(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn1349(m *base.Module, l0 int32) {
	a := m.M
	var f, i, b, j, e, k, l, n, o, p, q, c, r, s, t, u int32
	var v, w, d, x, g, y, z, h, A, B, C, D, E int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120747
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120748
	e = Fn22911(m, 82552944)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120749
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1334(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120750
	c = Fn22911(m, 82552944)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120751
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1334(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120752
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	g = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	h = 2048
	A = base.I32_div_s(d-z, h)
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(c-C, h)
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return
}
func Fn1448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, p, q, d, r, c, s, g, t, u, v, w int32
	var x, y, e, h, z, i, j, f, A, B, C int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120492
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120493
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 != 5414 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120493
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = l1
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120495
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == g {
		goto b
	}
	Fn1220(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120497
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == i {
		goto b
	}
	Fn1220(m, f, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
d:
	d = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120493
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	c = d
	goto e
a:
	return
}
func Fn1452(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, g, h, p, i, j, q, c, r, s, t, d, u int32
	var e, v, k, w, f, x, y, z, A, B, C, D int32
	_ = y
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 485863880392708
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	h = Fn1583(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113125
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn1583(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113126
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113127
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113128
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	d = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113130
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113132
	if e == k {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	f = Fn1572(m, e, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113134
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	y = Fn1572(m, f, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 113135
	A = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return A
	}
a:
	return 0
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
}
func Fn1629(m *base.Module, l0 int32) {
	a := m.M
	var i, s, b, j, k, l, n, t, u, f, d, c, v, w, x, y int32
	var z, o, A, e, B, C, D, E, F, G, p, q, g, r, H, h int32
	var I, J int32
	var K int64
	i = 0
	s = m.G0
	b = s - 192
	m.G0 = b
	j = -1
	k = i
	l = i
e:
	if j == 1 {
		d = k
		c = l
		goto f
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	f = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	d = t
	c = b + 176
f:
	if d != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1497
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	if l0 != 0 {
		goto i
	}
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 192
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto j
a:
	G = int32(m.ExcTag)
	K = int64(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1499
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	if e != 0 {
		goto n
	}
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(z)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if d == 1 {
		goto c
	}
	Fn95(m, o, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	Fn1623(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto c
n:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+108))
	m.T0[E].(func(*base.Module, int32))(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	p = int32(K)
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == b {
		goto o
	}
	h = 0
p:
	if h != 0 {
		goto q
	}
	Fn95(m, g, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	j = h
	k = q
	l = c
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = r
	goto p
}
func Fn1852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, b, g, c, d, n, h, i, f, j, e, u, o, v, w int32
	var p, q, r, x, k, l, y, z, A, B, C int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 < s {
		goto b
	}
	if l2 < l1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < l1 {
		goto b
	}
	if l1 == l2 {
		k = g
		goto d
	}
	if l2 < c {
		goto e
	}
	d = c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + l1 - d
	if c-d < 1 {
		k = g
		goto d
	}
	n = 1
	h = l1
	i = d << (uint(n) % 32)
	f = d
	j = l1 << (uint(n) % 32)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3143
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3145
	if f < 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u <= f {
		goto c
	}
	o = (e + 13) & -2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(o+i))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3144
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w <= h {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(o+j))) = uint16(v)
	p = 1
	q = 2
	r = f + p
	if c != r {
		h = h + p
		i = i + q
		f = r
		j = j + q
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = x
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return l0
c:
	Fn22930(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3146
	l = Fn22911(m, 82580552)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3147
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn1610(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3148
	Fn22925(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = l2
	goto f
a:
	return 0
}
func Fn1942(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, o, f, g, h, i, p, c, q, r, s int32
	var t, u, d, v, w, x, y, z, A, B int32
	_ = r
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if n&2 == j {
		goto b
	}
	g = 89310236
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 499
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn1569(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 500
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 501
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, c, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 502
	d = Fn1572(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 504
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto d
	}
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 498
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if o&240 != 0 {
		goto e
	}
	f = 24
f:
	g = 89310208 + f
	goto c
e:
	f = 8
	goto f
a:
	return 0
d:
	x = Fn1572(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 505
	z = Fn1573(m, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 48
	return z
}
func Fn1996(m *base.Module) {
	a := m.M
	var l, n, b, o, c, p, e, q, f, g, d, h, i, j, k, r int32
	var s int64
	_ = l
	l = 0
	n = m.G0
	b = n - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 155546535591936
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	c = Fn22907(m, 82492808, 19)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b+144))) = 1000000000000000000
	*(*int64)(unsafe.Add(a, uint32(b+136))) = 100000000000000000
	*(*int64)(unsafe.Add(a, uint32(b+128))) = 10000000000000000
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 1000000000000000
	*(*int64)(unsafe.Add(a, uint32(b+112))) = 100000000000000
	*(*int64)(unsafe.Add(a, uint32(b+104))) = 10000000000000
	*(*int64)(unsafe.Add(a, uint32(b+96))) = 1000000000000
	*(*int64)(unsafe.Add(a, uint32(b+88))) = 100000000000
	*(*int64)(unsafe.Add(a, uint32(b+80))) = 10000000000
	*(*int64)(unsafe.Add(a, uint32(b+72))) = 1000000000
	*(*int64)(unsafe.Add(a, uint32(b+64))) = 100000000
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 10000000
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 1000000
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 100000
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 10000
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 1000
	e = 16
	*(*int64)(unsafe.Add(a, uint32(b+e))) = 100
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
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
			s = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(d))) = s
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
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	r = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 176
	return
}
func Fn2421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, t, b, j, k, l, n, u, v, e, c, d, w, x, y, z int32
	var o, A, p, f, B, C, D, E, F, G, H, q, r, g, s, I int32
	var h, J int32
	var K int64
	i = 0
	t = m.G0
	b = t - 192
	m.G0 = b
	j = -1
	k = i
	l = i
d:
	if j == 1 {
		c = k
		d = l
		goto e
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	e = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = u
	d = b + 176
e:
	if c != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 34124
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn2418(m, l2, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 192
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto h
a:
	H = int32(m.ExcTag)
	K = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(z)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if c != 1 {
		goto k
	}
	A = 0
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 34125
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	f = Fn22911(m, 82597624)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 34126
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	D = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Fn2417(m, f, l1, C, D+l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 34127
	Fn22925(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	Fn95(m, o, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	q = int32(K)
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I == b {
		goto l
	}
	h = 0
m:
	if h != 0 {
		goto n
	}
	Fn95(m, g, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = h
	k = r
	l = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = s
	goto m
}
func Fn2422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, t, b, j, k, l, n, u, v, e, c, d, w, x, y, z int32
	var o, A, p, f, B, C, D, E, F, G, H, q, r, g, s, I int32
	var h, J int32
	var K int64
	i = 0
	t = m.G0
	b = t - 192
	m.G0 = b
	j = -1
	k = i
	l = i
d:
	if j == 1 {
		c = k
		d = l
		goto e
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	e = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = u
	d = b + 176
e:
	if c != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 34116
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn2418(m, l2, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 192
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto h
a:
	H = int32(m.ExcTag)
	K = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(z)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if c != 1 {
		goto k
	}
	A = 0
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 34117
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	f = Fn22911(m, 82597624)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 34118
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	D = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Fn2417(m, f, l1, C, D+l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 34119
	Fn22925(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	Fn95(m, o, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	q = int32(K)
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I == b {
		goto l
	}
	h = 0
m:
	if h != 0 {
		goto n
	}
	Fn95(m, g, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = h
	k = r
	l = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = s
	goto m
}
func Fn2423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, t, b, j, k, l, n, u, v, e, c, d, w, x, y, z int32
	var o, A, p, f, B, C, D, E, F, G, H, q, r, g, s, I int32
	var h, J int32
	var K int64
	i = 0
	t = m.G0
	b = t - 192
	m.G0 = b
	j = -1
	k = i
	l = i
d:
	if j == 1 {
		c = k
		d = l
		goto e
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	e = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = u
	d = b + 176
e:
	if c != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 34120
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn2418(m, l2, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 192
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto h
a:
	H = int32(m.ExcTag)
	K = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(z)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if c != 1 {
		goto k
	}
	A = 0
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 34121
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	f = Fn22911(m, 82597624)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 34122
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	D = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Fn2417(m, f, l1, C, D+l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 34123
	Fn22925(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	Fn95(m, o, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	q = int32(K)
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I == b {
		goto l
	}
	h = 0
m:
	if h != 0 {
		goto n
	}
	Fn95(m, g, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = h
	k = r
	l = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = s
	goto m
}
func Fn2661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, f, g, r, s, t, u, v, w, h, d, x, i int32
	var e, j, k, y, z, l, n, A, B, c, C, D int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if l0 == l1 {
		c = 1
		goto b
	}
	f = 0
	if l1 == f {
		c = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160442
	g = Fn1944(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160443
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	s = Fn1944(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != s {
		c = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160444
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-6174) < 4294967290 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160445
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	e = l1
	j = h
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160446
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	y = Fn3990(m, j, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160447
	A = Fn3990(m, n, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		c = 1
		goto b
	}
e:
	c = 0
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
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
a:
	return 0
c:
	d = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160445
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if d == 0 {
		goto f
	}
	e = d
	j = i
	goto d
}
func Fn2692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, g, p, q, r, s, t, u, e, v, d, w int32
	var x, h, i, y, z, j, k, A, B, c, C, D int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l0 == l1 {
		c = 1
		goto b
	}
	f = 0
	if l1 == f {
		c = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160550
	g = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160551
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = Fn1944(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != q {
		c = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160552
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if u&-2 != 6182 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160553
	d = l1
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if w&255 != x {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160554
	y = Fn3425(m, i, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160555
	A = Fn3425(m, k, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		c = 1
		goto b
	}
c:
	c = 0
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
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
a:
	return 0
d:
	e = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160553
	if e == 0 {
		goto f
	}
	d = e
	goto e
}
func Fn2725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, g, p, q, r, s, t, u, e, v, d, w int32
	var x, h, i, y, z, j, k, A, B, c, C, D int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l0 == l1 {
		c = 1
		goto b
	}
	f = 0
	if l1 == f {
		c = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160406
	g = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160407
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = Fn1944(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != q {
		c = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160408
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if u&-2 != 6164 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160409
	d = l1
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if w&255 != x {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160410
	y = Fn3425(m, i, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160411
	A = Fn3425(m, k, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		c = 1
		goto b
	}
c:
	c = 0
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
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
a:
	return 0
d:
	e = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160409
	if e == 0 {
		goto f
	}
	d = e
	goto e
}
func Fn2823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, h, t, i, u, f, j, k, v, w, x int32
	var d, l, g, n, e, y, z, A, B, o, C, D int32
	var E int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99957
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	c = Fn22911(m, 82654792)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99958
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn3902(m, c, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99960
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l1 == i {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fn3697(m, c, E)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99961
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99962
	j = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99963
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l < 1 {
		goto c
	}
	g = (d + 15) & -4
	n = l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99964
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, e, c, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = n + -1
	if o != 0 {
		g = g + 4
		n = o
		goto d
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return l2
a:
	return 0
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
}
func Fn2951(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var f, g, b, h, i, j, d, k, e, l, n, o, p, q, r, s int32
	var t, u int32
	var v, w, x, y, z, A, B, C, D, E, c int64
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = i + j<<3
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k&-2 != 426 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54999
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	if e&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = e | 1
	Fn2850(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	if l1 == n {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	if l1 != o {
		goto g
	}
	v = int64(*(*int8)(unsafe.Add(a, uint32(l0)+9)))
	w = int64(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	x = int64(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	y = int64(*(*int32)(unsafe.Add(a, uint32(l0)+12)))
	z = base.I64_div_s(v*60000000000+w*3600000000000+x*1000000000+y, int64(1000))
	c = z
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55004
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(d)+116))
	E = m.T0[s].(func(*base.Module, int32, int32) int64)(m, l1, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = E
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55003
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
	A = int64(*(*int8)(unsafe.Add(a, uint32(l0)+9)))
	B = int64(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	C = int64(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	D = int64(*(*int32)(unsafe.Add(a, uint32(l0)+12)))
	c = A*60000000000 + B*3600000000000 + C*1000000000 + D
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55001
	p = Fn2949(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = base.I64_extend_i32_s(p)
	goto b
}
func Fn3092(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, o, p, q, r, f, s, t, u, c, v int32
	var g, w, x, y, h, z, i, A, B, d, C, D int32
	_ = p
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52527
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = e | 1
	Fn3093(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52528
	o = *(*int32)(unsafe.Add(a, _consts[23]))
	p = Fn4162(m, l0, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52529
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l0 == r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52530
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+116))
	c = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52531
	if c == g {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967291 < uint32(y+-3843) {
		d = c
		goto b
	}
	h = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52532
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	if i&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = i | 1
	Fn2873(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, _consts[26]))
	d = B
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return d
a:
	return 0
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
}
func Fn3116(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, c, l, f, n, o, p, q, r, e, s, t int32
	var g, u, v, h, w, x, y, z, A, B, C int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 223003291942915
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51923
	c = Fn22911(m, 82631176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51924
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = *(*int32)(unsafe.Add(a, _consts[27]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = f | 1
	Fn3125(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51925
	e = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51926
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	h = 2048
	w = base.I32_div_s(c-v, h)
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(l0-z, h)
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return l0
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
func Fn3154(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var g, o, b, p, d, q, r, s, e, t, i, u, v, j, k, w int32
	var h, l, x, y, z, A, f, B, n, C, D, E, F, G, c, H int32
	var I int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 230102872883202
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+128))
	e = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		c = g
		goto b
	}
	i = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if base.B2i32(uint32(j+-809) < 3091)&base.B2i32(uint32(j+-3896) < 4294964241) != 0 {
		h = e
		goto d
	}
	k = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		c = i
		goto b
	}
	h = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53577
	l = Fn2076(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+128))
	f = m.T0[A].(func(*base.Module, int32, int32) int32)(m, h, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53579
	if f == n {
		c = i
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-1) < 2 {
		c = f
		goto b
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return c
c:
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
}
func Fn3170(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, c, r, s, t, u, f, g, v, w, d, h, e int32
	var i, j, x, y, k, z, l, n, A, B, C, D, E, F int32
	_, _, _, _ = o, v, x, A
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 53634
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53635
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53636
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u != 0 {
		goto c
	}
	f = 3384
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	v = Fn1723(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53637
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h < 1 {
		goto f
	}
	e = (d + 15) & -4
	i = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53638
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53639
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	x = Fn1572(m, c, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = i + -1
	if k != 0 {
		e = e + 4
		i = k
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53640
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if z != 0 {
		goto h
	}
	l = 1640
i:
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	A = Fn1723(m, c, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53641
	C = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return C
	}
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 160
	goto d
h:
	l = 168
	goto i
}
func Fn3465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, e, k, l, n, o, p, q, d, r, f int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2734
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82664856)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2735
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 45492293599232
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2736
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2737
	if l2 < 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r <= l2 {
		goto b
	}
	f = (d+15)&-4 + l2<<2
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2738
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x <= l2 {
		goto b
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(d-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 48
	return c
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, l, g, h, n, c, t, o, d, u, v int32
	var e, i, j, w, k, x, y, z, A, B int32
	_ = v
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 892
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l0 == p {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < 0 {
		goto e
	}
	if f != 0 {
		goto f
	}
	j = -1
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return j
d:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 896
	k = Fn22911(m, 82573472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 897
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn1610(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 898
	Fn22925(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = 0
	l = *(*int32)(unsafe.Add(a, _consts[29]))
	g = f + -1
	h = s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 893
	n = h + g
	c = base.I32_div_s(n, int32(2))
	if n < -1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t <= c {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32((l0+15)&-4+c<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 895
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if l == 0 {
		goto b
	}
	d = Fn3649(m, b, l1, o)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		j = c
		goto c
	}
	v = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	e = c + 1
i:
	if d < 0 {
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
	goto c
a:
	return 0
h:
	e = h
	goto i
j:
	i = c + -1
	goto k
}
func Fn3706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, d, o, p, q, r, s, t, u, c, v, w int32
	var x, y, g, e, f, z, h, A, B, C, D, E, i, F, G int32
	_, _ = w, D
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4113
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	if l1 != 0 {
		goto b
	}
	d = n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4114
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	o = Fn25510(m, 82571160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4115
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+116))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, o, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn3416(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4118
	Fn3634(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto e
	}
	e = (c + 15) & -4
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4119
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4120
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+104))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = f + 1
	if g != i {
		e = e + 4
		f = i
		goto f
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return
b:
	d = l1
	goto c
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
a:
	return
}
func Fn3708(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, i, j, d, c, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, e, y, z, A, B, C, D, E, F int32
	_ = w
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l0 == f {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if base.B2i32(d != 877)&base.B2i32(uint32(d+-883) < 4294967293)&(base.B2i32(uint32(d+-863) < 24)&base.B2i32(uint32(d+-875) < 4294967292)) != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4122
	c = Fn22911(m, 82646704)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4123
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3617(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4125
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn3709(m, c, 0, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4126
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4127
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+120))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4128
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+200))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4131
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+116))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn3709(m, l0, e, B)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto e
	}
a:
	return
}
func Fn3710(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, d, p, q, r, c, s, t, u, v, f, g, w int32
	var x, y, z, A, B, h, C, D, E, F, G, H int32
	var I, e float64
	var i, j, k int64
	_ = A
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4132
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	d = Fn22911(m, 82678352)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4133
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	q = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 64987150155776
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	I = Fn2111(m)
	a = m.M
	e = base.F64_add(base.F64_mul(I, float64(2.81474976710656e+14)), float64(-1))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == q {
		goto b
	}
	k = base.I64_trunc_sat_f64_s(e)
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k&281474976710655 ^ 25214903917
	m.G0 = c + 16
	if l0 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if base.B2i32(f != 877)&base.B2i32(uint32(f+-883) < 4294967293)&(base.B2i32(uint32(f+-863) < 24)&base.B2i32(uint32(f+-875) < 4294967292)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4134
	g = Fn22911(m, 82646704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4135
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn3617(m, g, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4136
	Fn3711(m, g, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4138
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	Fn3626(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4140
	A = Fn3482(m, l0, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
a:
	return
b:
	if base.F64_gt(e, float64(0)) != 0 {
		goto g
	}
	i = int64(-9223372036854775807 - 1)
h:
	if base.F64_ne(e, e) != 0 {
		goto i
	}
	j = i
j:
	k = j
	goto c
g:
	i = 9223372036854775807
	goto h
i:
	j = 0
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4141
	Fn3711(m, l0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4134
	h = Fn22911(m, 82646704)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4135
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn3617(m, h, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4136
	Fn3711(m, h, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4138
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
func Fn3798(m *base.Module) {
	b := m.M
	var d, e, c, a, f int32
	var g int64
	_ = f
	d = 0
	e = m.G0
	c = 48
	a = e - c
	m.G0 = a
	base.MemoryFill(m, a, d, c)
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 70
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1
	g = Fn25537(m, a)
	b = m.M
	*(*int64)(unsafe.Add(b, _consts[30])) = g
	f = Fn25538(m, 98524880, 98524888)
	b = m.M
	m.G0 = a + c
	return
}
func Fn3880(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, b, l, g, h, n, o, p, q, r, d, i, s, t, c int32
	var u, e, v, w, x, y, f, z, A, B, C int32
	_, _, _ = j, v, z
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g < 1 {
		d = l2
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16714
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16715
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = Fn1709(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= g {
		d = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16716
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = Fn1706(m, l2, 0, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
c:
	if l1 == 0 {
		c = d
		goto e
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16718
	if d == i {
		goto b
	}
	s = Fn2187(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16720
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16721
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn3887(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16722
	Fn3887(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16724
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	z = Fn1849(m, f, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4316(m *base.Module, l0 int32) {
	a := m.M
	var n, o, b, p, q, i, e, c, d, f, r, g, j, k, s, t int32
	var u, v, l, w, x, h, y, z, A, B int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if q == n {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180776
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180777
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180778
	f = i + -1
	if f < 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r <= f {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180779
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180781
	if c == 0 {
		goto b
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	l = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, j, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if x != 0 {
		goto f
	}
	h = l
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if y == 0 {
		goto h
	}
	if 0 < h {
		goto d
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
e:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
f:
	h = s - l
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto a
h:
	if h < 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4471(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, c, o, p, q, r, e, s, t, u, v, d int32
	var w, x, f, y, z, A, B, g, h, i, C, D, E, F int32
	_, _ = j, t
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4299
	c = Fn22911(m, 82689424)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4300
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+108))
	e = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4301
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 40209483825152
	Fn4466(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	f = 2048
	y = base.I32_div_s(c-x, f)
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(l0-A, f)
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4302
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g == h {
		goto c
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(h == i))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(base.B2i32(C == i))
c:
	if g == 0 {
		goto b
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(D)
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.G0 = b + 48
	return F
a:
	return 0
}
func Fn4711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, b, n, j, h, o, c, p, d, q, r, s, t, u, v int32
	var k, e, w, x, y, f, z, A, B, C, D, E, i, F, G int32
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39068
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39069
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = Fn4957(m, l1, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39070
	c = Fn4914(m, l1, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h|(c-h)|c < 0 {
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39072
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < c {
		i = q
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39074
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == k {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+108))
	f = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, e, h, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39076
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+68))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = D
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return i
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
	return 0
}
func Fn4754(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, d, g, q, e, h, r, s, t, u int32
	var v, f, i, w, j, x, y, z, A, B, C int32
	_, _, _ = s, u, x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4649
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4650
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4652
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	g = Fn3670(m, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g < 0 {
		goto c
	}
	e = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4653
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1925(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	s = Fn1851(m, c, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4655
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn1586(m, c, 124)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4657
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	i = Fn3670(m, f, e+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if -1 < i {
		e = i
		goto d
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = Fn2227(m, c, j+-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4659
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = Fn1573(m, c)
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
func Fn4811(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, d, g, q, e, h, r, s, t, u int32
	var v, f, i, w, j, x, y, z, A, B, C int32
	_, _, _ = s, u, x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4282
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4283
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4285
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	g = Fn3670(m, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g < 0 {
		goto c
	}
	e = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4286
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1925(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4287
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	s = Fn1851(m, c, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4288
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn1586(m, c, 124)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4290
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	i = Fn3670(m, f, e+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if -1 < i {
		e = i
		goto d
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4291
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = Fn2227(m, c, j+-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4292
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = Fn1573(m, c)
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
func Fn4850(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, g, h, p, i, j, q, c, r, s, t, d, u int32
	var e, v, k, w, f, x, y, z, A, B, C, D int32
	_ = y
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 40342627811332
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	h = Fn1583(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9394
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn1583(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9395
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9396
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9397
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	d = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9399
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9401
	if e == k {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[32]))
	f = Fn1572(m, e, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9403
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	y = Fn1572(m, f, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 9404
	A = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return A
	}
a:
	return 0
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
}
func Fn4861(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, g, h, c, r, s, t, i, e, f, d, u, v, j int32
	var w, x, y, k, z, l, A, B, C, D, E, F, n, o, G, H int32
	_, _ = p, x
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h != 0 {
		n = g
		o = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38814
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38815
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t < 1 {
		goto c
	}
	i = 0
	e = i
	f = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38816
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38817
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u <= f {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38818
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1925(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38819
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	x = Fn1851(m, c, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k < z {
		e = e + 4
		f = k
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38820
	l = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = base.I32_div_s(l0-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = F
	o = l
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return o
f:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	return 0
}
func Fn5177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, f, c, g, n, o, p, q, r, s, t, d, u int32
	var v, w, i, x, h, e, y, z, A, B, C, D, E int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 166150809845762
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == j {
		goto a
	}
	c = l1
	g = f
c:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+192))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38686
	if l3 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if q+c <= s {
		goto d
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+46)) = uint8(t)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38690
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+116))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return B
a:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38688
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+120))
	i = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if i <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38685
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	c = i + c
	g = h
	goto c
}
func Fn5251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, h, s, i, t, j, f, d, u, v, e, w, x, y int32
	var z, k, l, n, o, A, B, C, D, g, E, p, F, G, c, H int32
	var I int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l1 == q {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = t << 3
	f = i + j
	d = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 4294967293 < uint32(d+-1055) {
		goto d
	}
	if 4294967291 < uint32(d+-1027) {
		goto e
	}
	if 4294967293 < uint32(d+-1023) {
		c = 0
		goto a
	}
	c = base.B2i32(uint32(d+-1021) < 4294967294)
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39231
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 4294967293 < uint32(D+-1055) {
		p = l1
		goto f
	}
	g = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	p = g
f:
	F = *(*int32)(unsafe.Add(a, uint32(p)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = base.B2i32(F == G)
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39228
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(u+-1027) < 4294967292 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39230
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = l1
	l = v
	n = i
	o = j
h:
	A = *(*int32)(unsafe.Add(a, uint32(n+o)+104))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, k, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = B
	goto a
g:
	e = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39230
	if e == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	k = e
	l = x
	n = z
	o = y << 3
	goto h
b:
	return 0
}
func Fn5302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, f, c, g, n, o, p, q, r, s, t, d, u int32
	var v, w, i, x, h, e, y, z, A, B, C, D, E int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39724152520706
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == j {
		goto a
	}
	c = l1
	g = f
c:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+192))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9250
	if l3 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if q+c <= s {
		goto d
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+46)) = uint8(t)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9254
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+116))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return B
a:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9252
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+120))
	i = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if i <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9249
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	c = i + c
	g = h
	goto c
}
func Fn5974(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, e, k, l, n, c, o, d, p, q, r, s, t int32
	var u, v, f, w, x, y, z, A, B, g, C, D, E int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 68809
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = e | 1
	Fn5977(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68810
	l = Fn25510(m, 82509136)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68811
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 82509392)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68812
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	q = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn413(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	f = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 68813
	w = Fn414(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68814
	g = Fn409(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 68815
	Fn9097(m, l0, g)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, c, n, o, p, d, q, r, s, e, t, f int32
	var u, g, v, w, x, y, z, A, h, B, C int32
	_ = w
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73317
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l2 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73318
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[35]))
	c = Fn15667(m, l2, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73319
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73320
	o = Fn1709(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73321
	d = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73323
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	e = Fn1572(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73325
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73327
	if f == g {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[37]))
	w = Fn1572(m, f, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73328
	y = Fn1573(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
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
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	h = A
	goto d
}
func Fn6595(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, g, h, p, i, j, q, c, r, s, t, u, d int32
	var v, w, e, x, f, y, k, z, A, B, C, D, E int32
	_, _, _ = l, t, z
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 833614497447939
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn1583(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194092
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn1583(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194093
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194095
	t = Fn1586(m, c, 91)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194096
	d = Fn1572(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194098
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	e = Fn1572(m, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194102
	if f == k {
		goto b
	}
	z = Fn1586(m, f, 93)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 194103
	B = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return B
	}
a:
	return 0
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
}
func Fn6689(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, g, h, p, i, j, q, c, r, s, t, d, u int32
	var e, v, k, w, f, x, y, z, A, B, C, D int32
	_ = y
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 833038971830276
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	h = Fn1583(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193958
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn1583(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193959
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193960
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193961
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	d = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193965
	if e == k {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	f = Fn1572(m, e, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193967
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	y = Fn1572(m, f, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 193968
	A = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return A
	}
a:
	return 0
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
}
func Fn6828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, e, c, k, f, l, n, o, p, d, q, r, s int32
	var t, u int32
	var v, h, w, x, y, z float64
	_ = r
	g = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 833726166597634
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto b
	}
	c = Fn7257(m, e, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194118
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_gt(v, h) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194122
	f = Fn22911(m, 82587408)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194123
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194124
	Fn22925(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194119
	d = Fn22911(m, 82797704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194121
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	x = *(*float64)(unsafe.Add(a, uint32(c)+24))
	y = *(*float64)(unsafe.Add(a, uint32(c)+32))
	z = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819660148703232
	Fn13485(m, d, h, w)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = z
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = y
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = x
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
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
a:
	return 0
}
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, j, t, u, d, f, g, e, v, k, w, h, l int32
	var x, y, c, n, z, A, i, B, o, C, D, p, E, F int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 201490
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	j = Fn12186(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 == u {
		p = j
		goto d
	}
	d = l1
	f = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201492
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	e = Fn3383(m, g, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201494
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(k+w<<3)+16))
	if uint32(h+-7665) < 168 {
		goto c
	}
	if uint32(h+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(h+-5855) {
		c = e
		n = k
		goto f
	}
c:
	l = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l
	n = y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201495
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(n+z<<3)+232))
	i = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, c, d, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201497
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	o = Fn12026(m, i, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != D {
		d = c
		f = o
		goto e
	}
	p = o
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return p
a:
	return 0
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
func Fn6929(m *base.Module, l0 int32) float64 {
	a := m.M
	var l, s, b, t, g, u, h, c, v, w, x, f, y, n, z, A int32
	var B, C, D, i, j, E, F, G, H, I int32
	var o, d, e, p, q, k, r float64
	l = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193620
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = Fn6919(m, l0, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193621
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193623
	if h == 0 {
		goto b
	}
	c = Fn3477(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193624
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193625
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(w < x) == 0 {
		r = o
		goto f
	}
	d = o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193626
	f = Fn3478(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193628
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = 0
	if f == n {
		i = n
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-4653) < 2 {
		i = f
		goto d
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = C
d:
	j = Fn6925(m, l0, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_ne(d, d) != 0 {
		q = d
		goto e
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	k = e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193625
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F < G {
		d = k
		goto g
	}
	r = k
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return r
a:
	return float64(0)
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
e:
	k = q
	goto h
c:
	if base.F64_le(d, e) != 0 {
		goto i
	}
	p = e
j:
	q = p
	goto e
i:
	p = d
	goto j
}
func Fn6942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, d, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193602
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = Fn25510(m, 83435232)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn6934(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193604
	r = Fn6934(m, l0, l1+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193605
	x = Fn6934(m, l0, l1+2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193606
	D = Fn6934(m, l0, l1+3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193607
	J = Fn3469(m, c)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 32
		return J
	}
a:
	return 0
}
func Fn7321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, i, f, v, j, w, k, x, y, g, z, A, B int32
	var C, D, c, h, l, n, o, E, d, e, p, q, r, F float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 871135331745793
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == s {
		goto b
	}
	f = Fn6611(m, i, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202828
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)+40))
	D = *(*float64)(unsafe.Add(a, uint32(f)+32))
	c = base.F64_mul(base.F64_mul(base.F64_sub(C, D), float64(0.5)), float64(3))
	h = float64(48)
	if base.F64_ne(c, c) != 0 {
		n = c
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	o = h
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 202829
	j = Fn7319(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202830
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 202831
	k = Fn7320(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202832
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	d = base.F64_add(E, float64(-12))
	e = *(*float64)(unsafe.Add(a, uint32(k)+8))
	if base.F64_ne(d, d) != 0 {
		q = d
		goto f
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	r = e
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 202833
	F = Fn7324(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202834
	g = Fn22911(m, 83039216)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202835
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = o
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_sub(r, F)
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
e:
	o = n
	goto g
c:
	if base.F64_ge(c, h) != 0 {
		goto i
	}
	l = h
j:
	n = l
	goto e
i:
	l = c
	goto j
f:
	r = q
	goto h
d:
	if base.F64_le(d, e) != 0 {
		goto k
	}
	p = e
l:
	q = p
	goto f
k:
	p = d
	goto l
}
func Fn7481(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, f, o, p, d, q, r, s, g, t int32
	var u, v, e, w, x, y, h, z, A, B, C, D int32
	_, _, _ = o, u, A
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209041
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 82648584)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209042
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3962(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	o = Fn3472(m, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209046
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+224))
	g = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209047
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209048
	u = Fn3482(m, c, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209050
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+224))
	h = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	A = Fn3482(m, c, h)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
}
func Fn7677(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, g, p, h, i, q, c, r, s, d, t int32
	var u, v, f, w, j, x, y, z, A, B, C int32
	_, _, _ = k, u, x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190422
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = Fn1944(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190424
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	g = Fn1945(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190425
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn1583(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190426
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190428
	d = Fn1572(m, c, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190429
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190430
	u = Fn1586(m, d, 123)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190431
	f = Fn1572(m, d, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190433
	if f == j {
		goto b
	}
	x = Fn1586(m, f, 125)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190434
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn7910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, e, c, p, q, r, s, i, t, f, u, v, w int32
	var x, y, g, d, z, A, B, C, j, D, h, E, F, G, H, I int32
	var k, J, K int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 580220016918529
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == l {
		goto b
	}
	c = Fn3618(m, e, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-862) < 26 {
		f = c
		goto c
	}
	i = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	f = i
c:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+116))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= l2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135098
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	d = Fn3618(m, g, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135101
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-862) < 26 {
		h = d
		goto e
	}
	j = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	h = j
e:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+100))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		k = 1
		goto f
	}
d:
	k = 0
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return k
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
}
func Fn7946(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, d, h, b, i, e, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	f = 0
	g = m.G0
	d = g - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 98797
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	b = Fn22911(m, 82847776)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 98798
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	c = Fn7947(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = base.I32_div_s(b-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 98799
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	if c != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.I32_div_s(b-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = d + 32
	return b
}
func Fn7987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, h, w, e, x, j, y, z, i, A, B, C, D int32
	var E, c, F, f, k, l, n, G, d, H, g, o, p, q, r, s float64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137231
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	h = Fn7988(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137233
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	e = Fn7989(m, h, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[42]))
	if j == y {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[43]))
	if j == z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137234
	if e == 0 {
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(e)+16))
	c = float64(318)
	F = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f = base.F64_add(F, float64(40))
	if base.F64_ne(c, c) != 0 {
		l = c
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	n = f
h:
	r = base.F64_add(base.F64_add(E, float64(20)), c)
	s = n
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137236
	i = Fn22911(m, 83101624)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn13485(m, i, s, r)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return i
	}
a:
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137235
	if e == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d = float64(318)
	H = *(*float64)(unsafe.Add(a, uint32(e)+16))
	g = base.F64_add(H, float64(40))
	if base.F64_ne(d, d) != 0 {
		p = d
		goto g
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
	q = g
j:
	r = q
	s = base.F64_add(base.F64_add(G, float64(20)), d)
	goto i
f:
	n = l
	goto h
c:
	if base.F64_ge(c, f) != 0 {
		goto k
	}
	k = f
l:
	l = k
	goto f
k:
	k = c
	goto l
g:
	q = p
	goto j
d:
	if base.F64_ge(d, g) != 0 {
		goto m
	}
	o = g
n:
	p = o
	goto g
m:
	o = d
	goto n
}
func Fn8023(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 int32) {
	a := m.M
	var p, q, b, f, i, d, g, e, r, j, s, k, t, h, u int32
	var l, c, n, v, w, o float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	l = base.F64_sub(l3, l2)
	c = base.F64_ceil(base.F64_add(base.F64_div(base.F64_abs(l), float64(3.141592653589793)), float64(-1e-09)))
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == p {
		goto d
	}
	d = base.I32_trunc_sat_f64_s(c)
e:
	if d < 1 {
		h = f
		goto b
	}
	if l4 != 0 {
		goto f
	}
	n = float64(0)
g:
	g = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 164569
	e = Fn8022(m, l1, base.F64_add(l2, base.F64_div(base.F64_mul(l, base.F64_convert_i32_s(g)), base.F64_convert_i32_s(d))))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164570
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164571
	w = *(*float64)(unsafe.Add(a, uint32(e)+16))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l0 == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164572
	o = float64(0)
	Fn12152(m, l0, l1, l1, o, o, n, v, w)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = g + 1
	if k <= d {
		g = k
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = t
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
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
	if base.F64_ne(c, c) != 0 {
		h = f
		goto b
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto i
	}
	i = -2147483648
j:
	d = i
	goto e
i:
	i = 2147483647
	goto j
f:
	n = float64(1)
	goto g
a:
	return
}
func Fn8279(m *base.Module) {
	a := m.M
	var N, O, b, P, c, Q, R, t, d, S, e, f, u, v, T, w int32
	var g, U, V, x, h, W, i, j, y, z, X, A, Y, Z, k, aa int32
	var ab, B, ac, C, l, ad, n, o, D, E, F, ae, G, af, ag, p int32
	var ah, ai, aj, H, q, ak, r, s, I, J, K, al, L, am int32
	var an, ao int64
	_ = N
	N = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 565715912359936
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	c = Fn22907(m, 82491784, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 41304700495250
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 41313290429832
	R = m.G0
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = R - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 48
	if t < 1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 13) & -2
	f = S
	u = t
c:
	v = f + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(T)
	w = u + -1
	if w != 0 {
		e = e + 2
		f = v
		u = w
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[44])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 131717
	g = Fn22907(m, 82491784, 4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 180388626496
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 158913789987
	V = m.G0
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = V - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 32
	if x < 1 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = (g + 13) & -2
	j = W
	y = x
e:
	z = j + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(X)
	A = y + -1
	if A != 0 {
		i = i + 2
		j = z
		y = A
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, _consts[45])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 131718
	Y = Fn25510(m, 82575928)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = Fn22907(m, Y, 3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	an = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = an
	B = 16
	ac = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = ac - B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + B
	if C < 1 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = (k + 15) & -4
	o = ad
	D = C
g:
	E = 4
	F = o + E
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	G = D + -1
	if G != 0 {
		n = n + E
		o = F
		D = G
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, _consts[48])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 131719
	af = Fn25510(m, 82575928)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = Fn22907(m, af, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	ao = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ao
	aj = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = aj - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	if H < 1 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = (p + 15) & -4
	s = ak
	I = H
i:
	J = 4
	K = s + J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	L = I + -1
	if L != 0 {
		r = r + J
		s = K
		I = L
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, _consts[51])) = p
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 80
	return
a:
	return
}
func Fn8411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, c, q, d, r, s, t, g int32
	var u, e, v, h, w, x, y, z, A, B int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63021
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == f {
		c = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-1438) < 16 {
		c = l1
		goto c
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63022
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63023
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	d = Fn15667(m, l3, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63025
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = Fn1702(m, d, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63026
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	e = Fn15667(m, l3, u, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63028
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	h = Fn2179(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63030
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto b
	}
	Fn5566(m, c, h, base.B2i32(s&-33 == 83))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63031
	y = Fn8460(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return y
	}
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
func Fn8487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, c, q, d, r, s, t, u int32
	var g, v, e, w, h, x, y, z, A, B, C int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63065
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == f {
		c = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-1438) < 16 {
		c = l1
		goto c
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63066
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63067
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	d = Fn15667(m, l3, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63069
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	t = Fn1736(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63070
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	e = Fn15667(m, l3, v, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63072
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	h = Fn2179(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63074
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto b
	}
	Fn5568(m, c, h, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63075
	z = Fn8460(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn8513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, c, q, d, r, s, t, g int32
	var u, e, v, h, w, x, y, z, A, B int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69364
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == f {
		c = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-1438) < 16 {
		c = l1
		goto c
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69365
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69366
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	d = Fn15667(m, l3, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69368
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = Fn1702(m, d, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69369
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	e = Fn15667(m, l3, u, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69371
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	h = Fn2179(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69373
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto b
	}
	Fn5566(m, c, h, base.B2i32(s&-33 == 83))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69374
	y = Fn8460(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return y
	}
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
func Fn9065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, g, n, o, p, h, q, c, d, r, i, s, t int32
	var u, e, v, w, x, f, y, z int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 82596
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = *(*int32)(unsafe.Add(a, _consts[55]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = g | 1
	Fn9064(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	if l0 == o {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[57]))
	if l0 == p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82597
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82599
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == q {
		goto a
	}
	d = Fn5061(m, c, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82601
	if d == i {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = Fn5020(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = t
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return f
b:
	return 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82605
	if l1 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = x
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82602
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82603
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = Fn19197(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82604
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = w
	goto c
}
func Fn9117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, b, n, g, o, h, p, c, q, r, s, d, t, e, u int32
	var i, v, w, j, x, k, y, z, A, B int32
	_ = v
	f = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 83269
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83270
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	h = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83271
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83272
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83273
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	d = Fn1572(m, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83275
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83277
	if e == i {
		goto b
	}
	v = Fn1586(m, e, 34)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	j = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83280
	if g == k {
		goto b
	}
	y = Fn9111(m, b, l2, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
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
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, b, n, g, o, h, p, c, q, r, s, d, t, e, u int32
	var i, v, w, j, x, k, y, z, A, B int32
	_ = v
	f = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 85648
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85649
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	h = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85650
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85651
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85652
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	d = Fn1572(m, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85656
	if e == i {
		goto b
	}
	v = Fn1586(m, e, 34)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85657
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	j = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85659
	if g == k {
		goto b
	}
	y = Fn9131(m, b, l2, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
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
func Fn9195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, b, n, g, o, h, p, c, q, r, s, d, t, e, u int32
	var i, v, w, j, x, k, y, z, A, B int32
	_ = v
	f = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 83478
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83479
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	h = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83481
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83482
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	d = Fn1572(m, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83484
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83486
	if e == i {
		goto b
	}
	v = Fn1586(m, e, 34)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	j = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83489
	if g == k {
		goto b
	}
	y = Fn9184(m, b, l2, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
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
func Fn9234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, d, r, c, e, s, t, f, u, g int32
	var v, h, i, w, x, y, z, A int32
	var j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 355021996687364
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82661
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(q&-2 == 1436) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82662
	e = Fn5530(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82663
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82664
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	f = Fn15667(m, l3, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82665
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn12457(m, e, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82666
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn16620(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82668
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if h == 0 {
		goto b
	}
	x = Fn9229(m, b, c, l3, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
d:
	d = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82661
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	c = d
	goto e
a:
	return 0
}
func Fn9262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, d, r, c, e, s, t, f, u, g int32
	var v, h, i, w, x, y, z, A int32
	var j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 354901737603076
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82633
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(q&-2 == 1436) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82634
	e = Fn5530(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82635
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82636
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	f = Fn15667(m, l3, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn12457(m, e, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82638
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn16620(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82640
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if h == 0 {
		goto b
	}
	x = Fn9252(m, b, l2, c, l3, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
d:
	d = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82633
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	c = d
	goto e
a:
	return 0
}
func Fn9278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, d, r, c, e, s, t, f, u, g int32
	var v, h, i, w, x, y, z, A int32
	var j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 355082126229508
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82675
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(q&-2 == 1436) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82676
	e = Fn5530(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82677
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82678
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	f = Fn15667(m, l3, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82679
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn12457(m, e, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82680
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn16620(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if h == 0 {
		goto b
	}
	x = Fn9273(m, b, c, l3, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
d:
	d = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82675
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	c = d
	goto e
a:
	return 0
}
func Fn9290(m *base.Module) {
	a := m.M
	var q, r, b, s, t, u, d, v, h, w, x, y, z, A, B, C int32
	var D, E, i, e, F, f, g, j, k, l, G, n, H, I, c, J int32
	var o, K, p, L, N, O, P, Q int32
	_ = P
	q = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 61221
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	t = Fn25510(m, 82575928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = Fn22907(m, t, 8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 16
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b+h))) = w
	x = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	z = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = z
	A = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	E = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = E - h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if i < 1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = F
	j = i
c:
	k = 4
	l = g + k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	n = j + -1
	if n != 0 {
		f = f + k
		g = l
		j = n
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 61222
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	H = Fn3469(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = H
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 61223
	c = Fn22911(m, 82755664)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 61224
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = Fn22911(m, 82907560)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 61225
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
		p = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
		L = *(*int32)(unsafe.Add(a, _consts[9]))
		N = *(*int32)(unsafe.Add(a, _consts[10]))
		O = base.I32_div_s(c-N, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		P = 0
		*(*int32)(unsafe.Add(a, _consts[71])) = c
		Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, d, r, c, e, s, t, f, u, g int32
	var v, h, i, w, x, y, z, A int32
	var j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 354961867145220
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82647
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(q&-2 == 1436) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82648
	e = Fn5530(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82650
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	f = Fn15667(m, l3, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82651
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn12457(m, e, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82652
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn16620(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82654
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if h == 0 {
		goto b
	}
	x = Fn9297(m, b, l2, c, l3, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
d:
	d = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82647
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	c = d
	goto e
a:
	return 0
}
func Fn9362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, g, p, e, q, r, s, t, u, v, w, h, c int32
	var x, y, z, f, A, i, B, C, j, k, d, D, E int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7822
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	g = *(*int32)(unsafe.Add(a, _consts[72]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = g | 1
	Fn9033(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7823
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7824
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	e = Fn1709(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7825
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7826
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < e+l2 {
		d = r
		goto b
	}
	h = 1
	if e < h {
		d = h
		goto b
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7827
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	f = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l1, l2+c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7828
	if uint32(f+-65) < 26 {
		goto f
	}
	i = f
g:
	B = Fn1702(m, l0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != B {
		goto h
	}
	j = 1
	k = c + j
	if e == k {
		d = j
		goto b
	}
	c = k
	goto e
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return d
h:
	d = 0
	goto b
f:
	i = f | 32
	goto g
}
func Fn9597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, f, o, g, p, q, r, c, s, e, h, t, u int32
	var v, w, d, x, i, y, z, A, B, C, D int32
	var j float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 183775
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	j = float64(7)
	f = Fn13622(m, j, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 183776
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 183777
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+192))
	c = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 183779
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = Fn12321(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 183781
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+192))
	d = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 183783
	if d == i {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+120))
	m.T0[A].(func(*base.Module, int32, int32))(m, d, f)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn9955(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x int32
	var d, e, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135686
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83119808)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135687
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135688
	d = float64(0)
	Fn13873(m, c, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135689
	e = base.F64_add(l2, float64(-10))
	Fn13873(m, c, e, float64(0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135690
	f = base.F64_mul(l3, float64(0.5))
	Fn13873(m, c, l2, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135691
	Fn13873(m, c, e, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135692
	Fn13873(m, c, float64(0), l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135693
	Fn13873(m, c, float64(10), f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135694
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135695
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+120))
	m.T0[v].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
}
func Fn10441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, n, b, o, e, d, p, q, r, s, j, t, f, c, u, v int32
	var w, g, k, x, y, h, z, A, l, B, C int32
	i = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 766982374817794
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto a
	}
	d = Fn3606(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178578
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-6825) {
		f = d
		goto e
	}
	j = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	f = j
e:
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178580
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	if c == u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[74]))
	if c == v {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[75]))
	if c != w {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178582
	if g == k {
		goto a
	}
	x = Fn10456(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 178583
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178585
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	z = Fn10456(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if uint32(z) < uint32(x) {
		l = 1
		goto f
	}
c:
	l = 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return l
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
func Fn10632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, e, r, f, s, g, h, i, t, c, u, j, v int32
	var w, x, k, y, l, n, z, d, A, B int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47569
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	e = *(*int32)(unsafe.Add(a, _consts[76]))
	if e&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = e | 1
	Fn10622(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47570
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47571
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	f = Fn1730(m, l0, 46, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == -1 {
		d = 0
		goto b
	}
	g = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47572
	h = g + 1
	i = Fn1703(m, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47574
	if l1 == 0 {
		goto c
	}
	c = Fn3383(m, l1, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47575
	if c == j {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-1) < 2 {
		d = c
		goto b
	}
	k = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47576
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn1730(m, l0, 46, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != -1 {
		g = n
		goto e
	}
	d = l
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return d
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
func Fn11158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, g, d, o, p, q, r, c, s, e, t, u int32
	var f, v, w, x, y int32
	var h, i, z, A float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161062
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	h = Fn11119(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161064
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	i = m.T0[q].(func(*base.Module, int32, int32) float64)(m, d, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161065
	c = Fn22911(m, 82994912)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161066
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn11121(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161068
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	z = Fn15477(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161069
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn11121(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161071
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	A = Fn15477(m, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(h, i)
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = z
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = i
		*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_add(h, A)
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
func Fn11191(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, c, d, g, e, s, f, t, h, i, u, v, j int32
	var k, w, x, y, z, A, l, B, C int32
	var n int64
	var o float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == p {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160580
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160581
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	e = Fn12457(m, g, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 160582
	f = Fn11190(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160584
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if f == 0 {
		goto b
	}
	i = Fn17976(m, f, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160585
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = Fn22911(m, 83110744)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160587
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if e == 0 {
		goto b
	}
	x = Fn12499(m, e, i, j, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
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
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160588
	o = float64(0)
	z = Fn13749(m, o, o)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		l = z
		goto d
	}
a:
	return 0
}
func Fn11194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, e, d, h, o, i, p, q, r, s, t, c int32
	var u, f, v, g, w, x, y int32
	var z, A, B, C float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160652
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	z = Fn11195(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160654
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if e == 0 {
		goto b
	}
	h = Fn2906(m, e, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160655
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn11777(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160657
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	A = m.T0[s].(func(*base.Module, int32, int32) float64)(m, d, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160658
	c = Fn22911(m, 82994912)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160660
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	B = Fn15477(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160662
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	C = Fn15477(m, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = A
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = B
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_add(z, C)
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
func Fn11332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, d, g, n, o, p, q, c, r, e, h, i, s int32
	var t, u, v, w, x, f, y, z, A, B int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126382
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn12321(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 126383
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126384
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+192))
	c = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126386
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c != 0 {
		i = h
		goto c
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126389
	f = Fn22911(m, 82587408)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126390
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126391
	Fn22925(m, f)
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
c:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+192))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126388
	if c == 0 {
		goto b
	}
	i = e
	goto c
}
func Fn11424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, j, b, k, l, d, n, e, o, c, p, q, r, f, s, t int32
	var u, h, v, w, x, y, z, i, A, B int32
	_ = t
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 551104433618947
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l2 == g {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[78]))
	d = Fn390(m, l2, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128316
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto b
	}
	e = Fn10754(m, l1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128317
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128318
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128319
	r = *(*int32)(unsafe.Add(a, _consts[79]))
	f = Fn1572(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128321
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	t = Fn1572(m, f, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128322
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128323
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	w = Fn10691(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return i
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128324
	y = Fn10689(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = y
	goto d
}
func Fn11503(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, p, c, q, e, r, s, t, g, u int32
	var v, w, h, f, x, y, z, i, A, B, C, D, E int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85837
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = Fn22911(m, 82510672)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85838
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	o = Fn25510(m, 82509136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = Fn22907(m, o, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn22911(m, 82509392)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85840
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn413(m, e, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(g)
	h = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85841
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	f = Fn22911(m, 82509392)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85842
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	y = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn413(m, f, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85843
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn428(m, d, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn11554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, e, n, o, p, q, r int32
	var s int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128545
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l3 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128546
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 != l2 {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128551
	if c == 0 {
		goto c
	}
	e = Fn2906(m, c, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128552
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128553
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn10783(m, l1, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128554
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
func Fn11637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, p, q, r, s, e int32
	var t, u, f, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127708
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127709
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-5889) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = Fn25510(m, 82999752)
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
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127712
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c != 0 {
		goto d
	}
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
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+116))
	m.T0[D].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127713
	F = Fn8460(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
}
func Fn11675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, r, s, h, t, u, i, f, v, j, e int32
	var k, d, l, w, x, y, z, A, c, B, C int32
	var D, E int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l0 == l1 {
		c = 1
		goto a
	}
	g = 0
	if l1 == g {
		c = g
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = r + s<<3
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(t+-6775) < 4294967294 {
		c = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162765
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(u+-6775) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162766
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	e = i
	k = l1
e:
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162767
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if e == 0 {
		goto b
	}
	if e == d {
		c = 1
		goto a
	}
	if d != 0 {
		goto f
	}
	c = 0
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162766
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if f == 0 {
		goto b
	}
	e = j
	k = f
	goto e
c:
	return 0
f:
	l = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(y+-3991) < 2) == 0 {
		c = l
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162768
	E = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if D != E {
		c = l
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = base.B2i32(z == A)
	goto a
}
func Fn11696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, e, n, o, p, q, r, s int32
	var t, u, v, d, w, x, y, z int32
	_, _ = l, o
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 169639
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169640
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	i = Fn2977(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169644
	c = Fn22911(m, 83025128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169645
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 728589662158848
	o = Fn4163(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
	return c
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 169641
	d = Fn22911(m, 82573472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169642
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	x = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn1605(m, d, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169643
	Fn22925(m, d)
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
func Fn11697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, e, n, o, p, q, r, s int32
	var t, u, v, d, w, x, y, z int32
	_, _ = l, o
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 169646
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169647
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = Fn2977(m, l1, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169651
	c = Fn22911(m, 83025128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169652
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 728589662158848
	o = Fn4163(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
	return c
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 169648
	d = Fn22911(m, 82573472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169649
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	x = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn1605(m, d, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169650
	Fn22925(m, d)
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
func Fn12127(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, e, l, c, n, o, p, q, f, r, s, t, g int32
	var u, d, v, w, x, y, h, z, A, B, C, D int32
	_, _, _ = i, x, A
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 88151
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[86]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = e | 1
	Fn12128(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88152
	c = Fn22911(m, 82661232)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88153
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	o = Fn25522(m, 83044024)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn3810(m, c, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if l1 == f {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 88155
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88156
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88157
	x = Fn1626(m, d, u)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88158
	h = Fn1573(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88160
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if c == 0 {
		goto d
	}
	A = Fn3830(m, c, g, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn12358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, l, b, n, f, o, p, q, d, r, g, s, t, u, e, v int32
	var w, x, y, k, z, A, B, c, C, i, D, E, F, h, G, H int32
	j = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 789350564495362
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == j {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+180))
	d = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183787
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+180))
	e = m.T0[u].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183789
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if e == k {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183790
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 83047504)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183791
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 2
	D = base.I32_div_s(z+x, i)
	E = base.I32_div_s(A+w, i)
	F = base.I32_div_s(B+y, i)
	h = 255
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F & h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E & h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D & h
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return c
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
func Fn13045(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var G, H, d, I, J, K, a, l, e, n, g, o, w, x, i, p int32
	var y, z, A, L, N, O, P, Q, b, q, f, r, h, s, B, C int32
	var j, t, D, E, F, u, R, v, S, T, U, V, k, W, X, Y int32
	var Z, aa, ab int32
	G = 0
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 1
	I = *(*int32)(unsafe.Add(c, _consts[0]))
	*(*int32)(unsafe.Add(c, _consts[0])) = d + 12
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = I
	if l1 == G {
		goto b
	}
	J = *(*int32)(unsafe.Add(c, _consts[1]))
	K = *(*int32)(unsafe.Add(c, uint32(l1)))
	a = *(*int32)(unsafe.Add(c, uint32(J+K<<3)+16))
	l = -28
	e = -2
	n = -4
	g = -8
	o = -6
	w = -16
	x = -24
	i = -14
	p = -12
	y = -22
	z = -10
	A = -20
	if base.B2i32(uint32(a+-1415) < 6904)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(l))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(e))&base.B2i32(uint32(a+-2051) < uint32(e)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(n)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < uint32(g))&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5079) < 4294967238)&base.B2i32(uint32(a+-5109) < uint32(l)))&(base.B2i32(uint32(a+-5607) < 4294966800)&base.B2i32(uint32(a+-5703) < 4294967202))&(base.B2i32(uint32(a+-5711) < uint32(e))&base.B2i32(uint32(a+-5717) < uint32(e)))&(base.B2i32(uint32(a+-5725) < uint32(e))&base.B2i32(uint32(a+-5771) < 4294967254))&(base.B2i32(uint32(a+-6003) < 4294967148)&base.B2i32(uint32(a+-6061) < 4294967240))&(base.B2i32(uint32(a+-6409) < 4294966952)&base.B2i32(uint32(a+-6521) < 4294967232))&(base.B2i32(uint32(a+-6529) < uint32(o))&base.B2i32(uint32(a+-6637) < 4294967190))&(base.B2i32(uint32(a+-6655) < uint32(w))&base.B2i32(uint32(a+-6707) < 4294967246))&(base.B2i32(uint32(a+-6763) < 4294967250)&base.B2i32(uint32(a+-6793) < uint32(x)))&(base.B2i32(uint32(a+-6803) < uint32(g))&base.B2i32(uint32(a+-6819) < uint32(i)))&(base.B2i32(uint32(a+-6835) < uint32(p))&base.B2i32(uint32(a+-6857) < 4294967278))&(base.B2i32(uint32(a+-6873) < uint32(i))&base.B2i32(uint32(a+-6901) < uint32(y)))&(base.B2i32(uint32(a+-6915) < uint32(z))&base.B2i32(uint32(a+-6925) < uint32(e)))&(base.B2i32(uint32(a+-6955) < uint32(l))&base.B2i32(uint32(a+-7069) < 4294967226))&(base.B2i32(uint32(a+-7073) < uint32(e))&base.B2i32(uint32(a+-7079) < uint32(n)))&(base.B2i32(uint32(a+-7083) < uint32(e))&base.B2i32(uint32(a+-7088) < 4294967293))&(base.B2i32(uint32(a+-7117) < 4294967271)&base.B2i32(uint32(a+-7191) < 4294967266))&(base.B2i32(uint32(a+-7203) < uint32(g))&base.B2i32(uint32(a+-7211) < uint32(e)))&(base.B2i32(uint32(a+-7221) < uint32(g))&base.B2i32(uint32(a+-7247) < uint32(x)))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(A)))&(base.B2i32(uint32(a+-7377) < uint32(p))&base.B2i32(uint32(a+-7391) < uint32(n)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(z)))&(base.B2i32(uint32(a+-7455) < uint32(o))&base.B2i32(uint32(a+-7483) < uint32(y)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7671) < uint32(o)))&(base.B2i32(uint32(a+-7689) < uint32(g))&base.B2i32(uint32(a+-7707) < uint32(w)))&(base.B2i32(uint32(a+-7717) < uint32(e))&base.B2i32(uint32(a+-7727) < uint32(g)))&(base.B2i32(uint32(a+-7741) < uint32(p))&base.B2i32(uint32(a+-7797) < uint32(A)))&(base.B2i32(uint32(a+-7813) < uint32(i))&base.B2i32(uint32(a+-7817) < uint32(e)))&(base.B2i32(uint32(a+-7833) < uint32(i))&base.B2i32(uint32(a+-7959) < uint32(g)))&(base.B2i32(uint32(a+-8039) < 4294967218)&base.B2i32(uint32(a+-8043) < uint32(e)))&(base.B2i32(uint32(a+-8307) < 4294967034)&base.B2i32(uint32(a+-8317) < uint32(g)))&1 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(c, _consts[1]))
	N = *(*int32)(unsafe.Add(c, uint32(l1)))
	O = *(*int32)(unsafe.Add(c, uint32(L+N<<3)+16))
	if uint32(O+-3769) < 2 {
		goto b
	}
	*(*int64)(unsafe.Add(c, uint32(d)+24)) = 209187
	P = *(*int32)(unsafe.Add(c, _consts[1]))
	Q = *(*int32)(unsafe.Add(c, uint32(l1)))
	b = *(*int32)(unsafe.Add(c, uint32(P+Q<<3)+16))
	q = -28
	f = -2
	r = -4
	h = -8
	s = -6
	B = -16
	C = -24
	j = -14
	t = -12
	D = -22
	E = -10
	F = -20
	if base.B2i32(uint32(b+-1415) < 6904)&base.B2i32(uint32(b+-1432) < 4294967291)&(base.B2i32(uint32(b+-1462) < uint32(q))&base.B2i32(uint32(b+-1839) < 4294966921))&(base.B2i32(uint32(b+-1843) < uint32(f))&base.B2i32(uint32(b+-2051) < uint32(f)))&(base.B2i32(uint32(b+-2183) < 4294967166)&base.B2i32(uint32(b+-3705) < 4294965776))&(base.B2i32(uint32(b+-3769) < 4294967234)&base.B2i32(uint32(b+-4049) < 4294967018))&(base.B2i32(uint32(b+-4371) < 4294966976)&base.B2i32(uint32(b+-4381) < uint32(r)))&(base.B2i32(uint32(b+-4719) < 4294966960)&base.B2i32(uint32(b+-4865) < 4294967152))&(base.B2i32(uint32(b+-4875) < uint32(h))&base.B2i32(uint32(b+-5019) < 4294967154))&(base.B2i32(uint32(b+-5079) < 4294967238)&base.B2i32(uint32(b+-5109) < uint32(q)))&(base.B2i32(uint32(b+-5607) < 4294966800)&base.B2i32(uint32(b+-5703) < 4294967202))&(base.B2i32(uint32(b+-5711) < uint32(f))&base.B2i32(uint32(b+-5717) < uint32(f)))&(base.B2i32(uint32(b+-5725) < uint32(f))&base.B2i32(uint32(b+-5771) < 4294967254))&(base.B2i32(uint32(b+-6003) < 4294967148)&base.B2i32(uint32(b+-6061) < 4294967240))&(base.B2i32(uint32(b+-6409) < 4294966952)&base.B2i32(uint32(b+-6521) < 4294967232))&(base.B2i32(uint32(b+-6529) < uint32(s))&base.B2i32(uint32(b+-6637) < 4294967190))&(base.B2i32(uint32(b+-6655) < uint32(B))&base.B2i32(uint32(b+-6707) < 4294967246))&(base.B2i32(uint32(b+-6763) < 4294967250)&base.B2i32(uint32(b+-6793) < uint32(C)))&(base.B2i32(uint32(b+-6803) < uint32(h))&base.B2i32(uint32(b+-6819) < uint32(j)))&(base.B2i32(uint32(b+-6835) < uint32(t))&base.B2i32(uint32(b+-6857) < 4294967278))&(base.B2i32(uint32(b+-6873) < uint32(j))&base.B2i32(uint32(b+-6901) < uint32(D)))&(base.B2i32(uint32(b+-6915) < uint32(E))&base.B2i32(uint32(b+-6925) < uint32(f)))&(base.B2i32(uint32(b+-6955) < uint32(q))&base.B2i32(uint32(b+-7069) < 4294967226))&(base.B2i32(uint32(b+-7073) < uint32(f))&base.B2i32(uint32(b+-7079) < uint32(r)))&(base.B2i32(uint32(b+-7083) < uint32(f))&base.B2i32(uint32(b+-7088) < 4294967293))&(base.B2i32(uint32(b+-7117) < 4294967271)&base.B2i32(uint32(b+-7191) < 4294967266))&(base.B2i32(uint32(b+-7203) < uint32(h))&base.B2i32(uint32(b+-7211) < uint32(f)))&(base.B2i32(uint32(b+-7221) < uint32(h))&base.B2i32(uint32(b+-7247) < uint32(C)))&(base.B2i32(uint32(b+-7341) < 4294967204)&base.B2i32(uint32(b+-7363) < uint32(F)))&(base.B2i32(uint32(b+-7377) < uint32(t))&base.B2i32(uint32(b+-7391) < uint32(r)))&(base.B2i32(uint32(b+-7431) < 4294967258)&base.B2i32(uint32(b+-7447) < uint32(E)))&(base.B2i32(uint32(b+-7455) < uint32(s))&base.B2i32(uint32(b+-7483) < uint32(D)))&(base.B2i32(uint32(b+-7641) < 4294967140)&base.B2i32(uint32(b+-7671) < uint32(s)))&(base.B2i32(uint32(b+-7689) < uint32(h))&base.B2i32(uint32(b+-7707) < uint32(B)))&(base.B2i32(uint32(b+-7717) < uint32(f))&base.B2i32(uint32(b+-7727) < uint32(h)))&(base.B2i32(uint32(b+-7741) < uint32(t))&base.B2i32(uint32(b+-7797) < uint32(F)))&(base.B2i32(uint32(b+-7813) < uint32(j))&base.B2i32(uint32(b+-7817) < uint32(f)))&(base.B2i32(uint32(b+-7833) < uint32(j))&base.B2i32(uint32(b+-7959) < uint32(h)))&(base.B2i32(uint32(b+-8039) < 4294967218)&base.B2i32(uint32(b+-8043) < uint32(f)))&(base.B2i32(uint32(b+-8307) < 4294967034)&base.B2i32(uint32(b+-8317) < uint32(h)))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = 209189
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = l1
	v = l1
e:
	S = *(*int32)(unsafe.Add(c, _consts[1]))
	T = *(*int32)(unsafe.Add(c, uint32(v)))
	U = *(*int32)(unsafe.Add(c, uint32(S+T<<3)+148))
	m.T0[U].(func(*base.Module, int32, int32))(m, v, l0)
	c = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(c, uint32(d)+12))
	*(*int32)(unsafe.Add(c, _consts[0])) = aa
	m.G0 = d + 32
	return
c:
	Fn22909(m)
	c = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = 209190
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = 209192
	k = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = k
	if k == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(c, _consts[1]))
	X = *(*int32)(unsafe.Add(c, uint32(k)))
	Y = *(*int32)(unsafe.Add(c, uint32(W+X<<3)+120))
	m.T0[Y].(func(*base.Module, int32, int32))(m, k, l1)
	c = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
d:
	u = Fn25607(m)
	c = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = 209189
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = u
	if u == 0 {
		goto c
	}
	v = u
	goto e
a:
	return
}
func Fn13359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, h, i, p, q, r, d, s, t, j, u int32
	var v, g, w int32
	var x, y, z, A, e, f int64
	k = 0
	l = m.G0
	b = l - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 == k {
		goto c
	}
	base.MemoryFill(m, b+28, int32(0), int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25518
	c = Fn22911(m, 83097176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	x = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	z = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = x
	if l2 == i {
		g = c
		goto b
	}
	d = b + 32
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25520
	s = Fn12916(m, c, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 64
	return g
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25521
	j = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	u = Fn12883(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = u
		goto b
	}
a:
	return 0
}
func Fn13398(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, f, c, g, k, b, l, n, o, p, q, r, s, t, h int32
	var u, v, w, d, e int32
	_ = i
	i = 0
	j = m.G0
	f = j - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	if l0 < 100 {
		goto c
	}
	if 900 < uint32(l0) {
		goto d
	}
	g = l0 + 50
	k = base.I32_rem_u_s(g&65535, int32(100))
	b = g - k
	if 499 < b {
		goto e
	}
	if 299 < b {
		goto f
	}
	if b == 100 {
		goto c
	}
	if b != 200 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	d = l
	e = c
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = f + 32
	return d
c:
	w = *(*int32)(unsafe.Add(a, _consts[89]))
	d = w
	e = c
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 32018
	h = Fn22911(m, 83101016)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = h
	e = v
	goto a
h:
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	d = t
	e = c
	goto a
i:
	s = *(*int32)(unsafe.Add(a, _consts[93]))
	d = s
	e = c
	goto a
j:
	r = *(*int32)(unsafe.Add(a, _consts[94]))
	d = r
	e = c
	goto a
k:
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	d = q
	e = c
	goto a
d:
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	d = p
	e = c
	goto a
e:
	if 699 < b {
		goto l
	}
	if b == 500 {
		goto j
	}
	if b != 600 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[96]))
	d = o
	e = c
	goto a
f:
	if b == 300 {
		goto k
	}
	if b != 400 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[97]))
	d = n
	e = c
	goto a
l:
	if b == 700 {
		goto i
	}
	if b == 800 {
		goto h
	}
	if b != 900 {
		goto b
	}
	goto d
g:
	return 0
}
func Fn13742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, o, e, p, c, q, r, s, t, u, d int32
	var f, v, w, x, y, g, z, h, A, B, C int32
	var D float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 162599
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162600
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162602
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+148))
	m.T0[s].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = Fn13741(m, l0, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162604
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = Fn12063(m, D)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162605
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	g = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162607
	if d == h {
		goto b
	}
	Fn12596(m, d, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn13791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92257
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92264
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	c = Fn1953(m, l1, 57600, 8629)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92266
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = Fn1953(m, c, 57603, 9166)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn13870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, b, k, l, e, n, o, f, c, p, q, r, d, s, t int32
	var u, v, i, w, g, x, y, z, A, B int32
	var C, D float64
	_ = n
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92346
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	Fn13869(m, l0, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92348
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	n = Fn3482(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92350
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92351
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92352
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92353
	d = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92355
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-4655) {
		g = d
		goto e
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
	g = i
e:
	C = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92356
	D = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13871(m, l0, C, D)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92352
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y < z {
		goto d
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
a:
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
}
func Fn14466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, b, p, q, r, s, t, u, d, v, w, x, y, z, c int32
	var A, h, i, j, B, C int32
	var D, E, e, f, k, l, n float64
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120635
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l1 == g {
		d = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-5325) {
		d = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l2 == 0 {
		c = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-5325) {
		c = l2
		goto d
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120637
	if d != 0 {
		goto g
	}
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
	f = *(*float64)(unsafe.Add(a, uint32(c+h)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120641
	i = base.F64_gt(e, f) - base.F64_gt(f, e)
	if i != 0 {
		j = i
		goto h
	}
	k = float64(1)
	l = base.F64_div(k, e)
	n = base.F64_div(k, f)
	j = base.F64_eq(f, f) - base.F64_eq(e, e) + base.F64_gt(l, n) - base.F64_gt(n, l)
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return j
g:
	E = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120639
	if c == 0 {
		goto b
	}
	h = 16
	e = E
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120638
	if d == 0 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120640
	if c == 0 {
		goto b
	}
	h = 8
	e = D
	goto e
}
func Fn14812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, c, q, r, s, f, d, t, j, u, v, w int32
	var x, y, g, h, k, z, i, A, B, l, C, D int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130057
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130059
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130060
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130061
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r < s {
		goto d
	}
	l = 2147483647
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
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
d:
	f = 2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130062
	d = Fn3478(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130063
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	if d == j {
		g = j
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-6041) {
		g = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130065
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	k = Fn14799(m, h, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130066
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if f < k {
		goto g
	}
	i = k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130061
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		f = i
		goto f
	}
	l = i
	goto e
g:
	i = f
	goto h
}
func Fn14814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, j, r, e, f, s, c, t, u, v, g, d, w int32
	var k, x, y, z, A, B, h, l, C, i, D, E, n, F, G int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 129982
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	j = Fn14799(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129984
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn14741(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129986
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129987
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129988
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(u < v) == 0 {
		n = j
		goto d
	}
	g = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129989
	d = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = 0
	if d == k {
		h = k
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967289 < uint32(z+-6047) {
		h = d
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = A
c:
	l = Fn14800(m, l0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129992
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if g < l {
		goto f
	}
	i = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129988
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D < E {
		g = i
		goto e
	}
	n = i
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return n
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
f:
	i = g
	goto g
}
func Fn14815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, j, r, e, f, s, c, t, u, v, g, d, w int32
	var k, x, y, z, A, B, h, l, C, i, D, E, n, F, G int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 129993
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	j = Fn14799(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129995
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn14741(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129997
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129998
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129999
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(u < v) == 0 {
		n = j
		goto d
	}
	g = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130000
	d = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130002
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = 0
	if d == k {
		h = k
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967289 < uint32(z+-6047) {
		h = d
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = A
c:
	l = Fn14800(m, l0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130003
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l < g {
		goto f
	}
	i = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129999
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D < E {
		g = i
		goto e
	}
	n = i
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return n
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
f:
	i = g
	goto g
}
func Fn14878(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, d, s, h, i, f, e, g, t, u int32
	var v, j, w, x, y, k, z, A int32
	var l int64
	_, _ = n, x
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 695767522082820
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = Fn22911(m, 82646704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161997
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn3419(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161998
	d = Fn2190(m, l0, 44, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161999
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h < 1 {
		goto c
	}
	i = h
	f = (d + 15) & -4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162000
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162001
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162002
	g = Fn2179(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162004
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = Fn1709(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn2179(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162007
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto b
	}
	x = Fn3413(m, c, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	k = i + -1
	if k != 0 {
		i = k
		f = f + 4
		goto d
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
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
func Fn14882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, h, i, e, u, v, j, f, k, l, w int32
	var g, x, y, c, n, o, z, p, A, B, C, D, E int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 162057
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	d = Fn12482(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162058
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		e = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i == 0 {
		c = d
		goto c
	}
	e = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162062
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = Fn1709(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 1 {
		c = d
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162063
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != 0 {
		g = l
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = w
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162065
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	x = Fn12457(m, k, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162066
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = Fn14878(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162067
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = Fn12484(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162069
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if c == 0 {
		goto b
	}
	B = Fn12490(m, c, p)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return B
	}
a:
	return 0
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
}
func Fn15145(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var k, l, b, n, o, p, q, r, c, s, t, d, u, v, w, x int32
	var y float32
	var e, f, g, h, i, j float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if o != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90452
	Fn15121(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90453
	Fn15122(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90454
	Fn15123(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90456
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90457
	y = Fn15124(m, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn21597(m, c, base.F32_demote_f64(l3), y)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90458
	d = 0
	Fn15146(m, l0, l3, l4, l1, l2, float64(0), d, d, l5, l6)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90459
	Fn15125(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	if base.F64_gt(l3, e) == 0 {
		g = e
		goto d
	}
	f = base.F64_add(l3, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = f
	g = f
d:
	h = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	if base.F64_gt(l4, h) == 0 {
		j = h
		goto e
	}
	i = base.F64_add(l4, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = i
	j = i
e:
	if base.F64_gt(l5, g) == 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_add(l5, float64(1))
f:
	if base.F64_gt(l6, j) == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = base.F64_add(l6, float64(1))
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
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
a:
	return
}
func Fn15299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, c, d, l, n, e, o, p, q, r, s, t int32
	var g, u, v, w, h, x, y, z int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 449846284648450
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == i {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104739
	if l1 == 0 {
		goto b
	}
	d = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104740
	l = Fn1952(m, d, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104745
	o = Fn2169(m, e, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104746
	q = Fn1709(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104747
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104749
	s = Fn1709(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = Fn1706(m, e, 0, q-s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104744
	if g != 0 {
		e = g
		goto e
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
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104741
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104743
	v = Fn1709(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = Fn1703(m, d, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104739
	if h != 0 {
		d = h
		goto c
	}
	goto b
a:
	return 0
}
func Fn15400(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, n, b, o, d, p, e, q, r, s, t, u, v, h, w, x int32
	var y, f, g, z, k, A, B, C, D, E, i, F, G, l, H, c int32
	var I, J int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41674067673090
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l0 == j {
		goto f
	}
	d = -1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p < 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9704
	e = Fn3618(m, l0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9706
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto g
	}
	h = 0
c:
	w = Fn15398(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y < 3 {
		c = d
		goto b
	}
	f = 2
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9707
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn3618(m, l0, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9709
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	k = 0
	if g == k {
		i = k
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1403) < 2 {
		i = g
		goto d
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = D
d:
	F = Fn15398(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto i
	}
	c = f
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return c
f:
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
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-1403) < 2 {
		h = e
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
	goto c
e:
	c = d
	goto b
i:
	l = f + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l < H {
		f = l
		goto h
	}
	goto e
	goto e
}
func Fn15401(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, c, o, p, g, d, q, r, s, t, u int32
	var v, e, w, x, y, h, z, A, B, i, C, D int32
	_, _, _ = j, w, A
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9691
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = Fn15400(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != -1 {
		goto d
	}
	i = l0
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return i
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9692
	c = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9694
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9695
	g = 0
	d = Fn3618(m, l0, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = g
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-1403) < 2 {
		e = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9698
	if c == 0 {
		goto b
	}
	w = Fn3413(m, c, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9700
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = Fn3496(m, l0, f+1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9702
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	A = Fn3482(m, c, h)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		i = c
		goto e
	}
a:
	return 0
}
func Fn15412(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var i, j, b, k, g, l, c, n, o, p, q, r, s, t, u, e int32
	var v, w, x, y int32
	var d, h, f int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 27806
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = *(*int32)(unsafe.Add(a, _consts[98]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = g | 1
	Fn15366(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	if l1 < 1 {
		goto d
	}
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27807
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27809
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	h = m.T0[p].(func(*base.Module, int32, int64) int64)(m, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn1682(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= -1 {
		goto g
	}
	f = d + -1
h:
	if 0 < f {
		d = f
		goto e
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 27811
	e = Fn22911(m, 82571424)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27812
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	w = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn1605(m, e, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27813
	Fn22925(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
f:
	f = d - h
	goto h
}
func Fn15487(m *base.Module) {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, d, o, p int32
	_ = o
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120602
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[100]))
	c = Fn2252(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn15489(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120604
	l = Fn15489(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = e
		goto c
	}
b:
	d = 1
c:
	o = 0
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(d)
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
a:
	return
}
func Fn15489(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, b, g, e, h, i, j, k, l, n, o, c, p int32
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 517968760930304
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	e = *(*int32)(unsafe.Add(a, _consts[102]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = e | 1
	Fn15487(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	if l0 == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120600
	i = *(*int32)(unsafe.Add(a, _consts[103]))
	j = Fn1736(m, l0, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120601
	l = *(*int32)(unsafe.Add(a, _consts[104]))
	n = Fn1714(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = d
		goto b
	}
d:
	c = 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn15716(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, c, p, e, d, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _ = f, s, u
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 681491050790915
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158673
	Fn21047(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158674
	Fn21047(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158675
	l = Fn21045(m, l0, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158676
	Fn21047(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 158677
	c = Fn22911(m, 83205264)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158678
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	d = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158679
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158680
	s = Fn1586(m, d, 63)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158681
	u = Fn1586(m, d, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158682
	w = Fn1573(m, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[9]))
		A = *(*int32)(unsafe.Add(a, _consts[10]))
		B = base.I32_div_s(c-A, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		C = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn16093(m *base.Module, l0 int32) int32 {
	b := m.M
	var y, z, c, A, g, B, l, n, o, C, p, q, D, e, E, f int32
	var F, r, G, H, a, s, d, t, u, v, h, i, j, w, I, J int32
	var k, K, L, N, O, P int32
	var x int64
	_ = y
	y = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	x = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 697829106384900
	A = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c
	*(*int32)(unsafe.Add(b, uint32(c))) = A
	g = Fn22911(m, 83223960)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162477
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = n
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = o
	Fn16032(m, g, o, n, l)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162478
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = p
	q = Fn16045(m, g, p)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162479
	e = Fn22911(m, 83234496)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162480
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	f = Fn4163(m, q)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 162481
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	r = 0
	if f == r {
		k = r
		goto b
	}
	G = *(*int32)(unsafe.Add(b, _consts[1]))
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	a = *(*int32)(unsafe.Add(b, uint32(G+H<<3)+16))
	s = -28
	d = -2
	t = -4
	u = -42
	v = -12
	h = -14
	i = -22
	j = -10
	w = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(s))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(t)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(u))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(v)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(h)))&(base.B2i32(uint32(a+-6901) < uint32(i))&base.B2i32(uint32(a+-6915) < uint32(j)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(s)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(j)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(w)))&(base.B2i32(uint32(a+-7377) < uint32(v))&base.B2i32(uint32(a+-7391) < uint32(t)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(j)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(i)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(u)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(i)))&(base.B2i32(uint32(a+-7797) < uint32(w))&base.B2i32(uint32(a+-7813) < uint32(h)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(h)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		k = f
		goto b
	}
	I = Fn25607(m)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = I
b:
	K = 0
	L = *(*int32)(unsafe.Add(b, _consts[9]))
	N = *(*int32)(unsafe.Add(b, _consts[10]))
	O = base.I32_div_s(e-N, int32(2048))
	*(*uint8)(unsafe.Add(b, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = k
	P = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[0])) = P
	m.G0 = c + 32
	return e
a:
	return 0
}
func Fn16272(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, c, s, d, e, j, t, f, u, g, k int32
	var l, v, h, i, w, x, y, z, A int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179223
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if q&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179224
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179226
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	j = Fn9364(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto a
	}
	f = Fn18232(m, d, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179229
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179231
	k = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if f == 0 {
		goto a
	}
	l = Fn18001(m, f, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179233
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	i = Fn17649(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	x = Fn17680(m, i, l)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return x
	}
b:
	return 0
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
}
func Fn16458(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, o, b, p, f, c, q, r, s, t, j, u, k, v, g, d int32
	var e, w, l, x, y, z, h, A, n, B, C, D, E int32
	_, _ = y, C
	i = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 541406397464578
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == i {
		goto b
	}
	c = Fn3618(m, f, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126058
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 738 {
		k = c
		goto c
	}
	j = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
c:
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126059
	if g == 0 {
		goto b
	}
	d = g
	e = l1 + 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w <= e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126060
	l = Fn2054(m, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126061
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	y = Fn3621(m, d, e, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126059
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		d = h
		e = e + 1
		goto d
	}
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126062
	n = Fn2054(m, v+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126063
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	C = Fn3621(m, d, l1, n)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17069(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, b, o, c, p, q, r, d, s, i, t, e, u, j, v int32
	var w, f, x, k, g, y, l, z, A, B int32
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 640074681155586
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+112))
	d = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149030
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149031
	e = Fn22911(m, 82841664)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149032
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = Fn17067(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn7837(m, e, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149034
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn7839(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149035
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149036
	g = Fn22911(m, 82840616)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149038
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if k < i {
		goto c
	}
	l = k
d:
	Fn7802(m, g, t, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
c:
	l = i
	goto d
}
func Fn17146(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, c, n, o, p, q, d, e, r, s, t, h, f int32
	var u, v, w, x, g, y, z, A int32
	var B, C, i float64
	_ = s
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 639413256192001
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+132))
	m.T0[p].(func(*base.Module, int32))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148876
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148878
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	B = Fn15477(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148879
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 639451910897665
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	f = Fn17144(m, l0, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148881
	if f == v {
		goto b
	}
	C = Fn15477(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = base.F64_sub(B, C)
	if base.F64_gt(i, float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148883
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	Fn17117(m, g, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 48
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
a:
	return
}
func Fn17155(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, d, s, e, t, h, u, v, f int32
	var w, i, g, x, y, j, k, z, A, B int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 639593644818435
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+112))
	d = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148918
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 82841664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148919
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = Fn17153(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn7837(m, e, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn7839(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148922
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148923
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn22911(m, 82840616)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148924
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 148926
	if i < j {
		goto c
	}
	k = i
d:
	Fn7802(m, g, y, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
c:
	k = j
	goto d
}
func Fn17177(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, d, s, e, t, h, u, v, f int32
	var w, i, g, x, y, j, k, z, A, B int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 640645911805955
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+112))
	d = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149163
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 82841664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149164
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = Fn17176(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149165
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn7837(m, e, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn7839(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149167
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149168
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn22911(m, 82840616)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149169
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 149171
	if i < j {
		goto c
	}
	k = i
d:
	Fn7802(m, g, y, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
c:
	k = j
	goto d
}
func Fn17318(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, l, b, n, o, c, h, d, p, q, r, s, i, t, j, e int32
	var k, u, v, w, f, x, y, z, A int32
	var B, C float64
	_ = u
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 203766
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == g {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203767
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203772
	k = c
e:
	u = Fn3413(m, k, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203773
	f = Fn22911(m, 82573472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203774
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203775
	Fn22925(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203768
	d = Fn3618(m, c, h+-1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203770
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-8209) {
		j = d
		goto g
	}
	i = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
g:
	B = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_lt(B, C) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203772
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = e
	goto e
a:
	return
}
func Fn17569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, b, j, c, k, l, n, d, o, f, g, p, q, r, s int32
	var t, u, v int32
	var w, x, h, y float64
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104554
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l2 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104555
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = Fn18269(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, _consts[108]))
	if l != n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104557
	if c == 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(w, float64(0)) != 0 {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_ne(x, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104558
	d = Fn22911(m, 83045880)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104559
	h = float64(2)
	y = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104560
	if l1 == 0 {
		goto a
	}
	f = d
	g = 104561
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+192))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104562
	if l1 == 0 {
		goto a
	}
	f = c
	g = 104563
	goto d
}
func Fn17605(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = b
	*(*int32)(unsafe.Add(a, _consts[110])) = b
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	*(*int32)(unsafe.Add(a, _consts[112])) = b
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	*(*int32)(unsafe.Add(a, _consts[114])) = b
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*int32)(unsafe.Add(a, _consts[116])) = b
	*(*int32)(unsafe.Add(a, _consts[117])) = b
	*(*int32)(unsafe.Add(a, _consts[118])) = b
	*(*int32)(unsafe.Add(a, _consts[119])) = b
	*(*int32)(unsafe.Add(a, _consts[120])) = b
	*(*int32)(unsafe.Add(a, _consts[121])) = b
	*(*int32)(unsafe.Add(a, _consts[122])) = b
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
	*(*int32)(unsafe.Add(a, _consts[137])) = b
	*(*int32)(unsafe.Add(a, _consts[138])) = b
	*(*int32)(unsafe.Add(a, _consts[139])) = b
	*(*int32)(unsafe.Add(a, _consts[140])) = b
	*(*int32)(unsafe.Add(a, _consts[141])) = b
	*(*int32)(unsafe.Add(a, _consts[142])) = b
	*(*int32)(unsafe.Add(a, _consts[143])) = b
	Fn25600(m, 83279600, 35)
	a = m.M
	return
}
func Fn17656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113661
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[144]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = e | 1
	Fn17657(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113662
	c = Fn22911(m, 82686584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113663
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4392(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[9]))
		o = *(*int32)(unsafe.Add(a, _consts[10]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17657(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113708
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83283440)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113709
	d = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn17656(m, c, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		*(*int32)(unsafe.Add(a, _consts[146])) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, i, e, s, j, t, u, c, k, f, v, w, l int32
	var x, y, d, n, g, z, A, o, B, C, h, D, E int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l1 == p {
		h = l0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46492
	i = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	e = Fn12308(m, l1, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		c = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46493
	j = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	t = Fn18009(m, l0, j, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46494
	k = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	f = Fn12308(m, l1, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46496
	w = 0
	l = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if c == w {
		goto c
	}
	x = Fn18009(m, c, l, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46497
	n = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	g = Fn12308(m, l1, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46499
	A = 0
	o = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if d == A {
		goto c
	}
	B = Fn18009(m, d, o, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return h
c:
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
func Fn18149(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113727
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[153]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = e | 1
	Fn18150(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113728
	c = Fn22911(m, 82674944)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113729
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4116(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[9]))
		o = *(*int32)(unsafe.Add(a, _consts[10]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18150(m *base.Module) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_, _ = d, i
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113730
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83297360)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113731
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn18149(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[154])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113732
	j = *(*int32)(unsafe.Add(a, _consts[155]))
	k = Fn15447(m, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[156])) = k
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18336(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, g, h, n, c, o, p, d, q, r, s, f, t int32
	var i, u, e, v, w, x, y, z, A, B, C, D int32
	_, _, _ = r, w, y
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 393577918103555
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91638
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91639
	d = Fn1572(m, c, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91640
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91641
	r = Fn1586(m, d, 47)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91642
	f = Fn1572(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91644
	if f == i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	e = Fn1572(m, f, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91645
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91646
	w = Fn1626(m, e, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91647
	y = Fn1586(m, e, 41)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91648
	A = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return A
	}
a:
	return 0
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
}
func Fn18377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, d, p, e, q, r, s, t, u, v, f int32
	var w, x, g, h, y, i, z, A, B, C, D, E, F, G int32
	var j int64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 393779781566468
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = Fn22911(m, 83309960)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91685
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83300824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91686
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn4163(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91687
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		f = k
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-1) < 2 {
		f = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91689
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	if l1 != 0 {
		goto c
	}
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
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 91690
	h = Fn18231(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91691
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(d-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -9223372034707292160
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return c
}
func Fn18465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o, e, p, q, r, s int32
	var t, u, v int32
	var w, f, x, y float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169557
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn18479(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169558
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169559
	if l3 == 0 {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+16))
	f = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169560
	x = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	d = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169561
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = y
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(f, base.F64_mul(base.F64_sub(base.F64_sub(base.F64_sub(l4, f), w), x), float64(0.5)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169562
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169563
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	e = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169564
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169565
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+148))
	m.T0[s].(func(*base.Module, int32, int32))(m, l2, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn18472(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var h, u, b, i, c, e, j, d, v, k, w, x, y, z, A, B int32
	var C, D, E, F, l, G int32
	var n, o, p, H, q, f, g, r, s, t float64
	h = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 829658832568322
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+24))
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = base.F64_sub(base.F64_sub(n, o), l1)
	if base.F64_lt(p, float64(0)) == 0 {
		l = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193171
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = base.F64_mul(p, float64(0.5))
	f = base.F64_add(o, q)
	g = base.F64_sub(f, H)
	j = base.F64_lt(g, float64(0))
	if j != 0 {
		goto d
	}
	r = f
e:
	d = Fn13537(m, c, r)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	k = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193174
	if d == k {
		goto a
	}
	s = base.F64_sub(n, q)
	if j != 0 {
		goto f
	}
	t = s
g:
	z = Fn13538(m, d, t)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = base.I32_div_s(l0-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = F
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = base.F64_sub(f, g)
	goto e
b:
	return
f:
	t = base.F64_sub(s, g)
	goto g
}
func Fn18818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, h, c, n, o, d, p, q, r, e, s, t, f int32
	var u, v, g, w, x int32
	var i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 735641998458882
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == j {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[158]))
	if c == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[160]))
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171281
	d = Fn22911(m, 83101624)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171282
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = float64(12)
	Fn13485(m, d, i, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = d
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return g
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	r = *(*int32)(unsafe.Add(a, _consts[159]))
	if h != r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171283
	e = Fn22911(m, 83101624)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn13485(m, e, float64(48), float64(12))
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = e
		goto c
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171285
	f = Fn22911(m, 83101624)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171286
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn13485(m, f, float64(12), float64(48))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = f
	goto c
}
func Fn19469(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, c, n, o, p, g, q, h, i, r, d, s int32
	var t, e, u, v, w, x, y, z, A, B, C int32
	_, _ = v, x
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 251612069101571
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58585
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+68))
	g = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58586
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn1583(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58587
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58588
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58589
	e = Fn1572(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58591
	v = Fn1586(m, e, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58592
	x = Fn1572(m, e, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 58593
	z = Fn1573(m, d)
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
}
func Fn19709(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, q, r, s, t, g, u, h, e, v int32
	var i, w, f, x, j, y, z, A, B, C, k, D, E int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 51466593107969
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11984
	d = Fn3618(m, c, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11987
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-1403) < 2 {
		h = d
		goto e
	}
	g = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
e:
	e = Fn19305(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11988
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11989
	i = Fn1732(m, e, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11990
	f = Fn1703(m, e, i+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11992
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	j = Fn2179(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11993
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	z = Fn4185(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = z
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return k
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
	B = Fn4184(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = B
	goto g
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 11995
	goto c
a:
	return 0
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 11994
	goto c
}
func Fn20717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, p, c, q, d, r, s, f, t int32
	var u, v, w, x, g, y, z, A, h, B, C int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77951
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == e {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 1466 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77952
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	q = *(*int32)(unsafe.Add(a, _consts[161]))
	d = Fn20718(m, q, l3, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77953
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77954
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[162]))
	f = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77956
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto c
	}
	Fn20622(m, c, d, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77957
	v = Fn8460(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = v
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return h
a:
	return 0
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77958
	x = *(*int32)(unsafe.Add(a, _consts[161]))
	g = Fn20719(m, x, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77959
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	z = Fn8458(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
	goto e
}
func Fn20728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, g, p, q, h, r, c, s, t, u, d, v int32
	var e, w, i, x, f, y, z, A, B, C, D, E int32
	var j int64
	_, _ = k, z
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 337790587895812
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, _consts[163]))
	g = Fn20715(m, o, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78649
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = *(*int32)(unsafe.Add(a, _consts[164]))
	h = Fn20715(m, q, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78650
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78651
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78652
	u = *(*int32)(unsafe.Add(a, _consts[165]))
	d = Fn1572(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78656
	if e == i {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[166]))
	f = Fn1572(m, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78658
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	z = Fn1572(m, f, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 78659
	B = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return B
	}
a:
	return 0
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
}
func Fn20902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, b, s, k, l, d, t, u, n, f, g, v, w, o, h int32
	var e, x, p, y, z, c, i, A, B, q, C, D int32
	j = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 180457
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180458
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = Fn20479(m, l1, l, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180460
	u = 0
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == u {
		goto b
	}
	g = Fn12308(m, f, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180462
	w = 0
	o = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == w {
		goto b
	}
	e = Fn12308(m, h, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180464
	if d == p {
		goto b
	}
	y = Fn12085(m, d, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
c:
	if e == 0 {
		q = c
		goto d
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180466
	if c == i {
		goto b
	}
	A = Fn12086(m, c, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = A
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return q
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
func Fn20913(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var l, n, b, o, f, p, g, h, e, q, c, r, s, i, t, u int32
	var v, w, d, x, j, y, z, A, B, C, D int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 774580171964420
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = Fn13825(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180347
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180348
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	e = Fn20479(m, l3, h, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180350
	if e == 0 {
		goto b
	}
	c = Fn12079(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180352
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Fn12062(m, base.F64_mul(base.F64_convert_i32_s(s), float64(0.5)))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180354
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+192))
	d = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180356
	if d == j {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+120))
	m.T0[A].(func(*base.Module, int32, int32))(m, d, f)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn20974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, b, n, c, o, p, q, r, s, t, d, u, e, v, w int32
	var f, x, y, z, A, g, B, C, h, D, E, F, G, H int32
	var i, j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 127075
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = Fn22911(m, 83102144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = -4503599627370497
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	j = 9218868437227405311
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 127076
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	d = Fn5514(m, l1, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	f = 2048
	x = base.I32_div_s(l0-w, f)
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(l0-z, f)
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(e)
	if l2 != 0 {
		goto b
	}
	g = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	if l3 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 127077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	B = Fn1709(m, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		h = l3
		goto e
	}
d:
	h = d
e:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
a:
	return
b:
	g = l2
	goto c
}
func Fn21263(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var p, z, c, A, f, B, C, D, g, E, F, G, a, q, d, r int32
	var s, t, i, j, k, u, v, H, l, I, J, K, n, L, N, O int32
	var P, Q int32
	var e, h, w, x, o, y float64
	p = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l2
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 705847810326530
	A = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = A
	if l2 == p {
		goto a
	}
	f = Fn3477(m, l2)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164344
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164345
	C = *(*int32)(unsafe.Add(b, uint32(f)+8))
	D = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if C < D {
		goto e
	}
	y = float64(0)
f:
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[0])) = P
	m.G0 = c + 32
	return y
a:
	Fn22909(m)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
e:
	e = float64(0)
g:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164346
	g = Fn3478(m, f)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164349
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = g
	if g == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, _consts[1]))
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	a = *(*int32)(unsafe.Add(b, uint32(F+G<<3)+16))
	q = -28
	d = -2
	r = -4
	s = -42
	t = -12
	i = -14
	j = -22
	k = -10
	u = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(q))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(r)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(s))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(t)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(i)))&(base.B2i32(uint32(a+-6901) < uint32(j))&base.B2i32(uint32(a+-6915) < uint32(k)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(q)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(k)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(u)))&(base.B2i32(uint32(a+-7377) < uint32(t))&base.B2i32(uint32(a+-7391) < uint32(r)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(k)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(j)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(s)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(j)))&(base.B2i32(uint32(a+-7797) < uint32(u))&base.B2i32(uint32(a+-7813) < uint32(i)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(i)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		l = g
		goto h
	}
	v = Fn25607(m)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if v == 0 {
		goto a
	}
	l = v
h:
	I = *(*int32)(unsafe.Add(b, _consts[1]))
	J = *(*int32)(unsafe.Add(b, uint32(l)))
	K = *(*int32)(unsafe.Add(b, uint32(I+J<<3)+152))
	n = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l, l1)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164350
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = n
	if n == 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(b, uint32(n)+8))
	if base.F64_ne(e, e) != 0 {
		x = e
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	o = h
i:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 164345
	N = *(*int32)(unsafe.Add(b, uint32(f)+8))
	O = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if N < O {
		e = o
		goto g
	}
	y = o
	goto f
d:
	o = x
	goto i
c:
	if base.F64_ge(e, h) != 0 {
		goto j
	}
	w = h
k:
	x = w
	goto d
j:
	w = e
	goto k
}
func Fn21287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, f, n, o, c, p, q, g, d, r, s, t, u, v int32
	var h, w, x, i, y, z, A, B, C, j, k, D int32
	var E float64
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124505
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if l1 == e {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = *(*int32)(unsafe.Add(a, _consts[168]))
	if n == o {
		j = e
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124506
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn21244(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124507
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124508
	d = Fn17681(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+132))
	E = m.T0[u].(func(*base.Module, int32) float64)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124511
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	w = *(*int32)(unsafe.Add(a, _consts[170]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	i = Fn18016(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124512
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Fn7831(m, h, base.B2i32(x != w), base.F64_gt(E, float64(0)), i, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = A
	k = C
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return j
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
func Fn21384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, e, n, o, f, p, d, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C, D, E int32
	_, _, _ = i, v, y
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 28155
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28157
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn21338(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1721(m, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28159
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn21332(m, b, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	d = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = *(*int32)(unsafe.Add(a, _consts[171]))
	if q != r {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28160
	u = *(*int32)(unsafe.Add(a, _consts[172]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28161
	g = Fn21385(m, b, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	y = Fn1723(m, c, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28159
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn21332(m, b, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 28163
	B = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return B
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21458(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, f, B, u, C, b, D, g, E, F, h, G, H int32
	var v, I, w, i, x, j, y, k, l, J float32
	var c, K, n, o, L, N, O, P, d, Q, p, q, R, S, T, U float64
	var e, r float64
	var s, t int64
	_ = z
	z = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 817740298321920
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	u = Fn22907(m, 82492296, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		return 0
	}
	b = (u + 15) & -4
	v = *(*float32)(unsafe.Add(a, uint32(l0)+112))
	I = *(*float32)(unsafe.Add(a, uint32(l0)+136))
	c = base.F64_promote_f32(I)
	D = m.G0
	g = D - 16
	m.G0 = g
	s = int64(uint64(base.I64_reinterpret_f64(c))>>32) & 2147483647
	if 1072243195 < uint64(s) {
		if 2146435071 < uint64(s) {
			d = base.F64_sub(c, c)
		} else {
			E = Fn25643(m, c, g)
			a = m.M
			n = *(*float64)(unsafe.Add(a, uint32(g)+8))
			o = *(*float64)(unsafe.Add(a, uint32(g)))
			switch E & 3 {
			default:
				L = Fn25647(m, o, n, 1)
				a = m.M
				d = L
			case 1:
				N = Fn25648(m, o, n)
				a = m.M
				d = N
			case 2:
				O = Fn25647(m, o, n, 1)
				a = m.M
				d = base.F64_neg(O)
			case 3:
				P = Fn25648(m, o, n)
				a = m.M
				d = base.F64_neg(P)
			}
		}
	} else {
		if uint64(s) < 1045430272 {
			d = c
		} else {
			K = Fn25647(m, c, float64(0), 0)
			a = m.M
			d = K
		}
	}
	m.G0 = g + 16
	w = base.F32_demote_f64(d)
	i = base.F32_mul(v, w)
	*(*float32)(unsafe.Add(a, uint32(b)+4)) = i
	F = m.G0
	h = F - 16
	m.G0 = h
	t = int64(uint64(base.I64_reinterpret_f64(c))>>32) & 2147483647
	if 1072243195 < uint64(t) {
		if 2146435071 < uint64(t) {
			e = base.F64_sub(c, c)
		} else {
			G = Fn25643(m, c, h)
			a = m.M
			p = *(*float64)(unsafe.Add(a, uint32(h)+8))
			q = *(*float64)(unsafe.Add(a, uint32(h)))
			switch G & 3 {
			default:
				R = Fn25648(m, q, p)
				a = m.M
				e = R
			case 1:
				S = Fn25647(m, q, p, 1)
				a = m.M
				e = base.F64_neg(S)
			case 2:
				T = Fn25648(m, q, p)
				a = m.M
				e = base.F64_neg(T)
			case 3:
				U = Fn25647(m, q, p, 1)
				a = m.M
				e = U
			}
		}
	} else {
		if uint64(t) < 1044816030 {
			e = float64(1)
		} else {
			Q = Fn25648(m, c, float64(0))
			a = m.M
			e = Q
		}
	}
	m.G0 = h + 16
	x = base.F32_demote_f64(e)
	j = base.F32_mul(v, x)
	*(*float32)(unsafe.Add(a, uint32(b))) = j
	y = *(*float32)(unsafe.Add(a, uint32(l0)+116))
	k = base.F32_mul(y, x)
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = k
	l = base.F32_mul(w, base.F32_neg(y))
	*(*float32)(unsafe.Add(a, uint32(b)+8)) = l
	J = *(*float32)(unsafe.Add(a, uint32(l0)+136))
	r = base.F64_promote_f32(J)
	if base.F64_lt(r, float64(1.5707963267948966)) != 0 {
		*(*float32)(unsafe.Add(a, uint32(b)+24)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*float32)(unsafe.Add(a, uint32(b)+16)) = l
		*(*float32)(unsafe.Add(a, uint32(b)+28)) = base.F32_add(i, k)
	} else {
		if base.F64_lt(r, float64(3.141592653589793)) != 0 {
			*(*float32)(unsafe.Add(a, uint32(b)+28)) = i
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
			*(*float32)(unsafe.Add(a, uint32(b)+20)) = k
			*(*float32)(unsafe.Add(a, uint32(b)+16)) = base.F32_add(j, l)
		} else {
			if base.F64_lt(r, float64(4.71238898038469)) == 0 {
				*(*float32)(unsafe.Add(a, uint32(b)+28)) = k
				*(*float32)(unsafe.Add(a, uint32(b)+20)) = i
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
				*(*float32)(unsafe.Add(a, uint32(b)+24)) = base.F32_add(j, l)
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
				*(*float32)(unsafe.Add(a, uint32(b)+24)) = l
				*(*float32)(unsafe.Add(a, uint32(b)+16)) = j
				*(*float32)(unsafe.Add(a, uint32(b)+20)) = base.F32_add(i, k)
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = f + 16
	return u
}
func Fn21566(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, e, p, q, f, g, r, h, s, c, t int32
	var u, v, d, w, x, y, z, A, B, i, C, D int32
	_, _ = j, x
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93865
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	if n&1 != 0 {
		goto b
	}
	Fn21711(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93866
	e = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	p = Fn21567(m, l0, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93867
	f = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn21567(m, l0, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93868
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn1583(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93869
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93870
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93871
	v = *(*int32)(unsafe.Add(a, _consts[176]))
	d = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93873
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	x = Fn1572(m, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93874
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = z
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return i
a:
	return 0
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
c:
	B = *(*int32)(unsafe.Add(a, _consts[175]))
	i = B
	goto e
}
func Fn21823(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, c, l, n, o, p, q, e, r, f, s int32
	var t, u, v, g, w, x, y, z, A int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 170567
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = Fn22907(m, 82491528, 8192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170568
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 82575016)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170569
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1658(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170570
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170571
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+132))
	e = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e < 1 {
		goto c
	}
	f = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170572
	Fn1662(m, c, d, 0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+132))
	g = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < g {
		f = g
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 170573
	if c != 0 {
		goto e
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170574
	y = Fn1663(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return y
}
func Fn21890(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, w, b, k, l, n, x, y, o, g, p, d, e, c, z, A int32
	var B, C, D, E, f, F, q, r, G, H, I, s, t, h, u, v int32
	var J, i, K int32
	var L int64
	j = 0
	w = m.G0
	b = w - 208
	m.G0 = b
	k = -1
	l = j
	n = j
d:
	if k == 1 {
		d = l
		e = n
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	g = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	p = b + 12
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = x
	e = b + 188
e:
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 203491
	c = Fn1574(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 203492
	if c != 0 {
		goto h
	}
	f = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	r = f
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 208
	return r
j:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto j
a:
	I = int32(m.ExcTag)
	L = int64(m.ExcVals[0])
	m.ExcPending = 0
	if I == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return 0
n:
	Fn95(m, q, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
g:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(F)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if d != 1 {
		goto n
	}
	r = 0
	goto i
h:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967149 < uint32(C+-8199) {
		f = c
		goto b
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto b
l:
	s = int32(L)
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	u = b + 12
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v == 0 {
		goto c
	}
	if u == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J == u {
		goto o
	}
	i = 0
p:
	if i != 0 {
		goto q
	}
	Fn95(m, h, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k = i
	l = t
	n = e
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = v
	goto p
}
func Fn21916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, f, i, q, c, r, j, g, s, d, t, u int32
	var v, w, x, h, y, z, k, A, B int32
	var e float32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207114
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	i = Fn21917(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = Fn22616(m, l1, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207118
	if c == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207119
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207121
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+100))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = w
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return k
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207122
	h = Fn22911(m, 83490600)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207123
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	e = float32(0)
	Fn22245(m, h, e, e, e, e)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		k = h
		goto d
	}
b:
	return 0
}
func Fn21966(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, h, r, s, t, d, c, i, f, u, j, v, w int32
	var e, k, l, x, g, y, n, z, A, B int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 212105
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = *(*int32)(unsafe.Add(a, _consts[177]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = h | 1
	Fn21965(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212106
	s = Fn22907(m, 82491528, 65536)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	c = 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c != i {
		e = d
		k = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212107
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = Fn22907(m, 82491528, c<<1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	j = 0
	Fn1608(m, d, j, f, j, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = f
	k = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212110
	if l0 == 0 {
		goto e
	}
	l = Fn1650(m, l0, e, c, k-c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if -1 < l {
		d = e
		c = l + c
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 212111
	g = Fn22907(m, 82491528, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	n = 0
	Fn1608(m, e, n, g, n, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return g
	}
a:
	return 0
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
}
func Fn22165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, f, i, q, c, r, j, g, s, d, t, u int32
	var v, w, x, h, y, z, k, A, B int32
	var e float32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207128
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207130
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	i = Fn21917(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207131
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = Fn22616(m, l1, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207132
	if c == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207133
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207135
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+100))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = w
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return k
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207136
	h = Fn22911(m, 83490600)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207137
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	e = float32(0)
	Fn22245(m, h, e, e, e, e)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		k = h
		goto d
	}
b:
	return 0
}
func Fn22351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, h int32
	var t, i, u, v, w, x int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197460
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, _consts[178]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197461
	c = Fn22911(m, 83492448)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197462
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197464
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197465
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197466
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	s = *(*int32)(unsafe.Add(a, _consts[179]))
	h = Fn22523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197467
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = 0
	Fn22270(m, c, g, i, h, 1, float32(0), i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
func Fn22352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, h int32
	var t, i, u, v, w, x int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197468
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, _consts[178]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197469
	c = Fn22911(m, 83492448)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197470
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197471
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197472
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197473
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197474
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	s = *(*int32)(unsafe.Add(a, _consts[180]))
	h = Fn22523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197475
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = 1
	Fn22270(m, c, g, 0, h, i, float32(0), i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
func Fn22353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, h int32
	var t, i, u, v, w, x int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197476
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, _consts[178]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197477
	c = Fn22911(m, 83492448)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197478
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197479
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197480
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197481
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197482
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	s = *(*int32)(unsafe.Add(a, _consts[181]))
	h = Fn22523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = 0
	Fn22270(m, c, g, i, h, 1, float32(0), i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
func Fn22354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, h int32
	var t, i, u, v, w, x int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197484
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, _consts[178]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197485
	c = Fn22911(m, 83492448)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197486
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197487
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197488
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197489
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197490
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	s = *(*int32)(unsafe.Add(a, _consts[182]))
	h = Fn22523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197491
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = 1
	Fn22270(m, c, g, 0, h, i, float32(0), i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
func Fn22355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, h int32
	var t, i, u, v, w, x int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197492
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, _consts[178]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197493
	c = Fn22911(m, 83492448)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197494
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197495
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197497
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197498
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	s = *(*int32)(unsafe.Add(a, _consts[183]))
	h = Fn22523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197499
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = 0
	Fn22270(m, c, g, i, h, 1, float32(0), i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
func Fn22356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, h int32
	var t, i, u, v, w, x int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197500
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, _consts[178]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197501
	c = Fn22911(m, 83492448)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197502
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197503
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197504
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197505
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197506
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	s = *(*int32)(unsafe.Add(a, _consts[184]))
	h = Fn22523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197507
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = 1
	Fn22270(m, c, g, 0, h, i, float32(0), i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
func Fn22741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, h, c, q, d, r, s, t, u, k, v, l int32
	var w, x, i, e, y, z, A, B, C, D, j, E, F, f, G int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 863408685580289
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == n {
		goto b
	}
	h = g
	c = 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201029
	d = Fn3618(m, h, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1) < 2 {
		l = d
		goto f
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
	l = k
f:
	w = Fn1714(m, l, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201034
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	e = Fn3618(m, i, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201035
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto h
	}
	f = 0
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
e:
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	f = F
	goto c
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
i:
	goto b
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201028
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j != 0 {
		h = j
		c = c + 1
		goto d
	}
	goto i
h:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-1) < 2 {
		f = e
		goto c
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
	goto c
}
func Fn22878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, j, b, k, d, l, h, n, c, o, p, q, e, r, s, t int32
	var i, u, f, v, w, x, y, z, A int32
	_ = s
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 858813070573570
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = Fn2170(m, d, l1, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if -1 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199959
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199960
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199961
	q = *(*int32)(unsafe.Add(a, _consts[185]))
	e = Fn1572(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = Fn1572(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199964
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199965
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	f = Fn22782(m, l0, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199967
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	Fn22925(m, f)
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
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199968
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199969
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	x = Fn1709(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x + h
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
}
func Fn22887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, g, e, p, q, f, d, r, s, t, u int32
	var v, c, w, x, y, z, h, A, B int32
	var i int64
	_ = x
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == j {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if o != 0 {
		goto d
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208420
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto c
	}
	Fn22292(m, e, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208421
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208422
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return h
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208423
	c = Fn22911(m, 83490600)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208424
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = i
	h = c
	goto f
d:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(q)
	goto e
a:
	return 0
}
func Fn23170(m *base.Module) {
	a := m.M
	var V, W, i, k, z, A, B, C, D, j, l, n, X, o, p, q int32
	var Y, Z, aa, E, ab, ac, F, G, r, ad, b, d, ae, af, ag, s int32
	var ah, ai, aj, f, ak, H, I, J, K, t, g, L, N, u, v, w int32
	var O, al, am, an, P, ao, ap, Q, R, x, aq, c, e, ar, as, at int32
	var y, au, av, aw, h, ax, S, T int32
	var U, ay int64
	_, _ = Z, am
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int64)(unsafe.Add(a, _consts[186]))
	i = W + base.I32_wrap_i64(U)
	ay = base.I64_div_s(U, int64(2048))
	k = base.I32_wrap_i64(ay)
	z = 1
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = k + -2
	if B < z {
		g = V
		L = A
	} else {
		C = 0
		D = C
		j = A
		l = -1
		n = C
		for {
			X = *(*int32)(unsafe.Add(a, uint32(j)))
			if X&134744072 == 0 {
			} else {
				o = 0
				p = n
				q = l
				for {
					Y = int32(*(*uint8)(unsafe.Add(a, uint32(j+o))))
					if Y&8 == 0 {
					} else {
						Z = 0
						aa = *(*int32)(unsafe.Add(a, _consts[10]))
						E = aa + q
						ab = *(*int32)(unsafe.Add(a, _consts[187]))
						ac = int32(*(*int16)(unsafe.Add(a, uint32(ab+p))))
						F = E + ac
						G = E + 2049
						if uint32(i) < uint32(G) {
							r = i
						} else {
							r = G
						}
						if uint32(r) <= uint32(F) {
						} else {
							ad = *(*int32)(unsafe.Add(a, _consts[10]))
							b = F
							d = ad
							for {
								if uint32(b) < uint32(d) {
									f = d
								} else {
									ae = *(*int32)(unsafe.Add(a, _consts[186]))
									if uint32(d+ae) <= uint32(b) {
										f = d
									} else {
										af = *(*int32)(unsafe.Add(a, uint32(b)))
										if -1 < af {
											f = d
										} else {
											ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
											s = ag << 1
											if s == 0 {
												f = d
											} else {
												ah = *(*int32)(unsafe.Add(a, uint32(s)))
												*(*int32)(unsafe.Add(a, uint32(b))) = ah | -2147483648
												ai = *(*int32)(unsafe.Add(a, uint32(s)+4))
												*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
												aj = *(*int32)(unsafe.Add(a, _consts[10]))
												f = aj
											}
										}
									}
								}
								ak = Fn23156(m, b)
								a = m.M
								H = b + ak
								if uint32(H) < uint32(r) {
									b = H
									d = f
									continue
								}
								break
								break
							}
						}
					}
					I = o + 1
					if I != 4 {
						o = I
						p = p + 2
						q = q + 2048
						continue
					}
					break
					break
				}
			}
			J = 4
			K = j + J
			t = D + J
			if t < B {
				D = t
				j = K
				l = l + 8192
				n = n + 8
				continue
			}
			break
			break
		}
		g = t
		L = K
	}
	if k+z <= g {
	} else {
		N = 1
		u = L
		v = g << (uint(N) % 32)
		w = g<<11 + -1
		O = k - g + N
		for {
			al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
			if al&8 == 0 {
			} else {
				am = 0
				an = *(*int32)(unsafe.Add(a, _consts[10]))
				P = an + w
				ao = *(*int32)(unsafe.Add(a, _consts[187]))
				ap = int32(*(*int16)(unsafe.Add(a, uint32(ao+v))))
				Q = P + ap
				R = P + 2049
				if uint32(i) < uint32(R) {
					x = i
				} else {
					x = R
				}
				if uint32(x) <= uint32(Q) {
				} else {
					aq = *(*int32)(unsafe.Add(a, _consts[10]))
					c = Q
					e = aq
					for {
						if uint32(c) < uint32(e) {
							h = e
						} else {
							ar = *(*int32)(unsafe.Add(a, _consts[186]))
							if uint32(e+ar) <= uint32(c) {
								h = e
							} else {
								as = *(*int32)(unsafe.Add(a, uint32(c)))
								if -1 < as {
									h = e
								} else {
									at = *(*int32)(unsafe.Add(a, uint32(c)+4))
									y = at << 1
									if y == 0 {
										h = e
									} else {
										au = *(*int32)(unsafe.Add(a, uint32(y)))
										*(*int32)(unsafe.Add(a, uint32(c))) = au | -2147483648
										av = *(*int32)(unsafe.Add(a, uint32(y)+4))
										*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
										aw = *(*int32)(unsafe.Add(a, _consts[10]))
										h = aw
									}
								}
							}
						}
						ax = Fn23156(m, c)
						a = m.M
						S = c + ax
						if uint32(S) < uint32(x) {
							c = S
							e = h
							continue
						}
						break
						break
					}
				}
			}
			T = O + -1
			if T != 0 {
				u = u + 1
				v = v + 2
				w = w + 2048
				O = T
				continue
			}
			break
			break
		}
	}
	return
}
func Fn23649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, o, p, c, q, r, f, g, s, t int32
	var u, v, w, d, x, y, h, z, A, B int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36665
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, _consts[188]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = e | 1
	Fn23481(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36666
	n = *(*int32)(unsafe.Add(a, _consts[189]))
	Fn23484(m, n, l2, 0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36667
	if l2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36668
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = Fn22911(m, 83686488)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36669
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r <= 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36670
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn23496(m, l1, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = c
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return h
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36672
	d = Fn22911(m, 83686488)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36673
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn24412(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = d
	goto f
}
func Fn23880(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, e, d, p, q, r, f, g int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _ = h, t, v
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 35453
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35454
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35456
	n = Fn1709(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 1 {
		goto d
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35457
	d = Fn24221(m, l0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35458
	q = Fn24222(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q + e
	if d < 128 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35459
	g = Fn23765(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35460
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = Fn1723(m, c, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35456
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	x = Fn1709(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f < x {
		e = f
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35462
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return z
	}
a:
	return 0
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35461
	v = Fn1586(m, c, d&65535)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, g, o, p, q, d, r, s, t, h, u int32
	var c, e, v, f, w, x, y, z, A, B, C int32
	_ = y
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39880
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if l&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39881
	g = 0
	o = *(*int32)(unsafe.Add(a, _consts[191]))
	Fn24093(m, l2, g, g, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39882
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39883
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q <= 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39885
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-2531) {
		c = d
		goto e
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
	c = h
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if v == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39889
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	Fn4080(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 1
f:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	A = *(*int32)(unsafe.Add(a, _consts[192]))
	m.G0 = b + 32
	return A
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
}
func Fn24225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, e, p, q, r, s, f, g, t int32
	var u, v, w, d, x, y, z, A, h, B, C int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40197
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if l&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40198
	if l2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40199
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	if e == 0 {
		goto c
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-2475) {
		f = p
		goto e
	}
c:
	f = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40200
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	g = Fn24226(m, l2, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40202
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	d = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40203
	Fn24091(m, l1, l2, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f != 0 {
		h = d
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40204
	z = Fn24227(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return h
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
func Fn24304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, s, g, h, t, i, e, j int32
	var u, v, c, f, w, x, y, z int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39330
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if o&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39331
	q = *(*int32)(unsafe.Add(a, _consts[193]))
	Fn24093(m, l2, 0, 2, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39332
	d = Fn24092(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39333
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39334
	if l2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1 < h {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[192]))
	c = t
	f = -1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39338
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn24099(m, g, c, f, 0)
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39335
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	i = (l2 + 15) & -4
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h == 2 {
		c = e
		f = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39336
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39337
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	u = Fn24179(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = e
	f = u
	goto c
}
func Fn24310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, s, g, h, t, i, e, j int32
	var u, v, c, f, w, x, y, z int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39358
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if o&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39359
	q = *(*int32)(unsafe.Add(a, _consts[194]))
	Fn24093(m, l2, 0, 2, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39360
	d = Fn24092(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39361
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39362
	if l2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1 < h {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[192]))
	c = t
	f = -1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = Fn24099(m, g, c, f, 1)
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39363
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	i = (l2 + 15) & -4
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h == 2 {
		c = e
		f = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39365
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	u = Fn24179(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = e
	f = u
	goto c
}
func Fn24545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, f, l, c, n, o, p, q, d, r, s int32
	var t, u, v, w, e, x, y int32
	var z, A, B int64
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = j + k<<3
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 4294967293 < uint32(l+-2657) {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35170
	c = Fn24168(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35171
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35172
	if l0 == 0 {
		goto b
	}
	z = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35173
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	Fn23673(m, l0, z)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35174
	A = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	Fn23942(m, A<<7|40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35175
	B = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	Fn23669(m, l0, B<<7|40)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35176
	d = Fn22911(m, 83698008)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35177
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn24445(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35178
	Fn24451(m, d, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return e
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35179
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 4294967293 < uint32(u+-2657) {
		e = l1
		goto c
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		e = v
		goto c
	}
a:
	return 0
}
func Fn24565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, b, n, f, i, d, o, p, q, r, s, t, c, e, g int32
	var j, u, v, k, w, x, y, z, A, B int32
	_ = x
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40055
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40056
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f <= 0 {
		goto d
	}
	i = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40057
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto e
	}
	c = 0
	e = f
c:
	if e < 2 {
		goto f
	}
	g = i + 4
	j = e + -1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40058
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u != c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40059
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40060
	Fn24453(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
h:
	k = j + -1
	if k != 0 {
		g = g + 4
		j = k
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40061
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn24549(m, l1, c, l2, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	z = *(*int32)(unsafe.Add(a, _consts[192]))
	m.G0 = b + 32
	return z
d:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-2657) {
		c = d
		e = f
		goto c
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		c = r
		e = t
		goto c
	}
a:
	return 0
}
func Fn24610(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, o, c, p, q, r, s, t, u, d int32
	var f, v, w, x, y, z, g, A, B, C, D, h, E, F int32
	_ = y
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30171
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, _consts[195]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = e | 1
	Fn24220(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30172
	n = Fn24287(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		h = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30173
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30174
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30176
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	q = Fn1709(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn1571(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30177
	t = Fn1709(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 1 {
		goto e
	}
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30178
	f = Fn24221(m, l0, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30179
	w = Fn24222(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30180
	y = Fn2224(m, c, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30177
	g = w + d
	A = Fn1709(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g < A {
		d = g
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30181
	C = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return h
a:
	return 0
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
func Fn25232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var e, l, i, G, n, o, p, d, q, f, r, s, t, u, v, g int32
	var w, j, x, b, a, y, h, k, z, A, B, C, D, E, F int32
	if l3 != 255 {
		if l1 < 1 {
		} else {
			v = 255 - l3
			g = l0
			w = l1
			j = l2
			for {
				x = *(*int32)(unsafe.Add(c, uint32(j)))
				b = 8
				a = 16711935
				y = int32(uint32(x)>>(uint(b)%32)) & a * l3
				h = 8388736
				k = *(*int32)(unsafe.Add(c, uint32(g)))
				z = -1
				A = int32(uint32(k^z) >> 24)
				B = int32(uint32(y+int32(uint32(y)>>(uint(b)%32))&a+h)>>(uint(b)%32))&a*A + int32(uint32(k)>>(uint(b)%32))&a*v
				C = x & a * l3
				D = int32(uint32(C+int32(uint32(C)>>(uint(b)%32))&a+h)>>(uint(b)%32))&a*A + k&a*v
				*(*int32)(unsafe.Add(c, uint32(g))) = (B+int32(uint32(B)>>(uint(b)%32))&a+h)&-16711936 | int32(uint32(D+int32(uint32(D)>>(uint(b)%32))&a+h)>>(uint(b)%32))&a
				E = 4
				F = w + z
				if F != 0 {
					g = g + E
					w = F
					j = j + E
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
			l = l1
			i = l2
			for {
				G = *(*int32)(unsafe.Add(c, uint32(e)))
				n = -1
				o = int32(uint32(G^n) >> 24)
				p = *(*int32)(unsafe.Add(c, uint32(i)))
				d = 16711935
				q = o * (p & d)
				f = 8
				r = 8388736
				s = int32(uint32(p)>>(uint(f)%32)) & d * o
				*(*int32)(unsafe.Add(c, uint32(e))) = int32(uint32(q+int32(uint32(q)>>(uint(f)%32))&d+r)>>(uint(f)%32))&d | (s+int32(uint32(s)>>(uint(f)%32))&d+r)&-16711936
				t = 4
				u = l + n
				if u != 0 {
					e = e + t
					l = u
					i = i + t
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, n, o, p, g, f, q, r, s, t, b, h, d, i, u int32
	var c, e, v, w, x, y, j, z, A, B int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[196])))
	if k != 0 {
		l = 0
		*(*int32)(unsafe.Add(a, _consts[200])) = 68805772
		return l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[197])))
	if 15 < n {
		goto e
	}
	Fn25470(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[198])))
	if p != 0 {
		goto f
	}
	g = 0
	base.MemoryFill(m, l1, g, int32(128))
	f = Fn25476(m, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if uint32(f) < 16 {
		goto g
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[200])) = 68805772
	return r
a:
	return 0
b:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[200])) = 68805772
	return B
h:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	j = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[199])))
	A = int32(int64(y) + int64(j<<(uint(z)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(A)
	return j
c:
	return 1
f:
	w = Fn25479(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	goto c
g:
	if f == 0 {
		b = g
		goto i
	}
	s = Fn25478(m, l0, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = s
i:
	h = l0 + l3*72
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	if d^b < 0 {
		goto j
	}
	if d&b < 0 {
		goto k
	}
	i = base.B2i32(b^2147483647 < d)
l:
	if i == 1 {
		u = 0
		*(*int32)(unsafe.Add(a, _consts[200])) = 68805801
		return u
	}
j:
	c = d + b
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201]))) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[199])))
	if -1 < int32(int64(int32(1)<<(uint(e)%32))^int64(c)) {
		goto m
	}
	if e != 31 {
		goto n
	}
	if 1 <= c {
		goto b
	}
d:
	v = c << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(v)
	goto c
k:
	i = base.B2i32(d < -2147483648-b)
	goto l
n:
	if c < 0-int32(base.Ui32(int32(32768))>>(uint(e)%32)) {
		goto b
	}
	goto d
m:
	if c <= int32(base.Ui32(int32(32767))>>(uint(e)%32)) {
		goto d
	}
	goto b
	goto b
}
func Fn25612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, l, n, o, A, p, q, r, h, i, s, t, u int32
	var c, v, w, j, d, x, y, B, k, z int32
	if l3 != 0 {
		goto d
	}
	b = 98526572
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != 0 {
		goto f
	}
	if e != 0 {
		goto a
	}
	return 0
d:
	b = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	return -2
b:
	return k
a:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[202])) = 25
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	k = -1
	goto b
f:
	if l2 == 0 {
		k = -2
		goto b
	}
	if e == 0 {
		goto g
	}
	h = l1
	i = e
	s = l2
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(uint32(t) >> 3)
	if 7 < uint32(u+-16|(i>>26+u)) {
		goto a
	}
	c = s + -1
	v = i
	w = t
	j = h + 1
i:
	d = w&255 + -128 | v<<6
	if d < 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if l0 == x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
k:
	return l2 - c
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(f)
	if g < 0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
m:
	return base.B2i32(g != 0)
l:
	l = *(*int32)(unsafe.Add(a, _consts[203]))
	if l != 0 {
		o = l
		goto n
	}
	n = 89449904
	*(*int32)(unsafe.Add(a, _consts[203])) = n
	o = n
n:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A != 0 {
		goto o
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g & 57343
	return 1
o:
	p = f + -194
	if 50 < uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[204])))
	r = l2 + -1
	if r == 0 {
		z = q
		goto c
	}
	h = l1 + 1
	i = q
	s = r
	goto h
j:
	if c == 0 {
		z = d
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if y < -64 {
		c = c + -1
		v = d
		w = y
		j = j + 1
		goto i
	}
	goto a
	goto a
}
func Fn25638(m *base.Module, l0 float32, l1 int32) int32 {
	a := m.M
	var q, b, i, e, g, j, k, l, c int32
	var f, d, h, n, o, p float64
	q = m.G0
	b = q - 16
	m.G0 = b
	i = base.I32_reinterpret_f32(l0)
	e = i & 2147483647
	if 1305022426 < uint32(e) {
		if 2139095039 < uint32(e) {
			*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_promote_f32(base.F32_sub(l0, l0))
			c = 0
		} else {
			j = 23
			k = int32(uint32(e)>>(uint(j)%32)) + -150
			*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_promote_f32(base.F32_reinterpret_i32(e - k<<(uint(j)%32)))
			l = Fn25639(m, b, b+8, k, 1, 0)
			a = m.M
			p = *(*float64)(unsafe.Add(a, uint32(b)+8))
			if -1 < i {
				*(*float64)(unsafe.Add(a, uint32(l1))) = p
				c = l
			} else {
				*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(p)
				c = 0 - l
			}
		}
	} else {
		f = base.F64_promote_f32(l0)
		d = base.F64_add(base.F64_add(base.F64_mul(f, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
		h = base.F64_add(base.F64_add(f, base.F64_mul(d, float64(-1.5707963109016418))), base.F64_mul(d, float64(-1.5893254773528196e-08)))
		*(*float64)(unsafe.Add(a, uint32(l1))) = h
		g = base.I32_trunc_sat_f64_s(d)
		if base.F64_lt(h, float64(-0.7853981852531433)) == 0 {
			if base.F64_gt(h, float64(0.7853981852531433)) == 0 {
				c = g
			} else {
				o = base.F64_add(d, float64(1))
				*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_add(f, base.F64_mul(o, float64(-1.5707963109016418))), base.F64_mul(o, float64(-1.5893254773528196e-08)))
				c = g + 1
			}
		} else {
			n = base.F64_add(d, float64(-1))
			*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_add(f, base.F64_mul(n, float64(-1.5707963109016418))), base.F64_mul(n, float64(-1.5893254773528196e-08)))
			c = g + -1
		}
	}
	m.G0 = b + 16
	return c
}
func Fn25644(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	f := m.M
	var a, r, s, t, g, h, b, c, e, i, u, d, v, j, w, k float64
	var x, y, l, n, o float64
	var p, q, z int32
	a = base.F64_add(base.F64_add(base.F64_mul(l1, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	p = base.I32_trunc_sat_f64_s(a)
	r = base.F64_add(l1, base.F64_mul(a, float64(-1.5707963267341256)))
	s = base.F64_mul(a, float64(6.077100506506192e-11))
	t = base.F64_sub(r, s)
	if base.F64_lt(t, float64(-0.7853981633974483)) == 0 {
		if base.F64_gt(t, float64(0.7853981633974483)) == 0 {
			b = a
			q = p
			c = r
			e = s
		} else {
			h = base.F64_add(a, float64(1))
			b = h
			q = p + 1
			c = base.F64_add(l1, base.F64_mul(h, float64(-1.5707963267341256)))
			e = base.F64_mul(h, float64(6.077100506506192e-11))
		}
	} else {
		g = base.F64_add(a, float64(-1))
		b = g
		q = p + -1
		c = base.F64_add(l1, base.F64_mul(g, float64(-1.5707963267341256)))
		e = base.F64_mul(g, float64(6.077100506506192e-11))
	}
	i = base.F64_sub(c, e)
	*(*float64)(unsafe.Add(f, uint32(l2))) = i
	z = int32(uint32(l0) >> 20)
	if z-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>52))&2047 <= 16 {
		l = i
		n = c
		o = e
	} else {
		u = base.F64_mul(b, float64(6.077100506303966e-11))
		d = base.F64_sub(c, u)
		v = base.F64_sub(base.F64_mul(b, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(c, d), u))
		j = base.F64_sub(d, v)
		*(*float64)(unsafe.Add(f, uint32(l2))) = j
		if 50 <= z-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>52))&2047 {
			w = base.F64_mul(b, float64(2.0222662487111665e-21))
			k = base.F64_sub(d, w)
			x = base.F64_sub(base.F64_mul(b, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(d, k), w))
			y = base.F64_sub(k, x)
			*(*float64)(unsafe.Add(f, uint32(l2))) = y
			l = y
			n = k
			o = x
		} else {
			l = j
			n = d
			o = v
		}
	}
	*(*float64)(unsafe.Add(f, uint32(l2)+8)) = base.F64_sub(base.F64_sub(n, l), o)
	return q
}
