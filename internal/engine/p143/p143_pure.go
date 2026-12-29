package p143

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p142"
	"math"
	"unsafe"
)

func Fn130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, g, c, h, i, j, k, d, e, l, n, o, r, s int32
	var f, t, u int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174363
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if l0 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = l1 << 1
	if c < 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h <= c {
		goto a
	}
	i = (l0 + 13) & -2
	j = 1
	k = int32(*(*int16)(unsafe.Add(a, uint32(i+c<<(uint(j)%32)))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174365
	d = l2 << (uint(j) % 32)
	if d < 0 {
		goto a
	}
	if uint32(h) <= uint32(d) {
		goto a
	}
	e = 1
	l = int32(*(*int16)(unsafe.Add(a, uint32(i+d<<(uint(e)%32)))))
	if k < l {
		f = e
		goto c
	}
	if k != l {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174366
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174367
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	if l1 < 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n <= l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174368
	if l2 < 0 {
		goto a
	}
	if uint32(n) <= uint32(l2) {
		goto a
	}
	o = l3 + 12
	r = int32(*(*int8)(unsafe.Add(a, uint32(o+l1))))
	s = int32(*(*int8)(unsafe.Add(a, uint32(o+l2))))
	if r <= s {
		f = e
		goto c
	}
e:
	f = 0
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return f
a:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, n, o, c, p, q, r, s, t, u int32
	var d, v, h, w, x, y, z, A, e, B int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111196
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = g | 1
	Fn503(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111197
	n = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111198
	c = Fn22911(m, 82557560)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111199
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1401(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111200
	d = Fn24989(m, l0, l1, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111201
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = 0
	if d == h {
		e = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 5426 {
		e = d
		goto b
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return e
a:
	return 0
}
func Fn515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, g, h, n, o, p, d, q, e, r, c, s, i int32
	var t, u, v, w, x, f, y, z int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111297
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h&g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = h | 1
	Fn503(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111298
	o = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111299
	d = Fn510(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111300
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111301
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111303
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = Fn3618(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111304
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	if c == i {
		f = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 5120 {
		f = c
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return f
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
func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, f, r, e, s, d, t, g, u, h, c int32
	var v, w, x, y, z, i, A, B, C, D, j, E, k, F int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 119528
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if p&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	if l2 == 0 {
		k = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119529
	f = Fn593(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119530
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	e = Fn594(m, l0, f, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119531
	d = Fn22911(m, 82562624)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119532
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = 0
	u = m.G0
	h = 32
	c = u - h
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 518170624393216
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 16
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 518174919360512
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	Fn24775(m, d)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(d-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = c + h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119533
	i = Fn24749(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1545(m, d, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119535
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn24988(m, l0, f, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = d
e:
	E = *(*int32)(unsafe.Add(a, uint32(j)+28))
	k = E
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return k
a:
	return 0
d:
	D = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D + 1
	j = e
	goto e
}
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, d, k, l, n, o, p, q, r, s int32
	var t, u, e, v, w, x, y, z int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 115057
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115058
	if l2 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = base.I32_div_s(l2-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115059
	if l0 == d {
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115060
	t = Fn457(m, l0, l2, l3)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		e = 0
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = base.I32_div_s(l2-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l2)+40)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return t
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
func Fn809(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, c, d, e, f, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _ = t, w
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147621
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147622
	if l0 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	c = 1
	d = l + c
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = d
	if c < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147623
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn24716(m, 300, e)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = f
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = Fn24794(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147625
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = Fn24794(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+468)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = 300
d:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return y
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
func Fn1014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, l, e, f, n, c, o, p, q, r, s, t int32
	var d, u, v, w, g, x, y, z, A int32
	_ = u
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119489
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = Fn24857(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 1 {
		goto d
	}
	e = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119490
	f = Fn24821(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119492
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn24729(m, f, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119493
	if c != 0 {
		goto f
	}
	d = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119495
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto b
	}
	u = Fn3413(m, l1, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119496
	Fn1014(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119489
	g = e + 1
	x = Fn24857(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g <= x {
		e = g
		goto e
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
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
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-5331) < 2 {
		d = c
		goto c
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	goto c
}
func Fn1614(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, e, l, f, n, o, p, g, q, c, r, s, t, h int32
	var u, v, w, i, x, d, y, z, A int32
	_ = u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	if l == j {
		i = e
		goto d
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 473
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 474
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	n = Fn1615(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 475
	p = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if -1 < g {
		goto e
	}
	c = g<<2 + q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	if r != s {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = t + -1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 476
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn1615(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = w
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 477
	d = Fn22911(m, 82587152)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 478
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 479
	Fn22925(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
	return
e:
	c = p
	goto f
}
func Fn1677(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, r, s int32
	var d, t, u, v, w, x int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34405
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn1675(m, l0, 4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34406
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34407
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34408
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= 1 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34409
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= 2 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34410
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(q <= 3) {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
		m.G0 = b + 32
		return s | (n<<16 | k<<24 | p<<8)
	}
b:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34411
	d = Fn22911(m, 82575416)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34412
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34413
	Fn22925(m, d)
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
func Fn1715(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, f, p, q, g, h, r, c, i, s, j, e int32
	var t, u, v, k, w, x int32
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10700
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f | 1
	Fn1700(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10702
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if d == q {
		goto b
	}
	h = Fn1716(m, d, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 0 {
		k = c
		goto d
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10703
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10705
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 62
	if e == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = Fn1706(m, c, h+1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = u
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 48
	return k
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
func Fn2073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, i, j, k, c, l, n, o, p, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B, C, D int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	d = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<(uint(d)%32))+224))
	c = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3472
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3473
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+108))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3474
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	e = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3476
	if l1 == 0 {
		goto b
	}
	Fn15223(m, l1, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3473
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+108))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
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
func Fn2165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, k, l, d, n, o, p, q, r, s int32
	var t, u, e, v, w int32
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 223338299393
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l0 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53
	i = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j+-1 <= l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55
	k = Fn1702(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k&64512 != 55296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57
	d = l1 + 1
	n = Fn1702(m, l0, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n&64512 != 56320 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58
	p = Fn1702(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59
	r = Fn1702(m, l0, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = p<<10&1047552 | r&1023 + 65536
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 48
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61
	t = Fn1702(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		e = t
		goto d
	}
a:
	return 0
}
func Fn2254(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = b
	*(*int32)(unsafe.Add(a, _consts[14])) = b
	*(*int32)(unsafe.Add(a, _consts[15])) = b
	*(*int32)(unsafe.Add(a, _consts[16])) = b
	Fn25600(m, 82591328, 4)
	a = m.M
	return
}
func Fn2266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, l, n, o, c, d, f, p, e, q, r, s int32
	var t, u, v, w, g, x, y, z int32
	_ = q
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	if k == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49473
	Fn2264(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49474
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49476
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	if l1 != 0 {
		goto d
	}
	e = p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	q = Fn4388(m, d, f, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	g = 49477
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn2265(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
c:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(s)
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	g = 49478
	goto f
a:
	return
d:
	e = l1
	goto e
}
func Fn2340(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var h, i, b, j, e, k, l, c, f, n, o, p, d, q, r, s int32
	var t, g, u, v, w int32
	var x int64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28851
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	if e&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = e | 1
	Fn2308(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28852
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == l {
		goto b
	}
	x = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	if l1 < x {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28853
	f = Fn2341(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28855
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	o = Fn2317(m, l0, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return g
a:
	return 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28856
	d = base.I32_wrap_i64(l1)
	if d < 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= d {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28857
	s = Fn2318(m, l0, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto f
}
func Fn2490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, h, d, l, n, o, p, c, q, e, r int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l2|l1 < i {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3994
	if l0 == f {
		goto c
	}
	g = l2 + l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= h {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3997
	d = Fn22911(m, 82571680)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3998
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3999
	Fn22925(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3995
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn22911(m, 82600832)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = (l0 + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return c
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
func Fn2513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, k, d, c, e, f, l, g, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3181
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn2514(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3182
	if l2 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < 1 {
		goto c
	}
	c = (l2 + 15) & -4
	e = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3183
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3184
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn2514(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = e + -1
	if g != 0 {
		c = c + 4
		e = g
		goto d
	}
c:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3185
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+72))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[3]))
		y = *(*int32)(unsafe.Add(a, _consts[4]))
		z = base.I32_div_s(l0-y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return
	}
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
func Fn2594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var k, l, b, n, c, f, g, o, p, q, j, d, e, r, h, i int32
	var s, t, u int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l3 <= l2 {
		goto b
	}
	if l6 <= l5 {
		goto b
	}
	c = l2
	f = l5
	g = (l4+13)&-2 + l5<<1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95527
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95528
	if l2 < 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95529
	if l4 == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c+12))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95530
	if l5 < 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if q <= f {
		goto a
	}
	j = 1
	d = f + j
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(p)
	e = c + j
	if l3 <= e {
		h = e
		i = d
		goto d
	}
	if d < l6 {
		c = e
		f = d
		g = g + 2
		goto f
	}
	h = e
	i = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 95531
	if l7 != 0 {
		goto g
	}
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l7)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l7)+16)) = h
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return t
b:
	h = l2
	i = l5
	goto d
h:
	Fn22930(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto h
e:
	return 0
}
func Fn2982(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, g, l, f, h, n, c, o, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = r, t
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 228286101716995
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == i {
		goto b
	}
	g = Fn2929(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53154
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	h = Fn2983(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53155
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53156
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53157
	d = Fn1572(m, c, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53158
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53159
	r = Fn1586(m, d, 84)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53160
	t = Fn1572(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 53161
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
func Fn2997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, e, j, k, l, d, n, o, p, q, r, s int32
	var t, u, v, w, c, x, y int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	if l1 != i {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55089
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	if e&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = e | 1
	Fn2849(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	c = k
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return c
e:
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
	l = *(*int32)(unsafe.Add(a, _consts[22]))
	if l1 != l {
		goto f
	}
	c = l0
	goto a
b:
	return 0
f:
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	if l1 == n {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[24]))
	if l1 == o {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[27]))
	if l1 == p {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[28]))
	if l1 == q {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[29]))
	if l1 == r {
		c = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55090
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55091
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
	goto a
}
func Fn3378(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I int64
	_, _, _, _, _, _, _, _ = d, i, k, n, q, s, u, w
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55275
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55277
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = Fn1751(m, c, B)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if C == D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55278
	k = Fn1586(m, c, 47)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55279
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n = Fn1751(m, c, E)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55280
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	q = Fn1723(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55281
	F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s = Fn1751(m, c, F)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if G == H {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55282
	u = Fn1586(m, c, 47)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55283
	I = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	w = Fn1751(m, c, I)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55284
	y = Fn1573(m, c)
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
}
func Fn3405(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, b, l, e, h, i, n, c, o, p, d, q, r, s, f int32
	var t, j, u, v, w, x, y, z int32
	_, _ = r, u
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 390992347791363
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if e == g {
		goto b
	}
	i = Fn3391(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91036
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91038
	d = Fn1572(m, c, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91039
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91040
	r = Fn1586(m, d, 91)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91041
	f = Fn1572(m, d, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91043
	if f == j {
		goto b
	}
	u = Fn1586(m, f, 93)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91044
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
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, c, l, n, o, p, q, r, s, t int32
	var u, v, e, w, x, y, z, A, B, f, C, D int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3442
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+224))
	c = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3444
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3445
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+108))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	f = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3446
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	e = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3447
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+128))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	f = s
	goto e
}
func Fn3502(m *base.Module, l0 int32) {
	a := m.M
	var f, i, b, j, k, l, c, n, o, p, q, r, s, d, t, u int32
	var g, h, v, w, e, x, y, z, A int32
	_ = r
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15392
	Fn3480(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15394
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+204))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15395
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= u {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + -1
d:
	h = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w + h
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15396
	e = Fn22911(m, 82587408)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15397
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15398
	Fn22925(m, e)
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
func Fn3508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, e, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 65755949301761
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != j {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 < k {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15312
	d = Fn22911(m, 82571680)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15314
	Fn22925(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15311
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, t+l1)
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15315
	e = Fn22911(m, 82650384)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15317
	Fn22925(m, e)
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
func Fn3513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, e, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 65897683222529
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != j {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 < k {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15345
	d = Fn22911(m, 82571680)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15346
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15347
	Fn22925(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15344
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, c, t+l1, l2)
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15348
	e = Fn22911(m, 82650384)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15350
	Fn22925(m, e)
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
func Fn3698(m *base.Module) {
	a := m.M
	var o, p, b, q, r, s, c, t, u, v, w, g, x, h, d, y int32
	var e, f, i, j, k, z, l, A, n, B int32
	var C, D, E, F, G, H, I int64
	_, _ = o, A
	o = 0
	p = m.G0
	b = p - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 374151781023744
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	r = Fn25510(m, 82575928)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn22907(m, r, 17)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = u
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = v
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	C = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = C
	D = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = D
	g = 16
	E = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b+g))) = E
	F = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = F
	G = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = G
	H = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	x = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = x - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = y
	i = h
c:
	j = 4
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	l = i + -1
	if l != 0 {
		e = e + j
		f = k
		i = l
		goto c
	}
b:
	A = 0
	n = -1
	*(*int32)(unsafe.Add(a, _consts[41])) = n
	*(*int32)(unsafe.Add(a, _consts[42])) = c
	*(*int32)(unsafe.Add(a, _consts[43])) = n
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 96
	return
a:
	return
}
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, d, l, n, o, p, q, e, r, h, f, c, s int32
	var t, i, u, v, w int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 213769112256513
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49773
	if l1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49774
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
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-317) < 418) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49774
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = l1
g:
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49775
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49776
	if f < 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= f {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+f<<2)))
	i = t
	goto c
f:
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49774
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = e
	goto g
}
func Fn4161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, c, k, l, n, o, p, q, f, r, s, t int32
	var u, v, d, w, x, y, z, A, B, e, C, D int32
	_, _ = l, A
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12356620910593
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15972983373824
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	c = Fn4162(m, l2, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2878
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+128))
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2879
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	d = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		e = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2881
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+100))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = d
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 48
	return e
a:
	return 0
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
func Fn4278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, h, i, r, e, s, c, f, t, u, j, v, k int32
	var l, d, g, w, n, x, y, z int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15120
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = *(*int32)(unsafe.Add(a, _consts[45]))
	if i&h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = i | 1
	Fn3995(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15121
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	e = Fn1709(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e <= l1 {
		d = l1
		g = 0
		goto c
	}
	c = l1
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15124
	t = Fn1702(m, l0, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = Fn1921(m, t, 10)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j == -1 {
		d = c
		g = f
		goto c
	}
	k = j + f*10
	l = c + 1
	if e != l {
		c = l
		f = k
		goto e
	}
	d = e
	g = k
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15125
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15126
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= 0 {
		goto f
	}
	if d == l1 {
		goto g
	}
	n = d
h:
	*(*int32)(unsafe.Add(a, uint32((l2+15)&-4))) = n
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return g
a:
	return 0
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
g:
	n = -1
	goto h
}
func Fn4281(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, k, b, e, f, g, c, l, n, o, p, h, q, r, s, t int32
	var u, v, w, x, y, z, i, j int32
	_ = n
	d = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if l0 == d {
		i = e
		j = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33690
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82680848)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33691
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15972983373824
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	h = Fn4162(m, g, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33692
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15972983373824
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	t = Fn4162(m, f, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = z
	j = c
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 48
	return j
a:
	return 0
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, e, n, o, g, f, p, q, r, c, s int32
	var t, u, v, w, x, h, y, z int32
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 8038
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = Fn3988(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8039
	e = Fn4398(m, l0, l1, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8041
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34703335751681
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == o {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = base.I32_rem_s(d&2147483647, q)
	c = Fn4400(m, l0, l1, r, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8043
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	h = p
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return h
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8044
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = x
	goto d
}
func Fn5510(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, o, b, p, d, q, e, r, s, i, t, j, k, f, u, v int32
	var w, g, l, n, x, y, z, A, B, C, c, D, E int32
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 412879501131777
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96132
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = Fn3618(m, d, q+-1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96133
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		c = h
		goto b
	}
	s = 0
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t << 3
	k = *(*int32)(unsafe.Add(a, uint32(i+j)+16))
	if uint32(k+-5319) < 4294966954 {
		goto d
	}
	if 337 < uint32(k+-4979) {
		g = e
		l = i
		n = j
		goto e
	}
d:
	f = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		c = s
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	g = f
	l = w
	n = v << 3
e:
	x = *(*int32)(unsafe.Add(a, uint32(l+n)+16))
	if uint32(x+-5317) < 2 {
		goto f
	}
	c = 0
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return c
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96134
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-5317) < 2 {
		c = g
		goto b
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto b
}
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, e, l, d, n, o, p, q, r, f int32
	var s, t, u, v, w, x int32
	_, _, _ = g, n, q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 34342
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34343
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34344
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34345
	e = Fn1642(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	d = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34346
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	n = Fn1723(m, c, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34347
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	q = Fn1723(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34345
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = Fn1642(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto d
	}
c:
	if l2 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34348
	Fn1638(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
func Fn5697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, e, d, r, f, s, t, g, u, v, c, h, w int32
	var x, i, y, j, k, z, l, A, B, C, D int32
	var n int64
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 541659800535045
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == o {
		goto b
	}
	d = Fn3618(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(f+s<<3)+16))
	if 4294967245 < uint32(t+-1479) {
		c = d
		h = f
		goto c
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
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	c = g
	h = v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126118
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(h+w<<3)+348))
	i = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126119
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = Fn5592(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126120
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	A = Fn9336(m, i, c, j, k, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 48
	return A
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
func Fn6023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, d, n, c, o, f, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, e, C, D int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68837
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68838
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
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-1453) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = l1
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if o == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if f == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68839
	u = Fn8460(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return e
e:
	d = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68838
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	c = d
	goto f
a:
	return 0
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68841
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	A = Fn8458(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68840
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	x = Fn8458(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto b
}
func Fn6050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, b, k, c, d, l, n, o, p, q, r, f, e, s, i int32
	var t, u, v, w, x, g, y, z, A, B, C, D int32
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 417054209343490
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn4163(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97104
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-5065) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97105
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97106
	e = Fn4163(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97107
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = 0
	if e == i {
		g = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-5065) {
		g = e
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
c:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn6248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, b, g, j, k, c, l, n, o, d, p, q, r, e, s int32
	var t, u, v, w, f, x, y int32
	_ = v
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157961
	c = Fn6243(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = Fn6054(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157964
	d = Fn6243(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = Fn6195(m, d, l1, l2, l3, l4, l5, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157970
	v = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = g
		goto c
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157967
	e = Fn6243(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157969
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = Fn6195(m, e, l1, l2, l3, l4, l5, l6)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto c
}
func Fn6417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 72065
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72066
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[48]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72067
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72068
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72069
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72071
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72073
	if e == g {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[50]))
	t = Fn1572(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 72074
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
func Fn6437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73128
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73129
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73130
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73131
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73132
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73134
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73136
	if e == g {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	t = Fn1572(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73137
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
func Fn6589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _, _ = k, q, s, v
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74124
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74126
	j = *(*int32)(unsafe.Add(a, _consts[54]))
	k = Fn1723(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74127
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74128
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[55]))
	d = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74129
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	q = Fn1723(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74130
	s = Fn1723(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74131
	u = *(*int32)(unsafe.Add(a, _consts[57]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74132
	x = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn6629(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, n, b, h, d, c, o, p, q, e, r, f, s, i, t, u int32
	var v, j, w, x, y, z, k, l, A int32
	_ = u
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == g {
		k = h
		l = g
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126324
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126325
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126326
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	e = Fn1572(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126328
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126330
	if f == i {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	u = Fn1572(m, f, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126331
	j = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126332
	x = Fn18063(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = z
	l = x
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return l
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
func Fn6701(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, d, n, o, p, f, q, r, s, e int32
	var t, u, v, g, w, x, y, z, A int32
	_, _ = r, x
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194028
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 82648584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194029
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3962(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194031
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+224))
	f = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194033
	r = Fn3482(m, c, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194035
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+224))
	g = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194036
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	x = Fn3482(m, c, g)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return c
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
func Fn7085(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, o, p, q, f, r, s, g, h, e int32
	var t, i, u, v, w, x int32
	_ = u
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208546
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn22911(m, 82648584)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208548
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208549
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn3470(m, c, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208550
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 895728314482689
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == g {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208552
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == t {
		goto b
	}
	u = Fn3472(m, c, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 48
		return c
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
func Fn7103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, c, l, g, h, n, d, o, p, q, r int32
	var s int32
	var t, u, v, w float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 899297432305666
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209386
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	c = Fn6611(m, f, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209387
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209390
	if g == 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+32))
	v = *(*float64)(unsafe.Add(a, uint32(c)+40))
	h = Fn7091(m, g, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209391
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209392
	w = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(base.F64_mul(base.F64_sub(v, u), float64(0.5)), w)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209394
	if h == 0 {
		goto a
	}
	p = Fn12188(m, h, d)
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
func Fn7104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, c, l, g, h, n, d, o, p, q, r int32
	var s int32
	var t, u, v, w float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 899344676945922
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209397
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	c = Fn6611(m, f, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209398
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209401
	if g == 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+32))
	v = *(*float64)(unsafe.Add(a, uint32(c)+40))
	h = Fn7093(m, g, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209402
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209403
	w = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(base.F64_mul(base.F64_sub(v, u), float64(0.5)), w)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209405
	if h == 0 {
		goto a
	}
	p = Fn12188(m, h, d)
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
func Fn7137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, d, o, p, g, q, r, s, t int32
	var u, v, e, w, x, f, y, z, A int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202162
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = Fn3475(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202164
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = Fn3475(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if o == g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202168
	q = Fn7138(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202165
	f = Fn22911(m, 82591976)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202167
	Fn22925(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 202170
	u = Fn7140(m, l0, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 202169
	s = Fn7139(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = s
		goto c
	}
a:
	return 0
}
func Fn7183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, b, k, d, l, n, e, f, o, g, p, i, c, q, r int32
	var s int32
	var t, u, v float64
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 869911266066434
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202543
	t = Fn7185(m, l0, l, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202545
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn6848(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202546
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn7186(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202547
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202548
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if f == i {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202549
	c = Fn22911(m, 83039216)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202550
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_mul(base.F64_sub(u, v), float64(0.5))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn7224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, d, c, l, h, n, e, o, p, f, q, r, i int32
	var s, t int32
	var u, v, w float64
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 833988159602690
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	c = Fn13616(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if n == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194179
	e = Fn22911(m, 82797704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194180
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194181
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	v = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Fn6766(m, e, c, base.F64_mul(u, float64(0.5)), float64(0), v)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = e
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return i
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194182
	f = Fn22911(m, 82797704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194183
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194184
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Fn6762(m, f, c, base.F64_mul(w, float64(0.5)), float64(0))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = f
	goto d
}
func Fn7238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, n, b, o, c, p, d, q, e, r, f, s, t, u, v, w int32
	var g int64
	var h, i, j, k float64
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 864907629166596
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	h = float64(0)
	c = Fn13749(m, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201378
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	i = float64(0)
	d = Fn13749(m, i, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201379
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = float64(0)
	e = Fn13749(m, j, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	k = float64(0)
	f = Fn13749(m, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 864980643610624
	Fn7250(m, l0, t, l1, l2, l3, l4, c, d, e, f)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn7308(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, d, p, q, r, s, t, u, e, v int32
	var w, x, f, y, z, A, B, C, D, h, E, i, g, F, G, H int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = Fn25510(m, 82796584)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = Fn22907(m, n, 3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(d-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	e = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	i = 202638
	g = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	F = Fn3469(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 202639
	w = Fn25510(m, 82796584)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = Fn22907(m, w, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[3]))
		C = *(*int32)(unsafe.Add(a, _consts[4]))
		D = base.I32_div_s(f-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
		h = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = z
		E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
		i = 202640
		g = f
		goto c
	}
a:
	return 0
}
func Fn7309(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, o, p, q, f, r, s, g, h, e int32
	var t, i, u, v, w, x int32
	_ = u
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 202641
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn22911(m, 82648584)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202643
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202644
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn3470(m, c, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202645
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 870366532599809
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == g {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202647
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == t {
		goto b
	}
	u = Fn3472(m, c, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 48
		return c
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
func Fn7357(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, c, o, d, p, q, r, f, s, t, g, u int32
	var v, h, e, w, x, y, z, A, i, B, C int32
	_ = u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192126
	c = Fn22911(m, 82648584)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192128
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+224))
	f = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3470(m, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192131
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	u = Fn3472(m, c, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = c
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return i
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
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192133
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+224))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		i = z
		goto d
	}
a:
	return 0
}
func Fn7364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, o, b, p, h, d, q, e, r, s, t, f, u, i, v, w int32
	var x, y int32
	var c, g, k, l, n, z, A float64
	j = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 825767592198146
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == j {
		goto b
	}
	d = Fn13616(m, h, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192266
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+228))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192268
	if f == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+16))
	g = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ne(c, c) != 0 {
		l = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto c
	}
	n = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192269
	i = Fn22911(m, 83101624)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	A = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192270
	Fn13485(m, i, base.F64_add(base.F64_add(A, z), float64(20)), n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return i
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
	n = l
	goto e
c:
	if base.F64_ge(c, g) != 0 {
		goto f
	}
	k = g
g:
	l = k
	goto d
f:
	k = c
	goto g
}
func Fn7434(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, g, c, n, o, p, q, d, r, s, t, u, e int32
	var v, w, x, f, i, y, h, z, A, B, C, D, E, F int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 810099551502337
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == j {
		goto b
	}
	c = Fn4076(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188618
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	d = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	e = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188623
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(f+-4029) < 3552)&base.B2i32(uint32(f+-4261) < 4294967076)&(base.B2i32(uint32(f+-4849) < 4294966740)&base.B2i32(uint32(f+-7579) < 4294964578)) != 0 {
		h = e
		goto c
	}
	i = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	h = i
c:
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+164))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return C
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
a:
	return 0
}
func Fn7435(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, g, c, n, o, p, q, d, r, s, t, u, e int32
	var v, w, x, f, i, y, h, z, A, B, C, D, E, F int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 810138206208001
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == j {
		goto b
	}
	c = Fn4076(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	d = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	e = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188632
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(f+-4029) < 3552)&base.B2i32(uint32(f+-4261) < 4294967076)&(base.B2i32(uint32(f+-4849) < 4294966740)&base.B2i32(uint32(f+-7579) < 4294964578)) != 0 {
		h = e
		goto c
	}
	i = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	h = i
c:
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+208))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return C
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
a:
	return 0
}
func Fn7442(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, g, c, n, o, p, q, d, r, s, t, u, e int32
	var v, w, x, f, i, y, h, z, A, B, C, D, E, F int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 810219810586625
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == j {
		goto b
	}
	c = Fn4076(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188646
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	d = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188648
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	e = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188651
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(f+-4029) < 3552)&base.B2i32(uint32(f+-4261) < 4294967076)&(base.B2i32(uint32(f+-4849) < 4294966740)&base.B2i32(uint32(f+-7579) < 4294964578)) != 0 {
		h = e
		goto c
	}
	i = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	h = i
c:
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+204))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return C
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
a:
	return 0
}
func Fn7499(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var j, k, b, l, d, n, c, o, p, q, e, r, f, s, t, u int32
	var v, w, x, y, g, h, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209028
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l2 == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209029
	v = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	d = Fn7493(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209030
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209032
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+228))
	e = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209034
	f = Fn6611(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209035
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	y = *(*float64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = b + 32
	g = base.F64_sub(base.F64_add(v, base.F64_add(w, x)), y)
	h = float64(0)
	if base.F64_gt(g, h) != 0 {
		goto c
	}
	i = h
d:
	return i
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
	return float64(0)
c:
	i = g
	goto d
}
func Fn7638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, d, e, o, c, p, f, q, g, h, r, s, t int32
	var u, i, j, v float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 727262517264387
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == k {
		goto b
	}
	e = Fn12595(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169331
	if e == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	c = Fn13587(m, e, u, float64(0))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	f = Fn22911(m, 82797704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169333
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169334
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169335
	j = *(*float64)(unsafe.Add(a, uint32(c)+16))
	v = *(*float64)(unsafe.Add(a, uint32(g)+16))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn6731(m, f, base.F64_add(i, v), j, base.F64_mul(i, float64(0.5)), float64(0), j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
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
a:
	return 0
}
func Fn7705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, d, l, n, o, e, p, c, q, r, f, s, t int32
	var u, v int32
	var h, i, w, x float64
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 865229751713794
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	e = m.T0[o].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201453
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201454
	c = Fn22911(m, 83101624)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = float64(24)
	Fn13485(m, c, i, base.F64_add(h, i))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201456
	f = Fn22911(m, 82797704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201457
	x = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn6766(m, f, c, base.F64_mul(w, float64(0.5)), h, x)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
}
func Fn7758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, f, p, g, q, c, r, s, t, e, u int32
	var v, w, x, h, i, y, z, A int32
	var j int64
	_, _ = k, w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 20512763805700
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4777
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4778
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4779
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4780
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4781
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4783
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto b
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
b:
	w = Fn1572(m, e, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4784
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4785
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4786
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8563(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, i, j, c, d, e, p, q, k, l, f, g, r, s int32
	var t, u, h, v, w, x int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82138
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	e = Fn1649(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	if e == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = q
	l = e
	f = 8
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + -1
	m.G0 = b + 32
	return int32(uint32(l)>>(uint(8-f)%32)) & 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82139
	h = Fn22911(m, 82587408)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1610(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82141
	Fn22925(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82142
	g = Fn22911(m, 82575416)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82144
	Fn22925(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if c <= 0 {
		goto f
	}
	k = i
	l = j
	f = c
	goto e
a:
	return 0
}
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84607
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84608
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84609
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84610
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84611
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84613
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84615
	if e == g {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	t = Fn1572(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84616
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
func Fn8990(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, d, q, r, s int32
	var t, e, u, v, w, x int32
	_, _, _ = l, q, u
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44578
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if i&1 != 0 {
		goto b
	}
	Fn18103(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44579
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44580
	l = Fn3413(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44581
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if o&1 != 0 {
		goto d
	}
	Fn8430(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44582
	d = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = Fn3413(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if s&1 != 0 {
		goto e
	}
	Fn8422(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44584
	e = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = Fn3413(m, l0, e)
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
func Fn8997(m *base.Module) {
	a := m.M
	var i, j, b, k, f, l, g, c, n, o, p, d, q, e, r, h int32
	var s, t, u, v, w, x, y int32
	_, _ = i, t
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67426
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = f | 1
	Fn8504(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67427
	g = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67428
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67429
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67431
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67433
	if e == h {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[73]))
	t = Fn1572(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67434
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, _consts[74])) = v
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn9007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, f, p, g, q, c, r, s, t, e, u int32
	var v, w, x, h, i, y, z, A int32
	var j int64
	_, _ = k, w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 28793460752388
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6705
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6706
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6707
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6709
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6711
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto b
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
b:
	w = Fn1572(m, e, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6712
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6713
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6714
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, f, p, g, q, c, r, s, t, e, u int32
	var v, w, x, h, i, y, z, A int32
	var j int64
	_, _ = k, w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 20319490277380
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4732
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4733
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4734
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4735
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4736
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4738
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto b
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
b:
	w = Fn1572(m, e, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4739
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4740
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4741
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, e, q, r, f, g, s, h, i, t int32
	var j, u, v, w, x, y int32
	var k int64
	_ = r
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 288806485884933
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = Fn22911(m, 82900728)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 67244
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn9154(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 67245
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	g = *(*int32)(unsafe.Add(a, _consts[76]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = g | 1
	Fn9064(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	if l1 != 0 {
		goto c
	}
	h = 89438496
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	t = 0
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 67246
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	Fn8663(m, c, e, f, j, i)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 48
		return c
	}
a:
	return 0
c:
	h = 89438492
	goto d
}
func Fn9342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, h, d, q, e, r, s, t, f, u, i, v, w int32
	var x, y int32
	var c, g, j, k, l, z, A float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 378047316361219
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == n {
		goto b
	}
	d = Fn9343(m, h, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88023
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88024
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	i = Fn22911(m, 83101624)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88025
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88026
	if f == 0 {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(f)+8))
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
	if base.F64_ne(g, float64(0)) != 0 {
		goto c
	}
	l = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88027
	z = *(*float64)(unsafe.Add(a, uint32(f)+16))
	A = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn13485(m, i, l, base.F64_add(A, z))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return i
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
	l = k
	goto e
c:
	if base.F64_ge(c, g) != 0 {
		goto f
	}
	j = g
g:
	k = j
	goto d
f:
	j = c
	goto g
}
func Fn9372(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, j, b, k, h, d, l, n, o, e, p, f, q, c, i, r int32
	var s, t int32
	var u, v, w, x, y, z float64
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 68418829025283
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == g {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	e = m.T0[o].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15931
	f = Fn22911(m, 83101624)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15932
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if e == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(e)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15933
	if c == 0 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+16))
	w = *(*float64)(unsafe.Add(a, uint32(c)+24))
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	y = *(*float64)(unsafe.Add(a, uint32(e)+16))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15934
	z = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Fn13485(m, f, base.F64_add(v, base.F64_add(u, z)), base.F64_add(w, base.F64_add(y, x)))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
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
a:
	return 0
}
func Fn9444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, b, f, g, h, c, p, q, r, s, i, t, j, k, d int32
	var u, v, w, x, y, z, l, A, n, B int32
	_ = y
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 490910466965506
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l1 == e {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g < 1 {
		n = f
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114300
	c = Fn3618(m, l1, h+-1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114303
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-7077) {
		j = c
		goto e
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
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114304
	d = Fn5754(m, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114306
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	v = Fn1709(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114307
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn3624(m, l1, x+-1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 < l {
		h = l
		goto d
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = A
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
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
func Fn9625(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, e, g, n, h, c, o, p, d, q, r, s, f int32
	var t, i, u, v, w, x, y, z int32
	_, _ = r, u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 446517684994051
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == j {
		goto b
	}
	g = Fn2002(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103964
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103965
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103966
	d = Fn1572(m, c, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103967
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103968
	r = Fn1586(m, d, 40)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103969
	f = Fn1572(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103971
	if f == i {
		goto b
	}
	u = Fn1586(m, f, 41)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 103972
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
func Fn10581(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, g, d, h, o, i, c, p, q, e, r, s, f, t int32
	var u, v, w, x, y, z, j, k, A int32
	_ = u
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == l {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45587
	h = Fn1583(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45588
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45589
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45590
	e = Fn1572(m, c, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45592
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[78]))
	f = Fn1572(m, e, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45594
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	u = Fn1572(m, f, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45595
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = w
	k = y
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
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
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = z
	k = g
	goto d
a:
	return 0
}
func Fn10710(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, g, n, h, i, o, c, p, q, e, r, s int32
	var f, t, u, v, w, x, y, z int32
	_ = u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 678892595576835
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == j {
		goto b
	}
	g = Fn2002(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158068
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn1583(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158069
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158070
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158071
	e = Fn1572(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[79]))
	f = Fn1572(m, e, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158075
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	u = Fn1572(m, f, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 158076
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
func Fn10734(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, f, o, p, d, q, g, e, r, s int32
	var t, u, v, w, x int32
	var h int64
	var y, z float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 529208690343940
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	c = Fn22911(m, 83030328)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123217
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	y = Fn10730(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123218
	f = Fn10731(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123219
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	z = Fn10732(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123220
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123221
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 83030840)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123222
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn11817(m, e, y, f, z, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return c
}
func Fn10736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, e, c, n, o, p, q, d, r, s, t, f int32
	var g, u, v, w, x, y, h, z, A int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102243
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn11777(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 102244
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102245
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+132))
	d = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102246
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102247
	s = Fn11759(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto d
	}
	f = c
e:
	h = f
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 102248
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102249
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+132))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		h = x
		goto f
	}
a:
	return 0
d:
	f = d
	goto e
}
func Fn10757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, c, k, g, l, n, o, p, q, e, r, s, t int32
	var u, d, v, w, x, y, z, A, f, B, C, D, E, F int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126369
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn4163(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	if c == g {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-1) < 2 {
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
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126371
	d = Fn4163(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1) < 2 {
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
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn11051(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, f, g, h, q, i, r, e, s, j, c, t, k, u int32
	var v, w, x, y, d, z, A, B, C, D, l, n, E int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g != 0 {
		l = f
		n = g
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130809
	h = Fn11047(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130810
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn11679(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130812
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if e == s {
		goto d
	}
	c = Fn11762(m, e, i, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130813
	k = 0
	if c == k {
		d = k
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-5067) < 2 {
		d = c
		goto b
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = D
	n = d
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return n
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
a:
	return 0
}
func Fn11160(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var i, j, b, k, c, l, d, n, e, o, p, q, f, r, s, t int32
	var u int32
	var v, w, x, g, y, h float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161086
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = Fn11116(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161088
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn18004(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161089
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161090
	e = Fn11121(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161092
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = Fn15477(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161093
	x = Fn11150(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161094
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = base.F64_add(v, w)
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161095
	y = Fn11152(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = base.F64_add(g, base.F64_mul(y, float64(0.5)))
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return h
a:
	return float64(0)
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
	h = base.F64_mul(base.F64_add(g, base.F64_add(g, x)), float64(0.5))
	goto d
}
func Fn11207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, l, b, n, d, g, e, o, p, q, r, k, s, h, i, f int32
	var t, u, v, w, x, y, c, z, A int32
	j = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 664126498013186
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154631
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	e = Fn3383(m, g, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154632
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-2169) < 14 {
		c = e
		goto b
	}
	k = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154634
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == i {
		goto c
	}
	f = Fn3383(m, h, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154635
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		c = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-2169) < 14 {
		c = f
		goto b
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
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
a:
	return 0
}
func Fn11212(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, e, o, p, q, g, f, r, s, h, d, t int32
	var i, j, u, v, w, x, y, z, A int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 664195217489923
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == k {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154646
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154648
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if e == q {
		goto b
	}
	f = Fn10747(m, e, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154650
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == s {
		goto b
	}
	d = Fn17681(m, f, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154652
	if d == j {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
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
func Fn11213(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, e, o, p, q, g, f, r, s, h, d, t int32
	var i, j, u, v, w, x, y, z, A int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 664229577228291
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == k {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154656
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if e == q {
		goto b
	}
	f = Fn10747(m, e, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154658
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == s {
		goto b
	}
	d = Fn17681(m, f, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154660
	if d == j {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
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
func Fn11214(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, e, o, p, q, g, f, r, s, h, d, t int32
	var i, j, u, v, w, x, y, z, A int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 664263936966659
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == k {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154662
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154664
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if e == q {
		goto b
	}
	f = Fn10747(m, e, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154666
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == s {
		goto b
	}
	d = Fn17681(m, f, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154668
	if d == j {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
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
func Fn11631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, p, q, r, s, e int32
	var f, t, u, v, w, x, y, z, A, B int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127688
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127689
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		e = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 == 3960 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn11777(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127692
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c != 0 {
		goto d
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
d:
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+192))
	m.T0[x].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127693
	z = Fn8460(m)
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
func Fn11660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, d, n, o, e, p, c, q, f, r, s int32
	var t, g, u, v, w, x, y, z int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 86607
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86608
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[86]))
	d = Fn390(m, l2, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86609
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = *(*int32)(unsafe.Add(a, _consts[87]))
	e = Fn390(m, l2, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86610
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82986216)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = Fn11078(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86612
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	s = Fn11078(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 86613
	x = Fn10689(m, c)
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
}
func Fn12178(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, e, o, p, q, r int32
	var s, t, u, v, w int32
	var x, y, z float64
	_, _, _ = l, p, r
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25386
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	z = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25387
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25388
	d = Fn1982(m, c, z)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25389
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25390
	l = Fn1586(m, d, 45)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25391
	e = Fn1982(m, d, x)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25392
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25393
	p = Fn1586(m, e, 45)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25394
	r = Fn1982(m, e, y)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25395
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
func Fn12537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 762683112554496
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[88]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = c | 1
	Fn12538(m)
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
func Fn12538(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l int32
	_ = k
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177600
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83060928)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177601
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn12537(m, c, d, e, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		*(*int32)(unsafe.Add(a, _consts[90])) = c
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12672(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var i, s, b, t, f, j, k, d, u, l, v, g, w, n, h, x int32
	var y int32
	var c, e, o, p, q, r float64
	_ = w
	i = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 790909637623809
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 791025601740801
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if f == i {
		goto b
	}
	j = f
	c = float64(0)
	k = b + 8
	d = 0
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	u = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if u <= d {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184149
	l = Fn12677(m, l0, d, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if l == 0 {
		r = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184150
	g = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_ne(c, c) != 0 {
		p = c
		goto d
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
	q = e
h:
	r = q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184148
	w = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 791025601740801
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h != 0 {
		j = h
		c = r
		k = n
		d = d + 1
		goto e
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
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return c
c:
	return float64(0)
d:
	q = p
	goto h
a:
	if base.F64_ge(c, e) != 0 {
		goto i
	}
	o = e
j:
	p = o
	goto d
i:
	o = c
	goto j
}
func Fn13295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, e, j, k, l, n, o, p, q, r, s, t, d int32
	var u, f, v, w, x int32
	var c float64
	_ = g
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 458397564534786
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 459802018840577
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	Fn13206(m, l0, l1, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106730
	Fn13226(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106731
	c = float64(0)
	o = Fn13260(m, l0, c, c, c, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106732
	d = Fn13216(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106734
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d != 0 {
		goto b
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
	return
b:
	Fn13214(m, d, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 48
	return
}
func Fn13485(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var g, h, b, f, c, i, j, k, d, l, n, o, e, p, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if base.F64_lt(l1, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(l2, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(l1, l1)|base.F64_ne(l2, l2) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41797
	c = Fn22911(m, 82573472)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41799
	Fn22925(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	m.G0 = b + 32
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41803
	e = Fn22911(m, 82573472)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41804
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41805
	Fn22925(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41800
	d = Fn22911(m, 82573472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41802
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
func Fn13638(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, r, f, s, t, u, v, n, w, c, d, x int32
	var y, z int32
	var g, A, i, h, B, j, C, D, k, l float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 398963807092737
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92892
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = Fn3618(m, e, r+-1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-6267) {
		c = f
		goto d
	}
	n = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	c = n
d:
	g = *(*float64)(unsafe.Add(a, uint32(c)+64))
	A = *(*float64)(unsafe.Add(a, uint32(c)+48))
	i = base.F64_sub(g, A)
	h = *(*float64)(unsafe.Add(a, uint32(c)+56))
	B = *(*float64)(unsafe.Add(a, uint32(c)+40))
	j = base.F64_sub(h, B)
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
	C = *(*float64)(unsafe.Add(a, uint32(c)+16))
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	k = base.F64_sub(g, C)
	l = base.F64_sub(h, D)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92895
	d = Fn22911(m, 83108672)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_add(g, k)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(h, l)
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = h
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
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
func Fn13869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, d, j, k, l, n, o, p, q, c, r, s, t int32
	var u, v, w int32
	var e, f int64
	_ = g
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92357
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn22911(m, 82646704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92358
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92359
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 101587
	c = Fn22911(m, 83104104)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 9218868437227405311
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
		f = -4503599627370497
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[3]))
		u = *(*int32)(unsafe.Add(a, _consts[4]))
		v = base.I32_div_s(l0-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn14160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, p, q, c, r, e, s, f, t, g int32
	var u, h, i, v, w, x, y int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 76091
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l1 == d {
		c = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 1460 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76092
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76093
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	r = *(*int32)(unsafe.Add(a, _consts[92]))
	e = Fn15667(m, l3, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76094
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76095
	f = Fn5530(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn12457(m, f, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76097
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	v = Fn14135(m, c, h, h, g, i, 1)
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
func Fn14217(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, c, l, n, o, e, p, d, q, r int32
	var s, t, u, v, w, x, y int32
	var z float64
	_, _, _ = h, r, t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 752525514899459
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	z = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	g = Fn1583(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175212
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175213
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175214
	o = *(*int32)(unsafe.Add(a, _consts[94]))
	e = Fn1572(m, c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	d = Fn1982(m, e, z)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175217
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175218
	r = Fn1586(m, d, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175219
	t = Fn1572(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 175220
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
func Fn14238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, f, p, g, q, c, r, s, t, e, u int32
	var v, w, x, h, i, y, z, A int32
	var j int64
	_, _ = k, w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 27346056773636
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6368
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6369
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6370
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6371
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6372
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6374
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto b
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
b:
	w = Fn1572(m, e, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6375
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6376
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6377
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn14339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95161
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82673568)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95163
	d = Fn22911(m, 82673568)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn4057(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95165
	e = Fn22911(m, 82673568)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn4057(m, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[3]))
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = base.I32_div_s(l0-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14422(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var i, o, b, p, d, q, g, r, e, s, j, t, u, v, w, x int32
	var h, y, z, A, B int32
	var C, c, k, l, n, f float64
	i = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108541
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l0 == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108542
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	d = Fn14409(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		f = l2
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(C, float64(0)) != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108544
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	e = Fn4067(m, g, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108546
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = 0
	if e == j {
		h = j
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-1) < 2 {
		h = e
		goto e
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
e:
	y = Fn14252(m, h, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if y == 0 {
		goto g
	}
	f = c
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return f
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
a:
	return float64(0)
g:
	if base.F64_ne(l2, l2) != 0 {
		l = l2
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), l2), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	n = c
h:
	f = n
	goto b
f:
	n = l
	goto h
c:
	if base.F64_ge(l2, c) != 0 {
		goto i
	}
	k = c
j:
	l = k
	goto f
i:
	k = l2
	goto j
}
func Fn14425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64) {
	a := m.M
	var p, q, b, c, j, f, g, r, k, h, l, d, s, n, t, e int32
	var u, v int32
	var o, w, i, x float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if l2 == j {
		e = c
		goto a
	}
	if l2+l1 <= l1 {
		e = c
		goto a
	}
	o = base.F64_mul(l4, base.F64_convert_i32_s(l2+-1))
	f = (l0+19)&-8 + l1<<3
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108574
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108575
	if l1 < 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r <= l1+g {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(f)))
	i = base.F64_add(o, w)
	k = g + 1
	if l2 != k {
		o = i
		f = f + 8
		g = k
		goto d
	}
	if base.F64_ge(i, l3) != 0 {
		e = c
		goto a
	}
	h = l1
	l = l2
	d = (l0+19)&-8 + l1<<3
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108577
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s <= h {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_add(base.F64_div(base.F64_sub(l3, i), base.F64_convert_i32_s(l2)), x)
	n = l + -1
	if n != 0 {
		h = h + 1
		l = n
		d = d + 8
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = t
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return
b:
	Fn22930(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn14513(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, h, i, o, c, p, q, d, r, s int32
	var e, t, u, v, w, x, y, z int32
	_, _ = j, u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 224970386964483
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52381
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn1583(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52382
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52383
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52384
	d = Fn1572(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52386
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[96]))
	e = Fn1572(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52388
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	u = Fn1572(m, e, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52389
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
func Fn14651(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, f, g, c, p, j, q, r, s, t, h, d, u int32
	var k, v, w, x, y, z, e, A, i, B int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 421825918009345
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == l {
		goto a
	}
	g = f
	c = 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c < p {
		goto f
	}
	e = 0
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return e
a:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98214
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		g = i
		c = c + 1
		goto e
	}
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98215
	j = Fn3618(m, g, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-5685) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98217
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	d = Fn3618(m, h, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98218
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = 0
	if d == k {
		e = k
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-5685) {
		e = d
		goto b
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto b
	}
c:
	return 0
}
func Fn14734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, d, u, v, w, x, y, z, A int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130004
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82645600)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130005
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3393(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130006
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
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130007
	d = Fn22911(m, 83165440)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130008
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn14811(m, d, l1)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
}
func Fn14839(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, d, h, i, p, c, q, r, s, e, t int32
	var f, u, j, v, w, x, y, z, A int32
	_, _ = k, v
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		d = g
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	d = o
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137144
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn1583(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137145
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137146
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137147
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	e = Fn1572(m, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137151
	if f == j {
		goto b
	}
	v = Fn1572(m, f, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 137152
	x = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn14851(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, h, i, o, c, p, q, d, r, s int32
	var e, t, u, v, w, x, y, z int32
	_, _ = j, u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 565630013014019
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131697
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn1583(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131698
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131699
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131700
	d = Fn1572(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131702
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[98]))
	e = Fn1572(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131704
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	u = Fn1572(m, e, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 131705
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
func Fn14856(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, h, i, o, c, p, q, d, r, s int32
	var e, t, u, v, w, x, y, z int32
	_, _ = j, u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 672905411166211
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156674
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn1583(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156675
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156676
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156677
	d = Fn1572(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156679
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[96]))
	e = Fn1572(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156681
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	u = Fn1572(m, e, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 156682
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
func Fn15372(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, d, p, f, e, g, h, q, r, s int32
	var t, i, u, v, w, x int32
	_ = s
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41924
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41925
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41926
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41927
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	d = Fn1707(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41928
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f < 1 {
		goto c
	}
	e = (d + 13) & -2
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41929
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32((h&65503+-91)&65535) < 65510 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41931
	q = Fn1917(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn1586(m, c, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	i = g + -1
	if i != 0 {
		e = e + 2
		g = i
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41932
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
func Fn15572(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, s, g, t, k, l, c, u, v, h, w, n, x, y int32
	var d, o, p, z, A, i, e, f, j, B, C, D int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 348102804373505
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == q {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = g
	l = t
	c = 0
g:
	u = Fn1709(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81051
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn1702(m, h, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	switch n + -91 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	switch n + -40 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		e = d
		f = c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81049
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j != 0 {
		k = j
		l = e
		c = f
		goto g
	}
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
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return
d:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(C)
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	e = i
	f = c
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = A + 2
	goto f
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81052
	p = Fn15571(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if p < 0 {
		goto d
	}
	i = p + 1
	goto f
k:
	o = c + -1
	if o != 0 {
		e = d
		f = o
		goto b
	}
	goto e
j:
	e = d
	f = c + 1
	goto b
}
func Fn15684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, b, r, c, d, s, i, j, e, k, l, n, o, t, f int32
	var u, v, w int32
	var g, h int64
	_ = p
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 99627
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 82954168)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99628
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99629
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	Fn10316(m, d, i, l2, n, l, k, j, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = b + 24
	h = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99632
	if c == 0 {
		goto b
	}
	Fn3599(m, c, d)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 48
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
func Fn15691(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, e, g, n, h, c, o, p, d, q, r, s, f int32
	var t, i, u, v, w, x, y, z int32
	_, _ = r, u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 682813900718083
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == j {
		goto b
	}
	g = Fn2002(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158981
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158982
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158983
	d = Fn1572(m, c, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158984
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158985
	r = Fn1586(m, d, 91)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158986
	f = Fn1572(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158988
	if f == i {
		goto b
	}
	u = Fn1586(m, f, 93)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 158989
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
func Fn15703(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, h, i, j, k, l, n, o, p, q, e, r, s, t int32
	var u, v, w, x, y, f, z, A, d, B, C int32
	c = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 681370791706625
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158645
	i = Fn21045(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 40 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158646
	k = Fn21045(m, l0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 63 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158647
	n = Fn21045(m, l0, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 60 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158648
	p = Fn21045(m, l0, 3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = c
		goto b
	}
	e = 3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158649
	r = Fn21045(m, l0, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 3 {
		goto f
	}
	if r == 62 {
		d = c
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158650
	t = Fn21045(m, l0, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 62 {
		goto g
	}
	d = 1
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return d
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
a:
	return 0
c:
	d = c
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158652
	v = Fn21045(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn1930(m, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158648
	f = e + 1
	z = Fn21045(m, l0, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		e = f
		goto e
	}
	goto c
	goto c
}
func Fn16013(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, e, f, o, c, i, p, q, r, j, s, d, t int32
	var u, v, w, x, y, g, z, A, B, h, C, D int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 579721800712193
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == k {
		goto b
	}
	f = Fn15759(m, e, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134978
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-1) < 2 {
		d = c
		goto d
	}
	j = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	d = j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134981
	t = *(*int32)(unsafe.Add(a, _consts[99]))
	u = Fn1952(m, d, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		h = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134982
	w = *(*int32)(unsafe.Add(a, _consts[100]))
	x = Fn1952(m, d, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		h = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134983
	g = Fn5754(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134985
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	A = Fn1709(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = base.B2i32(0 < A)
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return h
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
func Fn16345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, g, c, s, h, d, i, e, f int32
	var j, t, u, v, w int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22320
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22321
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
a:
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
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-2195) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22321
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = g
	i = l1
e:
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if e == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22325
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if f == 0 {
		goto a
	}
	t = Fn2167(m, f, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
d:
	c = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22321
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto a
	}
	d = h
	i = c
	goto e
b:
	return 0
}
func Fn16697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62013
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62014
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	f = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62015
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62016
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62017
	p = *(*int32)(unsafe.Add(a, _consts[101]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62019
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62021
	if e == g {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	t = Fn1572(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62022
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
func Fn16742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _, _ = k, q, s, v
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62677
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62678
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62679
	j = *(*int32)(unsafe.Add(a, _consts[103]))
	k = Fn1723(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62680
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62681
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	d = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = *(*int32)(unsafe.Add(a, _consts[104]))
	q = Fn1723(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62683
	s = Fn1723(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62684
	u = *(*int32)(unsafe.Add(a, _consts[57]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62685
	x = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn16828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _, _ = k, q, s, v
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 61950
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61951
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61952
	j = *(*int32)(unsafe.Add(a, _consts[105]))
	k = Fn1723(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61953
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61954
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	d = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61955
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = *(*int32)(unsafe.Add(a, _consts[106]))
	q = Fn1723(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61956
	s = Fn1723(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 61957
	u = *(*int32)(unsafe.Add(a, _consts[57]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 61958
	x = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn17043(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var u, v, c, w, x, y, o, z, f, A, B, C, D, a, h, d int32
	var i, e, j, p, q, g, k, r, s, t, l, E, n, F, G, H int32
	var I, J, K int32
	u = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 1
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	if l1 == u {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[5]))
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = x + y<<3
	z = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if 4294967247 < uint32(z+-6457) {
		goto d
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 190067
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l0
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 190069
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[5]))
	B = *(*int32)(unsafe.Add(b, uint32(f)))
	C = *(*int32)(unsafe.Add(b, uint32(A+B<<3)+120))
	m.T0[C].(func(*base.Module, int32, int32))(m, f, l1)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
e:
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[0])) = J
	m.G0 = c + 32
	return
a:
	Fn22909(m)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 190070
	a = *(*int32)(unsafe.Add(b, uint32(o)+16))
	h = -28
	d = -2
	i = -4
	e = -8
	j = -6
	p = -16
	q = -24
	g = -14
	k = -12
	r = -22
	s = -10
	t = -20
	if base.B2i32(uint32(a+-1415) < 6904)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(h))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(i)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < uint32(e))&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5079) < 4294967238)&base.B2i32(uint32(a+-5109) < uint32(h)))&(base.B2i32(uint32(a+-5607) < 4294966800)&base.B2i32(uint32(a+-5703) < 4294967202))&(base.B2i32(uint32(a+-5711) < uint32(d))&base.B2i32(uint32(a+-5717) < uint32(d)))&(base.B2i32(uint32(a+-5725) < uint32(d))&base.B2i32(uint32(a+-5771) < 4294967254))&(base.B2i32(uint32(a+-6003) < 4294967148)&base.B2i32(uint32(a+-6061) < 4294967240))&(base.B2i32(uint32(a+-6409) < 4294966952)&base.B2i32(uint32(a+-6521) < 4294967232))&(base.B2i32(uint32(a+-6529) < uint32(j))&base.B2i32(uint32(a+-6637) < 4294967190))&(base.B2i32(uint32(a+-6655) < uint32(p))&base.B2i32(uint32(a+-6707) < 4294967246))&(base.B2i32(uint32(a+-6763) < 4294967250)&base.B2i32(uint32(a+-6793) < uint32(q)))&(base.B2i32(uint32(a+-6803) < uint32(e))&base.B2i32(uint32(a+-6819) < uint32(g)))&(base.B2i32(uint32(a+-6835) < uint32(k))&base.B2i32(uint32(a+-6857) < 4294967278))&(base.B2i32(uint32(a+-6873) < uint32(g))&base.B2i32(uint32(a+-6901) < uint32(r)))&(base.B2i32(uint32(a+-6915) < uint32(s))&base.B2i32(uint32(a+-6925) < uint32(d)))&(base.B2i32(uint32(a+-6955) < uint32(h))&base.B2i32(uint32(a+-7069) < 4294967226))&(base.B2i32(uint32(a+-7073) < uint32(d))&base.B2i32(uint32(a+-7079) < uint32(i)))&(base.B2i32(uint32(a+-7083) < uint32(d))&base.B2i32(uint32(a+-7088) < 4294967293))&(base.B2i32(uint32(a+-7117) < 4294967271)&base.B2i32(uint32(a+-7191) < 4294967266))&(base.B2i32(uint32(a+-7203) < uint32(e))&base.B2i32(uint32(a+-7211) < uint32(d)))&(base.B2i32(uint32(a+-7221) < uint32(e))&base.B2i32(uint32(a+-7247) < uint32(q)))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(t)))&(base.B2i32(uint32(a+-7377) < uint32(k))&base.B2i32(uint32(a+-7391) < uint32(i)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(s)))&(base.B2i32(uint32(a+-7455) < uint32(j))&base.B2i32(uint32(a+-7483) < uint32(r)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7671) < uint32(j)))&(base.B2i32(uint32(a+-7689) < uint32(e))&base.B2i32(uint32(a+-7707) < uint32(p)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7727) < uint32(e)))&(base.B2i32(uint32(a+-7741) < uint32(k))&base.B2i32(uint32(a+-7797) < uint32(t)))&(base.B2i32(uint32(a+-7813) < uint32(g))&base.B2i32(uint32(a+-7817) < uint32(d)))&(base.B2i32(uint32(a+-7833) < uint32(g))&base.B2i32(uint32(a+-7959) < uint32(e)))&(base.B2i32(uint32(a+-8039) < 4294967218)&base.B2i32(uint32(a+-8043) < uint32(d)))&(base.B2i32(uint32(a+-8307) < 4294967034)&base.B2i32(uint32(a+-8317) < uint32(e)))&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 190072
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	n = l1
g:
	F = *(*int32)(unsafe.Add(b, _consts[5]))
	G = *(*int32)(unsafe.Add(b, uint32(n)))
	H = *(*int32)(unsafe.Add(b, uint32(F+G<<3)+148))
	m.T0[H].(func(*base.Module, int32, int32))(m, n, l0)
	b = m.M
	I = m.ExcPending
	if I == 0 {
		goto e
	}
b:
	return
f:
	l = Fn25607(m)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 190072
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l
	if l == 0 {
		goto a
	}
	n = l
	goto g
}
func Fn17184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, f, d, p, q, e, r, s, g, t, u, v int32
	var h, i, j, w, x, y, z int32
	var k int64
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 650227983843333
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151394
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151395
	p = Fn25510(m, 83283184)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = Fn22907(m, p, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = base.I32_div_s(e-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = s
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	j = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151397
	if f == g {
		goto b
	}
	w = Fn18014(m, f, e, j, 0, i, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn17186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, g, o, h, c, d, p, i, q, r, s, e, f, t int32
	var j, u, v, w, x, y, z, A, B, k, C int32
	_, _ = l, r
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		k = g
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151384
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	d = Fn16988(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151386
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	i = Fn16975(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151387
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	r = Fn17184(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151389
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn16989(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151391
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	j = Fn16975(m, f, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151392
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	v = Fn15555(m, i, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = B
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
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
func Fn17243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, b, h, i, c, j, k, e, l, n, o, p, q, f, r int32
	var s, t, u, v, w, x, y, z int32
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151456
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l2 == d {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	e = 2048
	l = base.I32_div_s(l0-k, e)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = base.I32_div_s(l0-o, e)
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151459
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 650515746652161
	if l1 == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = Fn17290(m, l3, base.F64_convert_i32_s(r))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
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
b:
	return
}
func Fn17637(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, d, p, f, e, g, h, q, r, s int32
	var t, i, u, v, w, x int32
	_ = s
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47428
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47429
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47430
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47431
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	d = Fn1707(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47432
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f < 1 {
		goto c
	}
	e = (d + 13) & -2
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47433
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32((h&65503+-91)&65535) < 65510 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47435
	q = Fn1917(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn1586(m, c, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	i = g + -1
	if i != 0 {
		e = e + 2
		g = i
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47436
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
func Fn17843(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, e, o, p, q, r int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156264
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83039216)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156266
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156267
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156268
	e = Fn22911(m, 83119296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156269
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(l5, l3)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(l4, l2)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156271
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
func Fn17848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, c, o, d, p, e, q, r int32
	var f, s float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156429
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = Fn17847(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156430
	k = Fn17844(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[108]))
	if k != n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156431
	c = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156432
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156433
	if l0 == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156434
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(s, float64(0))
	e = c
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return e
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156435
	d = Fn22911(m, 83102656)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156436
	if l0 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156437
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = float64(0)
	e = d
	goto d
}
func Fn18102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, e, p, q, r, s int32
	var f, t, u, v, w, x, y, z, A int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 82842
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
	if uint32(k+-1429) < 50 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82843
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82844
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	e = Fn15667(m, l3, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82846
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[110]))
	r = Fn1736(m, e, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82848
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == f {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+368))
	m.T0[v].(func(*base.Module, int32, int32))(m, c, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 82849
	x = Fn8460(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn18213(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, h, c, i, f, j, k, r, l, s, n, g int32
	var d, t, u, v, w, x, y, z, A int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 185392263331843
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	e = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l0 == o {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 1 {
		g = e
		goto c
	}
	c = e
	i = h
	f = (l0 + 15) & -4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43166
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43167
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn18010(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if c == 0 {
		goto b
	}
	l = Fn18011(m, c, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	n = i + -1
	if n != 0 {
		c = l
		i = n
		f = f + 4
		goto d
	}
	g = l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43170
	d = Fn22911(m, 83308112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[112]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(d-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return d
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
func Fn18317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, e, h, c, i, f, j, k, r, l, s, n, g int32
	var d, t, u, v, w, x, y, z, A int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 185869004701699
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l1 == o {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 1 {
		g = e
		goto c
	}
	c = e
	i = h
	f = (l1 + 15) & -4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43277
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43278
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn18010(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43280
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if c == 0 {
		goto b
	}
	l = Fn18011(m, c, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	n = i + -1
	if n != 0 {
		c = l
		i = n
		f = f + 4
		goto d
	}
	g = l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43281
	d = Fn22911(m, 83308112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(d-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return d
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
func Fn18384(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, j, b, k, e, c, d, l, n, o, p, q, r, f, h, s int32
	var t, u, i, v, w, x, y, z, A int32
	_ = t
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 393925810454530
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91719
	d = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91720
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91722
	n = Fn1709(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn1571(m, d, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91723
	q = Fn1709(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 1 {
		goto c
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91724
	h = Fn1702(m, c, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 9 < uint32(h+-48) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91725
	t = Fn1586(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91723
	i = f + 1
	v = Fn1709(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i < v {
		f = i
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91726
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = Fn1573(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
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
func Fn18419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, e, c, o, p, q, d, r, s, t, u, h, v int32
	var f, i, g, w, x, y, j, z, A int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 609082197147651
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == k {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141814
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141815
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p < q {
		goto e
	}
	j = 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
c:
	j = f
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141816
	d = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141818
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-6313) {
		f = d
		goto g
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
	f = h
g:
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141819
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	g = Fn3705(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 141821
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	x = Fn4267(m, g, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn18641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, i, b, j, f, c, k, l, n, d, o, e, h, p, q, r int32
	var s, t, u, v, w int32
	var x, y float64
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 821665898430466
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191311
	c = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+164))
	d = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191312
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191313
	if l2 == 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(e)+32))
	y = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191314
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	h = Fn13603(m, l2, base.F64_neg(y), base.F64_neg(x))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191316
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
a:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn18735(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var s, t, b, u, q, v, f, w, x, i, y, z, g, A, B, h int32
	var C, D, E, F, G, H int32
	var I, J, c, K, j, k, L, N, O, P, d, Q, l, n, R, S float64
	var T, U, e, r float64
	var o, p int64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 810907005353987
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	f = Fn22911(m, 83324240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188805
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 != 0 {
		goto d
	}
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
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188806
	I = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	J = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	i = Fn22911(m, 83102656)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = base.F64_add(base.F64_add(l2, float64(-1.5707963267948966)), float64(1.5707963267948966))
	z = m.G0
	g = z - 16
	m.G0 = g
	o = int64(uint64(base.I64_reinterpret_f64(c))>>32) & 2147483647
	if 1072243195 < uint64(o) {
		goto e
	}
	if uint64(o) < 1045430272 {
		d = c
		goto a
	}
	K = Fn25647(m, c, float64(0), 0)
	a = m.M
	d = K
a:
	m.G0 = g + 16
	B = m.G0
	h = B - 16
	m.G0 = h
	p = int64(uint64(base.I64_reinterpret_f64(c))>>32) & 2147483647
	if 1072243195 < uint64(p) {
		goto f
	}
	if uint64(p) < 1044816030 {
		e = float64(1)
		goto b
	}
	Q = Fn25648(m, c, float64(0))
	a = m.M
	e = Q
b:
	m.G0 = h + 16
	r = float64(6)
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_sub(J, base.F64_mul(d, r))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_sub(I, base.F64_mul(e, r))
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = base.I32_div_s(f-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(v)
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return f
e:
	if 2146435071 < uint64(o) {
		goto g
	}
	A = Fn25643(m, c, g)
	a = m.M
	j = *(*float64)(unsafe.Add(a, uint32(g)+8))
	k = *(*float64)(unsafe.Add(a, uint32(g)))
	switch A & 3 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	}
	L = Fn25647(m, k, j, 1)
	a = m.M
	d = L
	goto a
g:
	d = base.F64_sub(c, c)
	goto a
j:
	P = Fn25648(m, k, j)
	a = m.M
	d = base.F64_neg(P)
	goto a
i:
	O = Fn25647(m, k, j, 1)
	a = m.M
	d = base.F64_neg(O)
	goto a
h:
	N = Fn25648(m, k, j)
	a = m.M
	d = N
	goto a
f:
	if 2146435071 < uint64(p) {
		goto k
	}
	C = Fn25643(m, c, h)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(h)+8))
	n = *(*float64)(unsafe.Add(a, uint32(h)))
	switch C & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	R = Fn25648(m, n, l)
	a = m.M
	e = R
	goto b
k:
	e = base.F64_sub(c, c)
	goto b
n:
	U = Fn25647(m, n, l, 1)
	a = m.M
	e = U
	goto b
m:
	T = Fn25648(m, n, l)
	a = m.M
	e = base.F64_neg(T)
	goto b
l:
	S = Fn25647(m, n, l, 1)
	a = m.M
	e = base.F64_neg(S)
	goto b
}
func Fn18738(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188808
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83324504)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4618441417868443648
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188809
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
	g = float64(-6)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(f, g)
	h = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(h, g)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188810
	d = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188811
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = f
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(l2, float64(-1.5707963267948966))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return c
}
func Fn19370(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, o, p, q, r, s, t int32
	var e, u, f, v, w, x int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18769
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83402192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn20327(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18771
	Fn19371(m, l0, c, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18773
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+116))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return c
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18774
	e = Fn22911(m, 83355544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18775
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn19355(m, e, v, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19526(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, g, n, c, o, p, q, d, r, e, s int32
	var h, t, u, v, w, x, y int32
	_, _ = i, t
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 19364
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[114]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = f | 1
	Fn19510(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19365
	g = Fn19527(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19366
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19367
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19368
	q = *(*int32)(unsafe.Add(a, _consts[115]))
	d = Fn1572(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19372
	if e == h {
		goto b
	}
	t = Fn1586(m, e, 41)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 19373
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
func Fn19675(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, c, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, d, A int32
	_, _ = p, r
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17115
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	h = *(*int32)(unsafe.Add(a, _consts[116]))
	i = Fn1952(m, l0, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17117
	k = Fn1709(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17118
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17120
	p = Fn1586(m, c, 36)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17121
	r = Fn1572(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17122
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return d
b:
	d = 0
	goto c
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17123
	v = Fn1709(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17124
	x = Fn1703(m, l0, 1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = x
		goto c
	}
a:
	return 0
}
func Fn19735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, b, h, c, i, j, f, k, l, n, o, p, q, r, s int32
	var t, d, u, v, w, x int32
	_ = i
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67572720467970
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15734
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15735
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = Fn19315(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15736
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	l = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if l&1 != 0 {
		goto c
	}
	Fn19339(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	if f != o {
		goto d
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, _consts[119]))
	if q == r {
		goto e
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15737
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83355544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15738
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn19355(m, d, v, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15739
	Fn22925(m, d)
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
func Fn19745(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, g, l, d, n, o, c, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	_, _, _, _ = r, t, v, x
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 64566243360771
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Fn1583(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15034
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15035
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15036
	c = Fn1572(m, d, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15037
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15038
	r = Fn1586(m, c, 47)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15039
	t = Fn1626(m, c, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15040
	v = Fn1586(m, c, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15041
	x = Fn1572(m, c, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15042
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
}
func Fn19894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, c, p, q, r, s, f, t, g int32
	var h, u, d, v, w, x, y, z, A, B, C int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13708
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l4 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13709
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	c = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l4, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13712
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-1775) < 2 {
		g = c
		goto c
	}
	f = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = f
c:
	h = Fn19924(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13713
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = Fn22911(m, 83235008)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13714
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn16322(m, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13715
	x = Fn16327(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = Fn19926(m, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn20713(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, c, o, e, p, q, r, f, s int32
	var t, u, g, v, w, x, y, z, A, B, C int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89719
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = Fn22911(m, 83201928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89720
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	l = Fn25510(m, 83183456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89721
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn22911(m, 83202184)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89722
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	q = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn15622(m, e, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(f)
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89723
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	v = Fn20671(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89724
	Fn15239(m, d, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn20867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, n, c, f, d, o, p, q, g, h, i, r, s, t int32
	var j, k, u, v, w, x int32
	_ = p
	e = 0
	l = m.G0
	b = l - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 756859136901124
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176221
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn12457(m, f, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176222
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 756854841933826
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = Fn13355(m, h, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176224
	j = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if d == s {
		goto b
	}
	u = Fn12499(m, d, i, j, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 64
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
func Fn20874(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, e, o, p, q, r int32
	var s, t, u int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 180518
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83039216)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180519
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180520
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180521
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180522
	e = Fn22911(m, 83119296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180523
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(l5, l3)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(l4, l2)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180525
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
func Fn21128(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, f, g, o, e, p, c, q, r, s, t, h, i int32
	var j, u, v, w, x, d, y, z int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 29100
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[123]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = g | 1
	Fn21129(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29101
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	e = Fn1709(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e < 1 {
		d = 0
		goto b
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29104
	q = Fn1702(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn1936(m, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	h = c + 1
	if e != h {
		c = h
		goto e
	}
	d = 0
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return d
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29105
	i = 0
	j = Fn1702(m, l0, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == 92 {
		goto g
	}
	if j != 64 {
		d = i
		goto b
	}
g:
	if e <= c+6 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29106
	v = *(*int32)(unsafe.Add(a, _consts[124]))
	w = Fn2168(m, l0, c+1, v, 0, 5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = base.B2i32(w != 0)
	goto b
}
func Fn21333(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, c, p, q, r, s, t int32
	var u, e, v, w, f, x, y, z, A int32
	_, _ = n, x
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 42430
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn21369(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42431
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42432
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = Fn3624(m, d, l+-1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42433
	c = Fn22911(m, 83448696)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[125]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42435
	e = Fn21368(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42437
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	Fn21348(m, e, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42439
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	x = Fn3413(m, f, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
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
a:
	return
}
func Fn21369(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, l, b, n, c, i, d, o, p, q, r, s, j, t, e, u int32
	var v, w, x, k, y, f, z, A, B, h, C, D int32
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182278412042242
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i < 2 {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42441
	d = Fn3618(m, c, i+-2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-2517) {
		e = d
		goto d
	}
	j = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	e = j
d:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, _consts[126]))
	if u != v {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42445
	w = Fn21354(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = Fn21350(m, e, w+-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42446
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42447
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = Fn3618(m, f, z+-1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = base.B2i32(k == A)
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return h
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
func Fn21404(m *base.Module) {
	a := m.M
	var e, h, b, f, i, g, j, k, c, l, n, o, d, p, q, r int32
	var s, t, u, v, w, x int32
	_ = s
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	f = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91141
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	g = *(*int32)(unsafe.Add(a, _consts[129]))
	if g&f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = g | 1
	Fn21404(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[131])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91142
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91143
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91144
	o = *(*int32)(unsafe.Add(a, _consts[132]))
	d = Fn1572(m, c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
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
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[130]))
	s = Fn1572(m, d, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91147
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = v
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
}
func Fn21589(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32) {
	a := m.M
	var k, l, b, n, c, o, p, d, q, e, r, f, s, g, t, u int32
	var h, v, i, w, x, j, y, z, A, B, C int32
	_, _ = k, A
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 403838594973697
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
b:
	p = *(*int32)(unsafe.Add(a, _consts[134]))
	d = Fn21519(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94028
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn21524(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94030
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn21517(m, e, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn21524(m, f, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94034
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = *(*int32)(unsafe.Add(a, _consts[135]))
	h = Fn21519(m, g, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94036
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn21524(m, h, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94038
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	x = *(*int32)(unsafe.Add(a, _consts[136]))
	j = Fn21519(m, i, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94040
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = Fn21517(m, j, z)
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
}
func Fn21622(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, l, n, f, c, d, o, g, p, q, r, s, t int32
	var e, u, v, h, w, x, y, z int32
	_, _ = i, r
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if l != 0 {
		goto c
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(n)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94411
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94413
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	g = Fn21519(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94415
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = Fn21517(m, g, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94416
	e = Fn22911(m, 83454928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94417
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	v = *(*int32)(unsafe.Add(a, _consts[137]))
	h = Fn21408(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1605(m, e, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94419
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
	return
}
func Fn22132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, n, c, d, g, o, e, h, p, q, r int32
	var s, t, u int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 212181
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, _consts[139]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = f | 1
	Fn21965(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212182
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212183
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n <= 0 {
		goto a
	}
	c = (l1 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212184
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212185
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if d < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212187
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = o + 1
	if e < 0 {
		goto a
	}
	if uint32(g) <= uint32(e) {
		goto a
	}
	h = l0 + 12
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h+d))))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 212188
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h+e))))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 2
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return q | p<<8
b:
	return 0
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
}
func Fn22148(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, p, b, q, c, r, d, s, t, e, u, h, v, i, w, f int32
	var x, y, z, j, k, l, A, n, B, o, C, D int32
	g = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 908033395785730
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211419
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = Fn4123(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211420
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211421
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t != 0 {
		goto d
	}
	o = -1
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211422
	e = Fn4138(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211425
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	i = v << 3
	w = *(*int32)(unsafe.Add(a, uint32(h+i)+16))
	if 4294967263 < uint32(w+-8277) {
		j = e
		k = h
		l = i
		goto f
	}
	f = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	j = f
	k = z
	l = y << 3
f:
	A = *(*int32)(unsafe.Add(a, uint32(k+l)+112))
	n = m.T0[A].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	o = n
	goto e
}
func Fn22224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, f, l, n, c, o, p, g, q, d, e, r, h int32
	var s, t, u, v, w int32
	_, _, _ = i, o, t
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200533
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[140]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = f | 1
	Fn22188(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200535
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == n {
		goto b
	}
	o = Fn3462(m, c, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200536
	g = *(*int32)(unsafe.Add(a, _consts[142]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = g | 1
	Fn22184(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200537
	d = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 83488128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200538
	h = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22183(m, e, h, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200540
	if d == 0 {
		goto b
	}
	t = Fn3462(m, d, l0, e)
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
func Fn22327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, d, o, p, f, q, g, h, r int32
	var s, t, u, v, w, x int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198235
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198236
	c = Fn22911(m, 83486848)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198237
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198239
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198240
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198241
		g = *(*int32)(unsafe.Add(a, uint32(d)+20))
		h = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		r = *(*int32)(unsafe.Add(a, _consts[0]))
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(h)
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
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
func Fn22343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, c, p, f, q, r, h, s, i, e, t int32
	var u, j, d, v, w, x, y, z, A, B, C int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197346
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197347
	c = Fn22911(m, 83497824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197348
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 83494752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197350
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197351
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22521(m, f, l0, h, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197352
		i = *(*int32)(unsafe.Add(a, uint32(f)+20))
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
		t = 1
		u = m.G0
		j = 16
		d = u - j
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 892352470188032
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		Fn21852(m, c)
		a = m.M
		*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
		w = *(*int32)(unsafe.Add(a, _consts[3]))
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = base.I32_div_s(c-x, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(t)
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = d + j
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return c
	}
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
func Fn22344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, g, p, c, q, e, r, s, h, t, i, f, j int32
	var u, k, d, v, w, x, y, z, A, B, C int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197353
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = g | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197354
	c = Fn22911(m, 83497824)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197355
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83494752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197356
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197357
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197358
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197359
		i = *(*int32)(unsafe.Add(a, uint32(e)+20))
		f = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
		j = 1
		u = m.G0
		k = 16
		d = u - k
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 892352470188032
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		Fn21852(m, c)
		a = m.M
		*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(f)
		w = *(*int32)(unsafe.Add(a, _consts[3]))
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = base.I32_div_s(c-x, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(f)
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(j)
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = d + k
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return c
	}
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
func Fn22345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, g, p, c, q, e, r, s, h, t, i, f, j int32
	var u, k, d, v, w, x, y, z, A, B, C int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197360
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = g | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197361
	c = Fn22911(m, 83497824)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197362
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83494752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197364
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197365
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197366
		i = *(*int32)(unsafe.Add(a, uint32(e)+20))
		f = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
		j = 1
		u = m.G0
		k = 16
		d = u - k
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 892356765155328
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		Fn21852(m, c)
		a = m.M
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(f)
		w = *(*int32)(unsafe.Add(a, _consts[3]))
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = base.I32_div_s(c-x, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(f)
		*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = d + k
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return c
	}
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
func Fn22346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, c, p, f, q, r, h, s, i, e, t int32
	var j, d, u, v, w, x, y, z, A, B int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197367
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197368
	c = Fn22911(m, 83497824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197369
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 83494752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197371
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197372
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22521(m, f, l0, h, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197373
		i = *(*int32)(unsafe.Add(a, uint32(f)+20))
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
		t = m.G0
		j = 16
		d = t - j
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 892352470188032
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, uint32(d))) = u
		Fn21852(m, c)
		a = m.M
		*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = base.I32_div_s(c-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(e)
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = d + j
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
func Fn22347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, c, p, f, q, r, h, s, i, e, t int32
	var u, j, d, v, w, x, y, z, A, B, C int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197374
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197375
	c = Fn22911(m, 83497824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197376
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 83494752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197377
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197378
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197379
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22521(m, f, l0, h, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197380
		i = *(*int32)(unsafe.Add(a, uint32(f)+20))
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
		t = 1
		u = m.G0
		j = 16
		d = u - j
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 892352470188032
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		Fn21852(m, c)
		a = m.M
		*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
		w = *(*int32)(unsafe.Add(a, _consts[3]))
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = base.I32_div_s(c-x, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(e)
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = d + j
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return c
	}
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
func Fn22348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, c, p, f, q, r, h, s, i, e, t int32
	var j, d, u, v, w, x, y, z, A, B, C int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197381
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197382
	c = Fn22911(m, 83497824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197383
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 83494752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197384
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197385
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197386
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22521(m, f, l0, h, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197387
		i = *(*int32)(unsafe.Add(a, uint32(f)+20))
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
		t = m.G0
		j = 16
		d = t - j
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 892356765155328
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, uint32(d))) = u
		Fn21852(m, c)
		a = m.M
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(e)
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = base.I32_div_s(c-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(e)
		y = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(y)
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = d + j
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return c
	}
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
func Fn22358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, c, p, e, q, r, h, s, i, f, t int32
	var j, d, u, v, w, x, y, z, A, B int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197508
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197509
	c = Fn22911(m, 83492704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197510
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83494752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197512
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197513
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197514
		i = *(*int32)(unsafe.Add(a, uint32(e)+20))
		f = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
		t = m.G0
		j = 16
		d = t - j
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 893009600184320
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, uint32(d))) = u
		Fn21852(m, c)
		a = m.M
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = base.I32_div_s(c-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = d + j
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
func Fn22359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, c, p, e, q, r, h, s, i, f, t int32
	var j, d, u, v, w, x, y, z, A, B int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197515
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197516
	c = Fn22911(m, 83498848)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197517
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83494752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197518
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197519
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197520
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197521
		i = *(*int32)(unsafe.Add(a, uint32(e)+20))
		f = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
		t = m.G0
		j = 16
		d = t - j
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 893061139791872
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, uint32(d))) = u
		Fn21852(m, c)
		a = m.M
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = base.I32_div_s(c-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = d + j
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
func Fn22361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, d, o, p, f, q, g, h, r int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197529
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197530
	c = Fn22911(m, 83498336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197531
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197532
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197534
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197535
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = 6
	Fn22541(m, c, h, h, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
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
func Fn22362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, n, d, o, p, g, q, h, e, r int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197536
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[145]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = f | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197537
	c = Fn22911(m, 83498336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197538
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197539
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197540
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197541
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22521(m, d, l0, g, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197542
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22541(m, c, e, e, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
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
func Fn22363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, d, o, p, f, q, g, h, r int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197543
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197544
	c = Fn22911(m, 83498336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197545
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197546
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197548
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197549
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = 3
	Fn22541(m, c, h, h, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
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
func Fn22364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, d, o, p, f, q, g, h, r int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197550
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197551
	c = Fn22911(m, 83498336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197552
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197553
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197554
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197555
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197556
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = 7
	Fn22541(m, c, h, h, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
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
func Fn22365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, d, o, p, f, q, g, h, r int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197557
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197558
	c = Fn22911(m, 83498336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197559
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197560
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197561
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197562
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197563
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = 2
	Fn22541(m, c, h, h, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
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
func Fn22366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, d, o, p, f, q, g, h, r int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197564
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197565
	c = Fn22911(m, 83498336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197566
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197568
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197569
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197570
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = 4
	Fn22541(m, c, h, h, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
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
func Fn22367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, d, o, p, f, q, g, h, r int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197571
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197572
	c = Fn22911(m, 83498336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197573
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197574
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197575
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197576
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197577
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = 5
	Fn22541(m, c, h, h, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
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
func Fn22399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198075
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198076
	c = Fn22911(m, 83480720)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198077
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198078
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198079
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198080
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198081
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22067(m, c, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return c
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
func Fn22409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, d, o, p, f, q, g, h, r int32
	var s, t, u, v, w, x int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198182
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198183
	c = Fn22911(m, 83474392)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198184
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198185
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198186
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198187
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198188
		g = *(*int32)(unsafe.Add(a, uint32(d)+20))
		h = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		r = *(*int32)(unsafe.Add(a, _consts[0]))
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(h)
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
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
func Fn22434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198497
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198498
	c = Fn22911(m, 83501408)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198499
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198501
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198502
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22520(m, d, l0, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198503
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22067(m, c, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return c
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
func Fn22435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198504
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198505
	c = Fn22911(m, 83491912)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198506
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198507
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198508
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198509
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22520(m, d, l0, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198510
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22067(m, c, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return c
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
func Fn22436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198511
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198512
	c = Fn22911(m, 83480976)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198513
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198514
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198515
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198516
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22520(m, d, l0, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198517
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22067(m, c, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = r
		m.G0 = b + 32
		return c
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
func Fn22437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, n, d, o, p, g, q, h, e, r int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198280
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[145]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = f | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198281
	c = Fn22911(m, 83493728)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198282
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198284
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198285
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22521(m, d, l0, g, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198286
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	e = 1
	Fn22286(m, c, h, e, e, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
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
func Fn22438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, n, d, o, p, g, q, h, e, r int32
	var s, t, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198266
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[145]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = f | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198267
	c = Fn22911(m, 83493728)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198268
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198269
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198270
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198271
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22521(m, d, l0, g, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198272
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22286(m, c, h, 1, e, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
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
func Fn22439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, h, i int32
	var s, t, u, v int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198273
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198274
	c = Fn22911(m, 83493728)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198275
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198277
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198278
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198279
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	i = 1
	Fn22286(m, c, g, h, i, i)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return c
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
func Fn22440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, c, l, d, n, o, p, g, q, r, e int32
	var s, t, u int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 196794
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	f = *(*int32)(unsafe.Add(a, _consts[145]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = f | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196795
	c = Fn22911(m, 83495008)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196796
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn22558(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196798
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22525(m, c, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196799
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22526(m, c, 1, float32(0.6))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196800
	e = Fn22911(m, 83495264)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn22542(m, e, c, 0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return e
	}
a:
	return 0
}
func Fn22441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, c, l, d, n, o, p, g, q, r, e int32
	var s, t, u int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 196802
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	f = *(*int32)(unsafe.Add(a, _consts[145]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = f | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196803
	c = Fn22911(m, 83495008)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196804
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196805
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	Fn22558(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196806
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22525(m, c, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22526(m, c, 1, float32(0.6))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196808
	e = Fn22911(m, 83495264)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 196809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn22542(m, e, c, 0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		m.G0 = b + 32
		return e
	}
a:
	return 0
}
func Fn22616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, i, b, j, k, l, n, d, o, p, e, q, r, s int32
	var t, u, v, w int32
	var f, x int64
	var y, z, A float32
	_ = g
	g = 0
	f = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 907792877617156
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	b = Fn22911(m, 83509648)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9187343244130779135
	*(*float32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	e = 2048
	q = base.I32_div_s(b-p, e)
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4575657221408423937
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = base.I32_div_s(b-t, e)
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	z = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	*(*float32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*float32)(unsafe.Add(a, uint32(l0)+48))
	*(*float32)(unsafe.Add(a, uint32(b)+48)) = A
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	m.G0 = c + 32
	return b
}
func Fn22892(m *base.Module) {
	a := m.M
	var n, o, b, p, e, q, r, s, t, c, u, h, i, f, d, v int32
	var g, j, w, x, k, y, z int32
	var l int64
	_, _ = n, w
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 3921305141252
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	e = Fn22911(m, 82645600)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 914
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn3393(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 915
	s = Fn25510(m, 83514016)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn22907(m, s, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 916
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h < 1 {
		goto c
	}
	i = h
	f = (c + 15) & -4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 917
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 918
	if d == v {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if g == 0 {
		goto b
	}
	w = Fn3462(m, g, j, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = i + -1
	if k != 0 {
		i = k
		f = f + 4
		goto d
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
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
func Fn23070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, b, C, D, E, h, i, c, F, j, k, e, G, l, n int32
	var H, I, o, p, q, J, r, s, f, K, t, u, L, N, v, w int32
	var x, O, y, P, d, z, Q, R, S, T, g, U, V int32
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16821
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	if l1 == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16822
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	D = Fn1708(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		g = l1
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[149]))
	if h != 0 {
		c = h
		goto i
	}
	i = 83564392
	*(*int32)(unsafe.Add(a, _consts[149])) = i
	c = i
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16824
	F = Fn25614(m, l0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j < 1 {
		goto d
	}
	k = j
	e = 0
j:
	G = base.I32_rem_u_s(F+e, k)
	l = c + 4 + G<<3
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = Fn25615(m, H, l0)
	a = m.M
	if I != 0 {
		goto k
	}
	o = e + 1
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p <= o {
		goto d
	}
	k = p
	e = o
	goto j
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
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return g
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16827
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16828
	z = Fn1729(m, d, 95)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if z < 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16829
	R = Fn1703(m, d, z+1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	goto c
g:
	if q == 0 {
		d = l0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16826
	J = Fn25614(m, l0)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r < 1 {
		goto e
	}
	s = r
	f = 0
m:
	K = base.I32_rem_u_s(J+f, s)
	t = c + 4 + K<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = Fn25615(m, L, l0)
	a = m.M
	if N != 0 {
		goto n
	}
	v = f + 1
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w <= v {
		goto e
	}
	s = w
	f = v
	goto m
d:
	q = 0
	goto g
k:
	q = l
	goto g
o:
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	d = P
	goto f
h:
	O = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = *(*int32)(unsafe.Add(a, uint32(O)))
	if y != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16827
	goto b
e:
	x = 0
	goto h
n:
	x = t
	goto h
l:
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	g = T
	goto c
}
func Fn23430(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, d, k, c, l, n, o, p, q, r, s int32
	var t, u, v, w, e, x, y, z, A, B, C, D int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33660
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = Fn25510(m, 82571160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = Fn22907(m, i, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = (d + 15) & -4
	l = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	w = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33661
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 82646704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33662
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[3]))
		B = *(*int32)(unsafe.Add(a, _consts[4]))
		C = base.I32_div_s(d-B, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
		D = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn23583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, d, e, f, o, p, q, r, g int32
	var s, t, u int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36652
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, _consts[154]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = c | 1
	Fn23481(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36653
	l = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn23484(m, l, l2, 0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36654
	if l2 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36655
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if d <= 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36656
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn24344(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36657
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36658
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	p = Fn23828(m, l1, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return g
a:
	return 0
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
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	g = r
	goto f
}
func Fn23613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, d, p, e, f, g, h, i, q, r int32
	var s, t, u, v, w int32
	_ = s
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37090
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, _consts[154]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = c | 1
	Fn23481(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37091
	o = *(*int32)(unsafe.Add(a, _consts[156]))
	d = 2
	Fn23484(m, o, l2, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37092
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37093
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e <= 0 {
		goto b
	}
	f = (l2 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37095
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn23494(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37096
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn24483(m, g, i)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		u = *(*int32)(unsafe.Add(a, _consts[157]))
		m.G0 = b + 32
		return u
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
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
}
func Fn24122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, f, o, p, c, q, g, r, d, s, t int32
	var u, v, w, e, h, x, y, z, A, B, C int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39796
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39797
	f = 0
	o = *(*int32)(unsafe.Add(a, _consts[159]))
	Fn24093(m, l2, f, f, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39798
	c = Fn22911(m, 83708496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39799
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39800
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r <= g {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39802
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		e = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-2531) {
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
	h = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return c
a:
	return 0
e:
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
func Fn24132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, f, n, o, c, p, g, q, d, r, s int32
	var t, u, v, e, w, x, y, z, A, B, C int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39803
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if k&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39804
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[160]))
	Fn24093(m, l2, f, f, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39805
	c = Fn22911(m, 83708496)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39806
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39807
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q <= g {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39809
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		e = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-2531) {
		e = d
		goto b
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
b:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return c
a:
	return 0
e:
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
func Fn24135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, f, n, o, c, p, g, q, d, r, s int32
	var t, u, v, e, w, x, y, z, A, B, C int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39810
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if k&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39811
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[161]))
	Fn24093(m, l2, f, f, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39812
	c = Fn22911(m, 83708496)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39813
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39814
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q <= g {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39816
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		e = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-2531) {
		e = d
		goto b
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
b:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return c
a:
	return 0
e:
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
func Fn24140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, b, i, j, c, k, l, f, n, o, p, d, g, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = q
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26468
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	Fn2270(m, l0, e, e, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26469
	c = Fn22911(m, 82646704)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26470
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3419(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26471
	if l1 == f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26473
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	q = Fn3482(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+36))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	x = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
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
func Fn24468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, g, d, h, c, n, o, e, p, q, r, s, i, t int32
	var f, u, j, v, w int32
	_ = r
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	d = l0>>31&l1 + l0
	if d < k {
		goto c
	}
	if d < l1 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31133
	h = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31134
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31135
	e = Fn1572(m, c, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31137
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[163]))
	r = Fn1572(m, e, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31138
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	f = Fn24163(m, h, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31141
	if f == j {
		goto b
	}
	Fn22925(m, f)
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn24595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, f, d, g, c, h, p, q, r, s, t, e int32
	var i, u, j, v, w, x, y, z int32
	_ = w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 171876001251331
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l2 == k {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o < 2 {
		goto d
	}
	f = (l2 + 15) & -4
	d = f + 4
	g = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40019
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40020
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = 0
	if c == h {
		e = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967293 < uint32(r+-2657) {
		e = c
		goto b
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40021
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40022
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn24546(m, l1, e, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40018
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	j = g + 1
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j < v {
		d = d + 4
		g = j
		goto e
	}
d:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	y = *(*int32)(unsafe.Add(a, _consts[157]))
	m.G0 = b + 32
	return y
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
func Fn25094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, N, O, f, t, P, Q, u, g, R, S, T, U, v, c int32
	var V, w, x, W, h, o, i, y, k, l, X, d, z, p, q, r int32
	var Y, Z, A, B, C, n, aa, D, E, ab, F, G, ac, j, e, H int32
	var I, s, J, K int32
	L = m.G0
	b = L - 16
	m.G0 = b
	N = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if N&1 != 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if O&1 != 0 {
		goto b
	}
	f = 3
f:
	t = Fn28(m, f, b+8)
	a = m.M
	if t == 0 {
		goto g
	}
	if t != 8 {
		goto c
	}
	P = 1
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(P)
b:
	m.G0 = b + 16
	v = l0 + -1
h:
	c = v + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == 47 {
		v = c
		goto h
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[165]))
	if x == w {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, _consts[166]))
	h = w
	o = x
	i = -1
j:
	y = W + o<<3
	k = *(*int32)(unsafe.Add(a, uint32(y+-8)))
	l = 0
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	if X != 0 {
		l = l + 1
		goto k
	}
	d = l + 0
	if i == -1 {
		goto l
	}
	if uint32(d) <= uint32(h) {
		j = h
		e = i
		goto a
	}
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d != 0 {
		goto m
	}
	if z&255 != 47 {
		goto d
	}
m:
	p = c
	q = k
	r = d
n:
	if r != 0 {
		goto o
	}
	C = 0
p:
	if C != 0 {
		j = h
		e = i
		goto a
	}
	if d == 0 {
		F = z
		goto q
	}
	n = d
r:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1+n))))
	if aa != 47 {
		E = n
		goto s
	}
	D = n + -1
	if D != 0 {
		n = D
		goto r
	}
	E = 0
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	F = ab
q:
	G = F & 255
	if G == 47 {
		goto d
	}
	if G != 0 {
		j = h
		e = i
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ac = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	j = d
	e = ac
a:
	H = o + -1
	if H != 0 {
		h = j
		o = H
		i = e
		goto j
	}
	if e != -1 {
		goto t
	}
i:
	*(*int32)(unsafe.Add(a, _consts[167])) = 44
	return -1
e:
	Fn19(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn19(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Q != 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn83(m, u+1)
	a = m.M
	if g == 0 {
		goto e
	}
	R = Fn29(m, f, g, u)
	a = m.M
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(g+S))) = uint8(T)
	U = Fn25092(m, f, g)
	a = m.M
	if U != 0 {
		goto e
	}
	Fn88(m, g)
	a = m.M
u:
	f = f + 1
	goto f
t:
	I = c + j + -1
v:
	s = I + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if J == 47 {
		I = s
		goto v
	}
	if J != 0 {
		goto w
	}
	K = 68806225
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	return e
y:
	C = B
	goto p
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	A = 1
	B = Z - Y
	if B == 0 {
		p = p + A
		q = q + A
		r = r + -1
		goto n
	}
	goto y
w:
	K = s
	goto x
}
func Fn25128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, g, k, l, n, h, i, o, p, q, c, d, r, s int32
	var t, u, j int32
	a = l1
	if l0 == 0 {
		j = 1
		goto a
	}
	if 127 < uint32(a) {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
a:
	return j
b:
	e = *(*int32)(unsafe.Add(b, _consts[168]))
	if e != 0 {
		g = e
		goto c
	}
	f = 89449904
	*(*int32)(unsafe.Add(b, _consts[168])) = f
	g = f
c:
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[167])) = 25
f:
	j = -1
	goto a
d:
	if 2047 < uint32(a) {
		goto g
	}
	l = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	n = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(n)
	return 2
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
g:
	if uint32(a) < 55296 {
		goto h
	}
	if a&-8192 != 57344 {
		goto i
	}
h:
	h = 63
	i = 128
	o = a&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(o)
	p = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(p)
	q = int32(uint32(a)>>6)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 3
i:
	if !(1048575 < uint32(a+-65536)) {
		c = 63
		d = 128
		r = a&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(r)
		s = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(s)
		t = int32(uint32(a)>>6)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(t)
		u = int32(uint32(a)>>12)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(u)
		return 4
	}
	*(*int32)(unsafe.Add(b, _consts[167])) = 25
	goto f
}
func Fn25351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, b, y, z, A, B, aq, g, h, j, C, D, E, F, p, o int32
	var q, G, H, I, J, r, K, L, s, e, k, l, ar, i, N, O int32
	var P, Q, R, S, T, U, V, as, f, t, at, au, av, c, aw, ax int32
	var ay, az, aA, W, aB, aC, aD, aE, aF, aG, u, aH, X, Y, Z, aI int32
	var aa, v, aJ, aK, w, ab, ac, aL, aM, d, aN, aO, aP, aQ, ad, aR int32
	var aS, ae, aT, aU, aV, aW, af, aX, aY, ag, ah, aZ, ai, x, aj, a0 int32
	var ak, a1, al, am, n int32
	var an, ao, a2, a3, a4 int64
	ap = m.G0
	b = ap - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y - z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A - B
	if y != z {
		goto e
	}
	if A == B {
		n = 0
		goto a
	}
e:
	aq = m.G0
	g = aq - 16
	m.G0 = g
	an = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ao = int64(uint64(an) >> 32)
	h = base.I32_wrap_i64(ao)
	j = base.I32_wrap_i64(an)
	if j != 0 {
		goto f
	}
	C = h >> 31
	e = h ^ C - C
b:
	m.G0 = g + 16
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = m.G0
	i = ar - 16
	m.G0 = i
	if l|k != 0 {
		goto g
	}
	f = 0
h:
	m.G0 = i + 16
	t = b + 8
	at = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	Fn25332(m, t, f+5898240)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if au == 0 {
		goto i
	}
	av = m.G0
	c = av - 16
	m.G0 = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn25334(m, c+8, aw, f+5898240)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az + aA
	W = Fn25355(m, l0+64, c)
	a = m.M
	if W != 0 {
		u = W
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB - aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD - aE
	aF = Fn25355(m, l0+92, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	u = aF
j:
	m.G0 = c + 16
	if u == 0 {
		goto c
	}
	n = u
a:
	m.G0 = b + 16
	return n
f:
	D = j >> 31
	E = j ^ D - D
	if ao == 0 {
		e = E
		goto b
	}
	F = h >> 31
	p = h ^ F - F | E
	o = base.I32_clz(p)
	q = o + -2
	if 1073741823 < uint32(p) {
		goto k
	}
	H = h << (uint(q) % 32)
	I = j << (uint(q) % 32)
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	Fn25330(m, g+8)
	a = m.M
	J = 0
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = r >> 31
	L = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(r^K-K)*3688454934+4294967296) >> 32))
	if r < J {
		goto m
	}
	s = L
n:
	if 536870911 < uint32(p) {
		goto o
	}
	e = int32(int64(s)+int64(int32(1)<<(uint(o+-3)%32))) >> (uint(q) % 32)
	goto b
k:
	G = 2 - o
	H = h >> (uint(G) % 32)
	I = j >> (uint(G) % 32)
	goto l
m:
	s = J - L
	goto n
o:
	e = s << (uint(2-o) % 32)
	goto b
g:
	N = 31
	O = l >> (uint(N) % 32)
	P = k >> (uint(N) % 32)
	Q = l ^ O - O | (k ^ P - P)
	R = base.I32_clz(Q)
	if 1073741823 < uint32(Q) {
		goto p
	}
	S = R + -2
	U = k << (uint(S) % 32)
	V = l << (uint(S) % 32)
q:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	Fn25330(m, i+8)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = as
	goto h
p:
	T = 2 - R
	U = k >> (uint(T) % 32)
	V = l >> (uint(T) % 32)
	goto q
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = 64
	ab = aJ
	ac = aK
r:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + aM
	d = l0 + w
	aN = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aO == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(aP+aQ<<3+-8))) = a2
t:
	ai = 0
u:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aN)
	x = ai
v:
	if x != 0 {
		n = x
		goto a
	}
	aj = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = aj - a0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = aj - a1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	am = w + 28
	if am != 120 {
		w = am
		ab = al
		ac = ak
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	n = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = Fn25335(m, aH, f)
	a = m.M
	if X != 0 {
		goto w
	}
	v = 0
x:
	if v != 0 {
		n = v
		goto a
	}
	goto c
w:
	Y = int32(uint32(X) >> 31)
	Z = Fn25356(m, l0, Y, e)
	a = m.M
	if Z != 0 {
		aa = Z
		goto y
	}
	aI = Fn25357(m, l0, Y^1, e)
	a = m.M
	aa = aI
y:
	v = aa
	goto x
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ad) <= uint32(aR) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = aS + ad<<3
	aT = *(*int32)(unsafe.Add(a, uint32(ae+-8)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < uint32(aT-aU+1) {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ae+-4)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aV-aW+1) < 3 {
		x = 0
		goto v
	}
d:
	af = Fn25358(m, d, 1)
	a = m.M
	if af != 0 {
		ai = af
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(aY+ag<<3))) = a3
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(aX+ag))) = uint8(ah)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + ah
	goto t
}
func Fn25447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, k, l, C, D, E, F, n, G, H, I, J, b, K int32
	var d, L, N, O, P, Q, o, R, S, T, U, p, q, V, e, r int32
	var W, s, X, t, u, Y, Z, aa, ab, v, ac, ad, ae, af, c, ag int32
	var f, ah, ai, aj, ak, al, w, am, an, ao, ap, x, y, aq, g, z int32
	var ar, A, as, B int32
	h = l0 + l1<<2
	i = int32(*(*int16)(unsafe.Add(a, uint32(h)+2088)))
	if i < 0 {
		goto a
	}
	j = l0 + i&65535<<2
	k = int32(*(*int16)(unsafe.Add(a, uint32(j)+2088)))
	if k < 0 {
		goto c
	}
	Fn25447(m, l0, k&65535)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[170])))
	if C <= l {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[171])))
	n = F + l
	G = base.I32_div_s(n, int32(4))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[172])))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j+2088)+3)))
	b = I + J<<2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(K) < 129 {
		goto d
	}
	d = D + n
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(P)
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[171])))
	o = Q + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[171]))) = o
	R = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[173])))
	if o < R {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[171]))) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[175])))
	p = T + U
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169]))) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[170])))
	if p < q {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[176])))
	e = V
e:
	if e < 1 {
		goto a
	}
	r = e + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = r
	W = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	s = W << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = s
	X = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[178])))
	t = X + s>>1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169]))) = t
	if q <= t {
		e = r
		goto e
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[170])))
	if Y <= u {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[171])))
	v = ab + u
	ac = base.I32_div_s(v, int32(4))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[172])))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h+2088)+3)))
	c = ae + af<<2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(ag) < 129 {
		goto f
	}
	f = Z + v
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ak)
f:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[171])))
	w = al + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[171]))) = w
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[173])))
	if w < am {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[171]))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[175])))
	x = ao + ap
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[170])))
	if x < y {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[176])))
	g = aq
g:
	if g < 1 {
		goto b
	}
	z = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = z
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	A = ar << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[175]))) = A
	as = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[178])))
	B = as + A>>1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169]))) = B
	if y <= B {
		g = z
		goto g
	}
b:
	return
}
func Fn25531(m *base.Module, l0 int64, l1 int32) int64 {
	C := m.M
	var d, e, p, q, r, f, s, a, D, t, b, c, g, h, u, v int32
	var w, x, i, y, z, j, k, l int32
	var n, A, B, o int64
	if 136 < uint64(l0+-2) {
		goto e
	}
	d = base.I32_wrap_i64(l0)
	e = (d + -68) >> 2
	if d&3 != 0 {
		goto f
	}
	p = e + -1
	if l1 == 0 {
		f = p
		goto a
	}
	q = p
	r = 1
g:
	*(*int32)(unsafe.Add(C, uint32(l1))) = r
	f = q
a:
	return base.I64_extend_i32_s(d*31536000 + f*86400 + 2087447296)
e:
	n = l0 + -100
	A = 400
	B = base.I64_div_s(n, A)
	o = n - B*A
	s = base.I32_wrap_i64(o)
	if o < 0 {
		goto h
	}
	a = s
i:
	if a != 0 {
		goto j
	}
	g = 1
	h = 0
k:
	u = 0
	if l1 != 0 {
		i = g
		y = h
		z = u
		goto b
	}
	j = g
	k = h
	l = u
c:
	return n*31536000 + base.I64_extend_i32_s(l+(k*24+(base.I32_wrap_i64(o>>63)+base.I32_wrap_i64(B))*97)-j)*86400 + 946771200
f:
	if l1 == 0 {
		f = e
		goto a
	}
	q = e
	r = 0
	goto g
b:
	*(*int32)(unsafe.Add(C, uint32(l1))) = i
	j = i
	k = y
	l = z
	goto c
l:
	v = int32(uint32(b) >> 2)
	w = 0
	x = base.B2i32(b&3 == w)
	if l1 == w {
		j = x
		k = c
		l = v
		goto c
	}
	i = x
	y = c
	z = v
	goto b
j:
	if a < 200 {
		goto m
	}
	if uint32(a) < 300 {
		goto n
	}
	b = a + -300
	c = 3
d:
	if b != 0 {
		goto l
	}
	g = 0
	h = c
	goto k
h:
	a = s + 400
	goto i
m:
	D = base.B2i32(99 < a)
	if 99 < a {
		goto o
	}
	t = a
p:
	b = t
	c = D
	goto d
n:
	b = a + -200
	c = 2
	goto d
o:
	t = a + -100
	goto p
}
