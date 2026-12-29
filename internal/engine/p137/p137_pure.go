package p137

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p136"
	"math"
	"unsafe"
)

func Fn177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, h, b, i, j, k, l, d, n, e, o, p, q, f, r, g int32
	var s, t, u, v, w, x int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154009
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154010
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32((l0+15)&-4))) = 9
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154011
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154012
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32((l1+15)&-4))) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154013
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154014
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto b
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(l2-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32((l2+15)&-4))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154015
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l3 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154016
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if !(r <= 0) {
		g = 0
		s = *(*int32)(unsafe.Add(a, _consts[2]))
		t = *(*int32)(unsafe.Add(a, _consts[3]))
		u = base.I32_div_s(l3-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32((l3+15)&-4))) = f
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return g
	}
b:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, i, p, q, r, j, s, k, e, t, f, u, g int32
	var h, v, d, w, x, y, z, A, B, c, C, D int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 111288
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = i | 1
	Fn503(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111289
	q = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if q&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111290
	j = Fn510(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111291
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	e = Fn507(m, l0, k, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111292
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn510(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111293
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111295
	h = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == g {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = Fn3618(m, h, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		c = g
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if z&-2 == 5120 {
		c = d
		goto b
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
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
func Fn827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, f, p, q, r, d, s, g, t, c, u, v, w int32
	var e, x, y, z, h, i, A, j, B, C, D int32
	var k int64
	_, _ = l, y
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 499298538094596
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = f | 1
	Fn820(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 116253
	q = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if q&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 116254
	d = Fn1696(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 116255
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	g = Fn1583(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 116256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 116257
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 116258
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	e = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 116260
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	y = Fn1572(m, e, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 116261
	i = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 116263
	if d == j {
		goto b
	}
	Fn1794(m, d, i)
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
func Fn1156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, b, o, e, p, q, r, s, f, t, c, g, u, v, h int32
	var w, i, x, d, j, y, z, k, A, B int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141731
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = e | 1
	Fn994(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141732
	q = Fn1155(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141733
	Fn1154(m, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141734
	f = Fn526(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	c = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141735
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = Fn537(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141736
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1156(m, l0, l1, g, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141737
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn528(m, l0, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141738
	i = Fn529(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	d = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141739
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = Fn536(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn1156(m, l0, l1, j, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141741
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn530(m, l0, l1, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto f
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
a:
	return
}
func Fn1302(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120804
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82549248)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120805
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[12])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120806
	e = Fn22911(m, 82549248)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[14])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120808
	c = Fn22911(m, 82549248)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[16])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120810
	D = Fn25510(m, 82549248)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[12]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[17])) = f
		L = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1700(m *base.Module) {
	a := m.M
	var g, h, b, i, e, j, k, c, l, n, f, o, p, d, q, r int32
	var s, t int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10885
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = Fn1704(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = Fn25566(m)
	a = m.M
	if k != 0 {
		goto c
	}
	c = 47
d:
	*(*uint16)(unsafe.Add(a, _consts[18])) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10888
	l = Fn1744(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10889
	f = Fn1704(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10891
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	p = Fn25566(m)
	a = m.M
	if p != 0 {
		goto e
	}
	d = 58
f:
	*(*uint16)(unsafe.Add(a, _consts[20])) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10892
	q = Fn1744(m, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[21])) = q
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
c:
	c = 92
	goto d
e:
	d = 59
	goto f
}
func Fn1704(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 45981919870976
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[22]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = c | 1
	Fn1700(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10707
	h = Fn23203(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return h
	}
b:
	return 0
}
func Fn1791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, u, b, f, n, o, p, v, g, w, x, y, h, c, d, e int32
	var z, A, q, B, C, D, E, F, G, H, r, s, i, t, I, j int32
	var J, K, k int32
	var L int64
	_ = v
	l = 0
	u = m.G0
	b = u - 192
	m.G0 = b
	f = l0 + 13
	n = -1
	o = l
	p = l
g:
	if n == 1 {
		c = o
		d = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1443
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto h
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	k = g
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 192
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+172))
	k = K
	goto c
b:
	if c != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 1445
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = e
	if e != 0 {
		goto k
	}
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != 0 {
		k = g
		goto c
	}
	h = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(h))) = b
		c = 0
		d = b + 176
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto i
a:
	H = int32(m.ExcTag)
	L = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+100))
	m.T0[F].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(A)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if c == 1 {
		B = 1
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(B)
		goto e
	}
	Fn95(m, q, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
l:
	r = int32(L)
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if t == 0 {
		goto f
	}
	if b == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I == b {
		goto n
	}
	j = 0
o:
	if j != 0 {
		goto p
	}
	Fn95(m, i, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	n = j
	o = s
	p = d
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = t
	goto o
}
func Fn1968(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, c, d int32
	a = *(*int32)(unsafe.Add(e, uint32(l1)+16))
	b = a & 8190
	c = -36
	d = -34
	return (base.B2i32(b == 754) | (base.B2i32(b == 740) | (base.B2i32(uint32(a+-7811) < 4294959486) | base.B2i32(uint32(a+-3) < 314) | base.B2i32(uint32(a+-735) < 3))) | base.B2i32(uint32(a+-758) < 89) | base.B2i32(uint32(a+-857) < 103) | base.B2i32(uint32(a+-970) < 543) | base.B2i32(uint32(a+-1515) < 2) | base.B2i32(uint32(a+-1519) < 40) | base.B2i32(uint32(a+-1561) < 592) | base.B2i32(uint32(a+-2155) < 38) | base.B2i32(uint32(a+-2195) < 316) | base.B2i32(uint32(a+-2513) < 1148) | (base.B2i32(a == 3791) | base.B2i32(uint32(a+-3663) < 126)) ^ -1) & (base.B2i32(uint32(a+-3799) < 4294967291) & base.B2i32(uint32(a+-3839) < uint32(c))) & (base.B2i32(uint32(a+-3851) < 4294967288) & base.B2i32(uint32(a+-3902) < 4294967249)) & (base.B2i32(uint32(a+-3938) < uint32(d)) & base.B2i32(uint32(a+-3959) < 4294967277)) & (base.B2i32(uint32(a+-3991) < 4294967270) & base.B2i32(uint32(a+-4351) < 4294966938)) & (base.B2i32(uint32(a+-4561) < 4294967090) & base.B2i32(uint32(a+-4723) < 4294967136)) & (base.B2i32(uint32(a+-4973) < 4294967048) & base.B2i32(uint32(a+-5067) < 4294967204)) & (base.B2i32(uint32(a+-5105) < uint32(c)) & base.B2i32(uint32(a+-6721) < 4294965682)) & (base.B2i32(uint32(a+-6855) < 4294967164) & base.B2i32(uint32(a+-7027) < 4294967126)) & (base.B2i32(uint32(a+-7059) < 4294967266) & base.B2i32(uint32(a+-7165) < 4294967192)) & (base.B2i32(uint32(a+-7201) < uint32(d)) & base.B2i32(uint32(a+-7273) < 4294967226)) & (base.B2i32(uint32(a+-7611) < 4294966960) & base.B2i32(uint32(a+-7785) < 4294967124)) & base.B2i32(uint32(a+-7809) < 4294967274)
}
func Fn2179(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, r, b, s, c, t, d, l, f, i, u, v, n, e, o, j int32
	var k, g, w, x, p, q, y, z, A, B, C int32
	h = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1151051235329
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == h {
		goto d
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = d + -1
	if l < t {
		e = h
		goto c
	}
	f = 0
	i = (c + 13) & -2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 270
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= f {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if 32 < uint32(v) {
		e = f
		goto c
	}
	n = f + 1
	if d != n {
		f = n
		i = i + 2
		goto e
	}
	e = d
c:
	if l < e {
		q = d
		goto f
	}
	o = -2
	j = d
	k = d<<1 + (c+13)&o + o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = j + -1
	if g < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= g {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if 32 < uint32(x) {
		goto h
	}
	if e < g {
		j = g
		k = k + -2
		goto g
	}
	p = e + -1
i:
	q = p + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 273
	y = Fn1706(m, l0, e, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return y
a:
	Fn22930(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	p = j + -1
	goto i
b:
	return 0
}
func Fn2348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, h, c, o, d, p, i, q, j, r, s, t int32
	var u, v, w, x, y, z, A, e, B, C int32
	var D, E, f, F, G, H, I int64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21659
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto b
	}
	D = int64(*(*int32)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	E = int64(*(*int32)(unsafe.Add(a, uint32(l1)+32)))
	f = D + E
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if F != -1 {
		goto c
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if G != -1 {
		goto c
	}
f:
	if h+g < 64 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21662
	c = Fn22911(m, 82593744)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21663
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn2336(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = Fn2336(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21666
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if d == 0 {
		goto b
	}
	j = Fn2317(m, d, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21668
	s = Fn2349(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2331(m, c, j, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = c
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return e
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21671
	z = Fn2350(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21670
	H = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	v = Fn2349(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn2333(m, H*I, v)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto d
	}
a:
	return 0
}
func Fn2805(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, v, b, j, k, l, w, x, e, n, c, d, o, y, z, A int32
	var p, B, q, f, C, D, E, F, G, H, r, s, g, t, u, I int32
	var h, J int32
	var K int64
	i = 0
	v = m.G0
	b = v - 208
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
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = x
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	n = b + 8
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	c = w
	d = b + 184
e:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 20916
	o = Fn1574(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	m.G0 = b + 208
	return o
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
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(A)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if c != 1 {
		goto k
	}
	B = 0
	q = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 20917
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	f = Fn22911(m, 82582192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 20918
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	D = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn2042(m, f, D, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 20919
	Fn22925(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	Fn95(m, p, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	r = int32(K)
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	t = b + 8
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u == 0 {
		goto c
	}
	if t == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I == t {
		goto l
	}
	h = 0
m:
	if h != 0 {
		goto n
	}
	Fn95(m, g, s)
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
	k = s
	l = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = u
	goto m
}
func Fn2837(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, h, e, l, c, n, o, f, p, d, q, r, s, g int32
	var t, u, v, w, x, i, y, z, A int32
	_, _ = j, w
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	e = l0 + -1
	if 6 < uint32(e) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87117
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87118
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= e {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+e<<2)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return o
e:
	w = Fn1626(m, g, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87126
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1605(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87127
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 87119
	f = Fn22911(m, 82620576)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87120
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87121
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87122
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	g = Fn1572(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto e
	}
	goto b
a:
	return 0
}
func Fn2876(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, h, e, l, c, n, o, f, p, d, q, r, s, g int32
	var t, u, v, w, x, i, y, z, A int32
	_, _ = j, w
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	e = l0 + -1
	if 11 < uint32(e) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56216
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56217
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= e {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+e<<2)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return o
e:
	w = Fn1626(m, g, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56225
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1605(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56226
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 56218
	f = Fn22911(m, 82620576)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56219
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56220
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56221
	s = *(*int32)(unsafe.Add(a, _consts[28]))
	g = Fn1572(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto e
	}
	goto b
a:
	return 0
}
func Fn3073(m *base.Module) {
	a := m.M
	var f, g, b, h, d, i, c, j, e, k, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53192
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 82628856)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53193
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn3762(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53194
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82629112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53196
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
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
	n = Fn3759(m, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = n
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
}
func Fn3254(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52517
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82630920)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52518
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[30]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[31])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52519
	e = Fn22911(m, 82630920)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[33])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52521
	c = Fn22911(m, 82630920)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[35])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52523
	D = Fn25510(m, 82630920)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[31]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[36])) = f
		L = *(*int32)(unsafe.Add(a, _consts[33]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn3445(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193444
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82648032)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193445
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[37]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[38])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193446
	e = Fn22911(m, 82648032)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193447
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[39]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[40])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193448
	c = Fn22911(m, 82648032)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193449
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[41]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[42])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193450
	D = Fn25510(m, 82648032)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[38]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[43])) = f
		L = *(*int32)(unsafe.Add(a, _consts[40]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn3496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, r, e, s, t, u, f, v, w int32
	var x, y, z, d, g, h, i, c, A, B, C, D, E, F, G int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l2 < l1 {
		goto b
	}
	if l1 < 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3387
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+116))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l2 <= q {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3392
	e = Fn22911(m, 82571680)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3393
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3394
	Fn22925(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	g = base.B2i32(d != 877) & base.B2i32(uint32(d+-883) < 4294967293) & (base.B2i32(uint32(d+-863) < 24) & base.B2i32(uint32(d+-875) < 4294967292))
	if g != 0 {
		goto e
	}
	h = 3390
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if g != 0 {
		goto g
	}
	i = 82649872
h:
	c = Fn22911(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2 - l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	m.G0 = b + 32
	return c
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3395
	f = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3397
	Fn22925(m, f)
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
	h = 3388
	goto f
g:
	i = 82649616
	goto h
}
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, r, g, s, t, u int32
	var d, v, w, e, x, y, z, f, A, B, C, D int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 65682934857729
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != l {
		goto d
	}
	if l1 < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n < l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15294
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+164))
	g = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, o+l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15295
	if l2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15296
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return g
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15300
	f = Fn22911(m, 82650384)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15301
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15302
	Fn22925(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15297
	e = Fn22911(m, 82571680)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15298
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15299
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
	return 0
}
func Fn3671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, b, J, g, c, d, K, v, L, w, N, x, y, z, e int32
	var O, A, h, P, Q, R, B, C, f, D, i, j, k, l, n, o int32
	var p, q, r, s, E, F, G, t, S, u, T, U, V, W, X int32
	H = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	if l1 < H {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g <= l1 {
		t = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4405
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4406
	d = int32(uint32(l1) >> 5)
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K <= d {
		goto b
	}
	v = (c+15)&-4 + d<<2
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(uint32(L^-1) >> (uint(l1) % 32))
	if w != 0 {
		B = l1
		C = 4410
		f = w
		goto d
	}
	N = base.I32_div_s(g+31, int32(32))
	x = d
	y = d << 5
	z = v
g:
	e = x + 1
	if e < N {
		goto h
	}
	t = g
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return t
b:
	Fn22930(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4411
	u = Fn22911(m, 82571680)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4412
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Fn1610(m, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4413
	Fn22925(m, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if f != 0 {
		goto i
	}
	G = 32
j:
	t = G + B
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4408
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= e {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	B = A
	C = 4409
	f = R ^ -1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4407
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= e {
		goto b
	}
	A = y + 32
	h = z + 4
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P == -1 {
		x = e
		y = A
		z = h
		goto g
	}
	goto k
i:
	D = 16
	i = f << (uint(D) % 32)
	if i != 0 {
		goto l
	}
	j = 0
m:
	if i != 0 {
		goto n
	}
	k = f
o:
	l = k << 8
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
	p = o << 4
	if p != 0 {
		goto t
	}
	q = n
u:
	if p != 0 {
		goto v
	}
	r = o
w:
	s = r << 2
	if s != 0 {
		goto x
	}
	E = q
y:
	if s != 0 {
		goto z
	}
	F = r
A:
	G = 31 - (E | base.B2i32(F&2147483644 != 0))
	goto j
l:
	j = D
	goto m
n:
	k = i
	goto o
p:
	n = j | 8
	goto q
r:
	o = l
	goto s
t:
	q = n | 4
	goto u
v:
	r = p
	goto w
x:
	E = q | 2
	goto y
z:
	F = s
	goto A
a:
	return 0
}
func Fn4290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, b, B, f, k, C, D, E, g, F, h, G, l, n, o int32
	var p, H, I, d, J, K, L, N, c, O, q, P, r, s, Q, t int32
	var i, R, u, S, v, w, x, T, U, V, W, e, X, y, Y, Z int32
	var aa, j, ab, ac int32
	_ = G
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	if l1 == z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33767
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if f == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	g = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, f, l2, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		j = l1
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	G = base.B2i32(g < h)
	if g < h {
		goto e
	}
	l = 33769
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if g < h {
		goto g
	}
	n = 20
h:
	o = l1 + n
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	H = Fn4290(m, l0, p, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = base.I32_div_s(l1-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33770
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q == d {
		r = d
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)+24))
	r = P
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s == 0 {
		t = d
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+24))
	t = Q
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 86632
	i = 1
	R = Fn1636(m, r, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = R + i
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u == 0 {
		w = i
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+28))
	v = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = v
	w = v
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if x == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = T + w
l:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33771
	V = Fn4291(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = V
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return j
d:
	Fn22909(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33772
	e = Fn22911(m, 82682144)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		y = 0
		Y = *(*int32)(unsafe.Add(a, _consts[2]))
		Z = *(*int32)(unsafe.Add(a, _consts[3]))
		aa = base.I32_div_s(e-Z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(y)
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4294967297
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
		j = e
		goto b
	}
a:
	return 0
e:
	l = 33768
	goto f
g:
	n = 16
	goto h
}
func Fn4315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, k, l, d, n, b, o, p, q, r, s, f, t, g, c, u int32
	var v, w, h, x, y, z, A, B, C, e, i, D, E, F, G, H int32
	var I, J, K, L, N, O int32
	j = l4
	k = l5
	l = l6
	d = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180771
	if l1 == d {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180772
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f == 0 {
		g = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	g = t
d:
	c = Fn3577(m, l2, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180773
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	v = Fn25510(m, 82682144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	if c == h {
		e = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = Fn25509(m, v, x+y<<3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		e = c
		goto c
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
c:
	i = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(l0-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180774
	if l2 == i {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(l0-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180775
	Fn4316(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return
b:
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
	return
}
func Fn4713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, o, b, p, i, e, q, r, s, t, g, u, j, k, l, c int32
	var v, f, w, x, y, z, A, B, C, n, d, D, E int32
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 167666933301252
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l0 == h {
		goto b
	}
	i = -1
	e = Fn4711(m, l0, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39039
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39040
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+68))
	g = m.T0[t].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l2 < l1 {
		d = i
		goto c
	}
	j = 0
	if j < l1 {
		goto e
	}
	k = j
f:
	l = l2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39041
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39042
	c = Fn1717(m, g, e, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if k <= c {
		goto h
	}
	d = -1
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return d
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
e:
	k = l1
	goto f
d:
	d = n
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39044
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39045
	z = Fn1709(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, z+c, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if !(B <= -1) {
		d = c
		goto c
	}
	n = -1
	if l1 < c {
		l = c + n
		goto g
	}
	goto d
	goto d
}
func Fn4905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, f, e, n, c, o, p, q, r, s, t, u, v, w int32
	var x, d, y, z, A, B, C, g, h, D, i, j, E int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36529
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if l3 == k {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if e < l1 {
		i = f
		j = -1
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	c = l1
f:
	if e <= c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36530
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36532
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+104))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l2, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.B2i32(r&64512 == 56320) == 0 {
		goto c
	}
	if c <= n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36534
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l2, c+-1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w&64512 == 55296 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36536
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+116))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= -1 {
		goto d
	}
	h = c
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = D
	j = h
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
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
h:
	h = -1
	goto g
d:
	g = c + 1
	if g <= e {
		c = g
		goto f
	}
	goto h
a:
	return 0
}
func Fn4906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, e, n, o, c, p, q, r, s, t, u, v, w, x int32
	var y, d, z, A, B, C, D, f, g, h, E, i, j, F int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36537
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if l4 == k {
		goto b
	}
	if l2 < l1 {
		i = e
		j = -1
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	c = l2
f:
	if o <= c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36538
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36540
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+104))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l3, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if base.B2i32(s&64512 == 56320) == 0 {
		goto c
	}
	if c <= n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36542
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l3, c+-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x&64512 == 55296 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36544
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+116))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= -1 {
		goto d
	}
	h = c
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = E
	j = h
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return j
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
h:
	h = f
	goto g
d:
	f = -1
	g = c + f
	if l1 <= g {
		c = g
		goto f
	}
	goto h
a:
	return 0
}
func Fn5317(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38632
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82734240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38633
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[45])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38634
	e = Fn22911(m, 82734240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38635
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[47])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38636
	c = Fn22911(m, 82734240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[48]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[49])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38638
	D = Fn25510(m, 82734240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[45]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[50])) = f
		L = *(*int32)(unsafe.Add(a, _consts[47]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5465(m *base.Module, l0 int32) {
	a := m.M
	var s, t, b, j, u, k, e, f, c, v, g, w, x, l, y, n int32
	var h, o, p, z, A, q, d, B, C, D, E, F, i, G, H, I int32
	var r int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if u != 0 {
		r = j
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191230
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191231
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	c = f
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if v != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if w == x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191236
	o = c
	p = g
g:
	z = Fn5454(m, o, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191238
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+100))
	m.T0[E].(func(*base.Module, int32, int32, int32, int32))(m, d, q, B, z)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191231
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i != 0 {
		c = i
		goto d
	}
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
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
e:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = I
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191234
	l = 0
	Fn5459(m, c, g, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191236
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	o = h
	p = n
	goto g
b:
	return
}
func Fn5591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, p, q, r, s, t, e, u, h, f, d int32
	var v, w, x, y, z, A, c, i, j, B, C, D, E, F int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 < 1 {
		c = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(q&-2 == 1436) == 0 {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17034
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 1436 {
		h = l0
		goto d
	}
	e = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17035
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17037
	f = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	d = Fn3618(m, f, l1+-1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17038
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto e
	}
	c = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17039
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn5592(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17040
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	C = Fn9336(m, l2, l0, i, j, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return C
c:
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
e:
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-3065) {
		c = d
		goto b
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto b
}
func Fn5699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, g, p, h, i, q, e, c, r, s, t, u, j int32
	var v, f, w, x, d, y, k, z, A, B, C, D, E int32
	_, _ = l, z
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126121
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = Fn5697(m, l0, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126122
	if l0 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126123
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126124
	h = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn5588(m, l2, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126126
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = Fn3618(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967245 < uint32(u+-1479) {
		f = c
		goto c
	}
	j = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	f = j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126130
	w = Fn5589(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = Fn9381(m, g, i, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126131
	if d == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126132
	z = Fn9384(m, d, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126133
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	B = Fn9385(m, d)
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
func Fn5749(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, k, l, n, o, p, q, r, s, t, u int32
	var c, v, w, x, y, z, f, A, B, C, d, D, E int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12343
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = e | 1
	Fn5513(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12344
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12345
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	k = *(*int32)(unsafe.Add(a, _consts[52]))
	l = Fn2169(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12346
	o = *(*int32)(unsafe.Add(a, _consts[53]))
	p = Fn1952(m, l0, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12347
	r = Fn1709(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 2 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	d = t
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return d
a:
	return 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12352
	y = Fn1709(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = Fn1706(m, l0, 0, y+-1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12353
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	B = Fn5750(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12348
	c = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1605(m, c, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12350
	Fn22925(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	d = u
	goto b
}
func Fn5753(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, g, o, d, p, q, r, e, c, s, t int32
	var u, h, v, i, w, x, y, z, A, B, C int32
	_, _ = j, x
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 12379
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, _consts[51]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = f | 1
	Fn5513(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12380
	g = Fn5754(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12381
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12382
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12384
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == r {
		goto b
	}
	c = Fn15345(m, e, g, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 12385
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12386
	t = Fn15346(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12387
	h = Fn15347(m, c, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12388
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn5512(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12390
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if d == 0 {
		goto b
	}
	x = Fn3413(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 12386
	z = Fn15346(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return d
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
func Fn5822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, o, d, p, q, r, e, c, s, g, t, u int32
	var f, h, v, w, x, y, z, A, B, C, D, E, F int32
	var i int64
	_, _ = j, w
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 450679508303876
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if n&1 != 0 {
		goto c
	}
	Fn18151(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104933
	d = Fn22911(m, 83297360)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104934
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn18149(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104936
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == r {
		goto b
	}
	c = Fn15345(m, e, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104937
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104938
	t = Fn15346(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104939
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	h = Fn15347(m, c, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104941
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if f == 0 {
		goto b
	}
	w = Fn3472(m, f, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104938
	y = Fn15346(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
d:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return
a:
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
}
func Fn5945(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108266
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82766056)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[60])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108268
	e = Fn22911(m, 82766056)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108269
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[62])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108270
	c = Fn22911(m, 82766056)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[63]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[64])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108272
	D = Fn25510(m, 82766056)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[60]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[65])) = f
		L = *(*int32)(unsafe.Add(a, _consts[62]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn5951(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137729
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82766632)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137730
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[67])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137731
	e = Fn22911(m, 82766632)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137732
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[68]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[69])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137733
	c = Fn22911(m, 82766632)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137734
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[70]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[71])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137735
	D = Fn25510(m, 82766632)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[67]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[72])) = f
		L = *(*int32)(unsafe.Add(a, _consts[69]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6223(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126280
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82786232)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[74])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126282
	e = Fn22911(m, 82786232)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[75]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[76])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126284
	c = Fn22911(m, 82786232)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126285
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[77]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[78])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126286
	D = Fn25510(m, 82786232)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[74]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[79])) = f
		L = *(*int32)(unsafe.Add(a, _consts[76]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, d, p, q, g, e, r, f, s, c int32
	var t, u, v, w, x, y, z, A, B, C, h, D, E int32
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74673
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74675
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
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 != 1454 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74675
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = l1
	e = b + 8
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 416435734052865
	f = *(*int32)(unsafe.Add(a, uint32(g)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == r {
		goto b
	}
	s = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74677
	c = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+132))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if w != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74678
	y = *(*int32)(unsafe.Add(a, _consts[80]))
	z = Fn8458(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 48
	return h
d:
	d = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74675
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	g = d
	e = q
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74679
	B = Fn8460(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	goto g
}
func Fn6835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, f, g, c, p, d, q, r, s, t, u, v, w, x int32
	var y, h, i, z int32
	var A, e, B, C, D, E, j, k, l float64
	_ = n
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		h = f
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194252
	c = Fn7257(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194253
	if c == 0 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194254
	d = Fn22911(m, 82797704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	C = *(*float64)(unsafe.Add(a, uint32(c)+16))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194257
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	D = *(*float64)(unsafe.Add(a, uint32(c)+24))
	E = *(*float64)(unsafe.Add(a, uint32(c)+32))
	j = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819660148703232
	Fn13485(m, d, B, base.F64_add(A, base.F64_add(e, C)))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = float64(2.2250738585072014e-308)
	if base.F64_eq(j, k) != 0 {
		goto d
	}
	l = base.F64_add(e, j)
e:
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = l
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_add(e, E)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = D
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = y
	i = d
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 48
	return i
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
d:
	l = k
	goto e
}
func Fn6890(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193796
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82803240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[82])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193798
	e = Fn22911(m, 82803240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193799
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[83]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[84])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193800
	c = Fn22911(m, 82803240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193802
	D = Fn25510(m, 82803240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[82]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[87])) = f
		L = *(*int32)(unsafe.Add(a, _consts[84]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn7094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, f, c, p, g, h, q, i, r, d, s int32
	var t, u int32
	var v, j, w, x, y, z, A float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208739
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = Fn6611(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208741
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn6611(m, f, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208743
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn7257(m, g, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208744
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208746
	if h == 0 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+16))
	j = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208747
	w = *(*float64)(unsafe.Add(a, uint32(h)+16))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == i {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208748
	y = *(*float64)(unsafe.Add(a, uint32(c)+24))
	z = *(*float64)(unsafe.Add(a, uint32(e)+24))
	A = Fn7095(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208749
	d = Fn22911(m, 83039216)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208750
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(j, base.F64_mul(base.F64_sub(base.F64_sub(v, j), w), float64(0.5)))
		*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(A, base.F64_add(x, base.F64_sub(z, y)))
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return d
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
func Fn7463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, c, p, q, r, e, s, t, u, v int32
	var g, w, h, i, x, y, z, A, f, B, C, D, E int32
	_, _ = j, x
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 187439
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187442
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l2 == 0 {
		goto b
	}
	c = Fn3477(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187443
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187444
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187445
	e = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187447
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-6769) < 2 {
		h = e
		goto e
	}
	g = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187449
	i = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	x = Fn3413(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187444
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z < A {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 187450
	f = Fn22911(m, 82809968)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187451
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn7061(m, f, d)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return f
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
func Fn7931(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103251
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82845688)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103252
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[88]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[89])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103253
	e = Fn22911(m, 82845688)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[91])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103255
	c = Fn22911(m, 82845688)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103256
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[93])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103257
	D = Fn25510(m, 82845688)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[89]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[94])) = f
		L = *(*int32)(unsafe.Add(a, _consts[91]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8031(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103285
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82849056)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103286
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[95]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[96])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103287
	e = Fn22911(m, 82849056)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103288
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[98])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103289
	c = Fn22911(m, 82849056)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103290
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[99]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[100])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103291
	D = Fn25510(m, 82849056)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[96]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[101])) = f
		L = *(*int32)(unsafe.Add(a, _consts[98]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8107(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126575
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82856008)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126576
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[103])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126577
	e = Fn22911(m, 82856008)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[105])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126579
	c = Fn22911(m, 82856008)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126580
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[106]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[107])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126581
	D = Fn25510(m, 82856008)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[103]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[108])) = f
		L = *(*int32)(unsafe.Add(a, _consts[105]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8635(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44957
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82877872)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44958
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[109]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[110])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44959
	e = Fn22911(m, 82877872)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44960
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[111]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[112])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44961
	c = Fn22911(m, 82877872)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44962
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[113]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[114])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44963
	D = Fn25510(m, 82877872)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[110]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[115])) = f
		L = *(*int32)(unsafe.Add(a, _consts[112]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, d, q, c, f, r, s, g, t, h int32
	var u, e, v, w, i, x, y, z, A, B, C, D int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83594
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83595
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
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if base.B2i32(uint32(p+-1429) < 50) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83596
	f = Fn5530(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83597
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83598
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[116]))
	g = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83599
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn12457(m, f, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83600
	v = Fn5794(m, l2, h, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83601
	A = Fn8460(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
d:
	d = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83595
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	c = d
	goto e
a:
	return 0
}
func Fn8737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73694
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
}
func Fn9038(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41712
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82893896)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41713
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[117]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[118])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41714
	e = Fn22911(m, 82893896)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[120])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41716
	c = Fn22911(m, 82893896)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41717
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[122])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41718
	D = Fn25510(m, 82893896)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[118]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[123])) = f
		L = *(*int32)(unsafe.Add(a, _consts[120]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, q, r, s, t int32
	var u, v, d, w, x, y, z, A, B, e, C, D, E, F, G, H int32
	var I, J int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16126
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16127
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+224))
	c = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16128
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16129
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+108))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16130
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16132
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		e = s
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1) < 2 {
		e = d
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
c:
	Fn9396(m, l0, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16129
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+108))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto e
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return
b:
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
	return
}
func Fn9569(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, h, i, e, u, v, w, x, y, c, d, z, j int32
	var A, B, C, k, D, E, l, n, F, f, o, G, H, I, p, J int32
	var q, g, K, L int32
	var N, O float64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177883
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	e = Fn9570(m, l0, i, float64(0))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e != 0 {
		c = e
		goto b
	}
	g = 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return g
d:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	j = z << 3
	A = *(*int32)(unsafe.Add(a, uint32(d+j)+16))
	if A&-2 != 2044 {
		f = d
		o = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177885
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d+B<<3)+16))
	if C&-2 == 2044 {
		l = d
		n = c
		goto f
	}
	k = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	l = E
	n = k
f:
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = N
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l
	o = F << 3
e:
	G = *(*int32)(unsafe.Add(a, uint32(f+o)+16))
	if G&-2 != 2046 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	O = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(f+H<<3)+16))
	if I&-2 == 2046 {
		q = c
		goto g
	}
	p = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	q = p
g:
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = O
	g = c
	goto c
a:
	return 0
}
func Fn9571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, v, b, w, c, i, d, x, j, k, l, y, n, o, p, e int32
	var z, f, g, A, B, q, C, D, r, E, F int32
	var s, t, u int64
	h = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 764134811500550
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177915
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn12457(m, i, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177917
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	y = 0
	n = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if d == y {
		goto b
	}
	p = 0
	e = Fn12502(m, d, j, o, l, k, n, p, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f != 0 {
		goto c
	}
	g = b + 28
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177918
	A = Fn13745(m, e, float64(5), float64(2))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = A
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 48
	return r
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
c:
	q = b + 32
	u = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = u
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177919
	C = Fn13746(m, e, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = C
	goto d
}
func Fn10246(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174311
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82950256)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[126]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[127])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174313
	e = Fn22911(m, 82950256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174314
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[128]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[129])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174315
	c = Fn22911(m, 82950256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[130]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[131])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174317
	D = Fn25510(m, 82950256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[127]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[132])) = f
		L = *(*int32)(unsafe.Add(a, _consts[129]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, p, g, q, r, h, i, s, c, t, u int32
	var e, v, f, w, x, y, z, A, B, C, j, D, E int32
	_ = w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99489
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	d = Fn5530(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99491
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == p {
		goto b
	}
	q = Fn17628(m, d, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99492
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99493
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = Fn21032(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99494
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82958408)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99495
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn10279(m, c, i, q, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99496
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99498
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	w = Fn3413(m, f, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99499
	y = Fn8460(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return j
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99500
	A = *(*int32)(unsafe.Add(a, _consts[134]))
	B = Fn8458(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
	goto d
}
func Fn10302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, e, q, g, r, h, s, c, t, u, v, f, w int32
	var d, x, y, z, A, B, i, j, C, k, D, E, F int32
	var l int64
	_, _, _ = n, y, A
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 443889165008900
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	e = Fn1696(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103352
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	g = Fn1944(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103353
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn1583(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103354
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103355
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103356
	v = *(*int32)(unsafe.Add(a, _consts[135]))
	f = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103358
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn1572(m, f, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103359
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103360
	y = Fn1586(m, d, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103361
	A = Fn1572(m, d, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103362
	j = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103364
	if e == k {
		goto b
	}
	Fn1794(m, e, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn10303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, e, q, g, r, h, s, c, t, u, v, f, w int32
	var d, x, y, z, A, B, i, j, C, k, D, E, F int32
	var l int64
	_, _, _ = n, y, A
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 443949294551044
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	e = Fn1696(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103366
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	g = Fn1944(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103367
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn1583(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103369
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103370
	v = *(*int32)(unsafe.Add(a, _consts[136]))
	f = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn1572(m, f, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103373
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103374
	y = Fn1586(m, d, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103375
	A = Fn1572(m, d, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103376
	j = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103378
	if e == k {
		goto b
	}
	Fn1794(m, e, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn10315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, e, t, g, h, c, u, v, f, w, x, y, i int32
	var z, j, k, l, n, o, p, A, B, C int32
	var d int64
	_, _ = q, x
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 699100416704520
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	e = Fn22911(m, 82954168)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162773
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162774
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162776
	f = Fn1572(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162778
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	x = Fn1572(m, f, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162779
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	i = Fn1573(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162780
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	Fn10316(m, e, i, p, o, n, l, k, j)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 48
		return e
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
func Fn10490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, d, s, t, u, e, f, v, g, w int32
	var h, x, c, y, i, j, z, A, B, C, D int32
	var k int64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 252913444192260
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l3 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 58887
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+192))
	d = m.T0[r].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 58888
	t = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if t&1 != 0 {
		goto c
	}
	Fn12398(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 58889
	e = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	f = Fn12181(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 58890
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn13358(m, l1, d, e, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 58891
	h = Fn17627(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 58892
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn12457(m, h, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 58893
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn22911(m, 83110744)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 58895
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if c == 0 {
		goto b
	}
	A = Fn12499(m, c, g, i, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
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
func Fn10658(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48968
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82972248)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48969
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[140]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[141])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48970
	e = Fn22911(m, 82972248)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48971
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[143])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48972
	c = Fn22911(m, 82972248)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48973
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[144]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[145])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48974
	D = Fn25510(m, 82972248)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[141]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[146])) = f
		L = *(*int32)(unsafe.Add(a, _consts[143]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, b, l, n, o, p, q, r, d, s, g, h, t, u, v int32
	var w, x, y, z, e, A, i, j, B, C, D, c, E, F int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == f {
		c = f
		goto b
	}
	if l1 == 0 {
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 == 6024 {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102260
	d = Fn10741(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102261
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn11777(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102263
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto c
	}
	u = Fn11759(m, d, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 <= u {
		goto e
	}
	c = 1
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return c
c:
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 102260
	goto c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102265
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(y+w<<3)+132))
	e = m.T0[z].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102266
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn11778(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == 0 {
		goto c
	}
	C = Fn11759(m, e, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = base.B2i32(0 < C)
	goto b
}
func Fn10850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, d, h, i, q, r, e, s, t, u, v, w, x int32
	var j, f, k, y, z, A, n, B, l, C, D, c, E, F int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158077
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == g {
		c = g
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(i+q<<3)+16))
	if uint32(r+-6029) < 4294967288 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158078
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158079
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+16))
	if uint32(t+-6029) < 4294967288 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158080
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(i+u<<3)+16))
	if uint32(v+-6029) < 4294967288 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158082
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = d
	k = e
e:
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967287 < uint32(A+-6029) {
		l = k
		goto f
	}
	n = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if n == 0 {
		goto b
	}
	l = n
f:
	C = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f == C {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158083
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l != D {
		c = 0
		goto a
	}
g:
	c = 1
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158082
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = w
	k = j
	goto e
c:
	return 0
}
func Fn10895(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161831
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82989824)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161832
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[148])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161833
	e = Fn22911(m, 82989824)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161834
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[149]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[150])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161835
	c = Fn22911(m, 82989824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[151]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[152])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161837
	D = Fn25510(m, 82989824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[148]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[153])) = f
		L = *(*int32)(unsafe.Add(a, _consts[150]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, g, p, q, h, r, c, s, t, u, d, v int32
	var e, w, i, x, f, y, z, A, B, C, D, E int32
	var j int64
	_ = z
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 324613628231684
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l2 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75581
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	g = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75582
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = *(*int32)(unsafe.Add(a, _consts[155]))
	h = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75583
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75585
	u = *(*int32)(unsafe.Add(a, _consts[156]))
	d = Fn1572(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75587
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75589
	if e == i {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[157]))
	f = Fn1572(m, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75591
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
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
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 75592
	B = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return B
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
func Fn11023(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158084
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82992320)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158085
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[158])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158086
	e = Fn22911(m, 82992320)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158087
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[155]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[159])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158088
	c = Fn22911(m, 82992320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158089
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[160]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[161])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158090
	D = Fn25510(m, 82992320)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[158]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[162])) = f
		L = *(*int32)(unsafe.Add(a, _consts[159]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11204(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126392
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 82995800)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126393
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[164])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126394
	e = Fn22911(m, 82995800)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126395
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[165]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[166])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126396
	c = Fn22911(m, 82995800)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126397
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[167]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[168])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126398
	D = Fn25510(m, 82995800)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[164]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[169])) = f
		L = *(*int32)(unsafe.Add(a, _consts[166]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, d, r, s, e, f, t, g, u, v, w int32
	var x, y, h, z, A, i, j, B, k, C, D, E, F, G, c, H int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157143
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = Fn11237(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157144
	r = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if r&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157145
	e = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn11213(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn11223(m, l0, e, 0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	c = g
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h != 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157147
	z = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if z&1 != 0 {
		goto e
	}
	Fn18259(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157148
	i = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn11214(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn11223(m, l0, i, 0, j)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[2]))
		F = *(*int32)(unsafe.Add(a, _consts[3]))
		G = base.I32_div_s(l0-F, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = k
		c = k
		goto b
	}
a:
	return 0
}
func Fn11302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, d, r, s, e, f, t, g, u, v, w int32
	var x, y, h, z, A, i, j, B, k, C, D, E, F, G, c, H int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156825
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = Fn11237(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156826
	r = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if r&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156827
	e = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn11213(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156828
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn11223(m, l0, e, 0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	c = g
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h != 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156829
	z = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if z&1 != 0 {
		goto e
	}
	Fn18259(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156830
	i = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn11214(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156831
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn11223(m, l0, i, 0, j)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[2]))
		F = *(*int32)(unsafe.Add(a, _consts[3]))
		G = base.I32_div_s(l0-F, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
		c = k
		goto b
	}
a:
	return 0
}
func Fn11350(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, c, o, d, p, e, q, r, s, t, u int32
	var g, v, w, x, h, f, y, z, A, B, C, D, E, F, G, H int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128017
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128018
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 82509904)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 82509392)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128020
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = *(*int32)(unsafe.Add(a, _consts[172]))
	Fn413(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128021
	t = *(*int32)(unsafe.Add(a, _consts[173]))
	Fn419(m, d, t, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(g)
	h = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128022
	f = Fn22911(m, 82509392)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128023
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	z = *(*int32)(unsafe.Add(a, _consts[174]))
	Fn413(m, f, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128024
	F = Fn409(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return F
	}
a:
	return 0
}
func Fn11359(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, c, o, d, p, q, r, s, t, u, v int32
	var g, e, w, f, x, y, z, A, B, h, C, D, E, F, G, H int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89617
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89618
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82509392)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89619
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	q = *(*int32)(unsafe.Add(a, _consts[175]))
	Fn413(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89620
	e = Fn22911(m, 82509904)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn22911(m, 82509392)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89622
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	y = *(*int32)(unsafe.Add(a, _consts[172]))
	Fn413(m, f, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89623
	A = *(*int32)(unsafe.Add(a, _consts[176]))
	Fn419(m, e, A, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89624
	F = Fn409(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return F
	}
a:
	return 0
}
func Fn11367(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90908
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83001544)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90909
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[177]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[178])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90910
	e = Fn22911(m, 83001544)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[179]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[180])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90912
	c = Fn22911(m, 83001544)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90913
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[181]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[182])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90914
	D = Fn25510(m, 83001544)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[178]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[183])) = f
		L = *(*int32)(unsafe.Add(a, _consts[180]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, e, o, f, p, q, r int32
	var s, t, u int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128555
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l3 == d {
		c = d
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-6635) < 2 {
		c = l3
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128556
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 != l2 {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128561
	if c == 0 {
		goto b
	}
	e = Fn10760(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128563
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn11798(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128564
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128565
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn10783(m, l1, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128566
	r = Fn8460(m)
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
func Fn12013(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var h, u, b, v, d, i, e, w, x, y, z, j, A, k, c, B int32
	var l, C, f, D, E, n, o, g, p, q, r, s, t, F, G, H int32
	var I int32
	var J, K, L float64
	h = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 398152058273794
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 92703
	e = Fn3618(m, d, i+-1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 92705
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-6267) < 2 {
		k = e
		goto e
	}
	j = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
e:
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 92706
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= 0 {
		goto d
	}
	l = (c + 19) & -8
	J = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_ne(J, l1) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 92707
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= 1 {
		goto d
	}
	K = *(*float64)(unsafe.Add(a, uint32(l)+8))
	if base.F64_eq(K, l2) != 0 {
		goto f
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 92708
	f = Fn22907(m, 82492040, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*float64)(unsafe.Add(a, uint32(b))) = l1
	E = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(E-16)+12)) = b
	if n < 1 {
		goto g
	}
	o = b
	g = (f + 19) & -8
	p = n
h:
	q = (o + 7) & -8
	L = *(*float64)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(g))) = L
	r = 8
	s = p + -1
	if s != 0 {
		o = q + r
		g = g + r
		p = s
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 92709
	t = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	Fn12147(m, l0, f, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 48
	return
d:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	return
}
func Fn12031(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var k, r, b, s, h, d, t, u, v, e, w, x, y, z, l, A int32
	var n, f, B, C, D, i, E, F, G, H, I int32
	var c, g, o, p, j, q float64
	k = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 568357317246978
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == k {
		goto a
	}
	d = Fn3477(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132332
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132333
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u < v {
		goto e
	}
	q = float64(0)
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return q
a:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
e:
	c = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132334
	e = Fn3478(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132336
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-6341) {
		n = e
		goto h
	}
	l = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	n = l
h:
	f = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132338
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+152))
	i = m.T0[D].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132339
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(i)+8))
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
	if base.F64_ne(g, float64(0)) != 0 {
		goto c
	}
	j = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132333
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F < G {
		c = j
		goto g
	}
	q = j
	goto f
d:
	j = p
	goto i
c:
	if base.F64_ge(c, g) != 0 {
		goto j
	}
	o = g
k:
	p = o
	goto d
j:
	o = c
	goto k
}
func Fn12032(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var k, s, b, t, h, d, u, v, w, e, x, y, z, A, l, B int32
	var n, f, C, D, E, i, F, G, H, I, J int32
	var c, g, o, p, q, j, r float64
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 568400266919938
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == k {
		goto a
	}
	d = Fn3477(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132342
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132343
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v < w {
		goto e
	}
	r = float64(0)
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return r
a:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
e:
	c = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132344
	e = Fn3478(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132346
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967293 < uint32(A+-6341) {
		n = e
		goto h
	}
	l = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	n = l
h:
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if f == 0 {
		j = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132347
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+152))
	i = m.T0[E].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132348
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(i)+8))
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
	if base.F64_ne(g, float64(0)) != 0 {
		goto c
	}
	q = g
j:
	j = q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132343
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G < H {
		c = j
		goto g
	}
	r = j
	goto f
d:
	q = p
	goto j
c:
	if base.F64_ge(c, g) != 0 {
		goto k
	}
	o = g
l:
	p = o
	goto d
k:
	o = c
	goto l
}
func Fn12353(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188854
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83053648)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188855
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[185]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[186])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188856
	e = Fn22911(m, 83053648)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188857
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[187]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[188])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188858
	c = Fn22911(m, 83053648)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188859
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[189]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[190])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188860
	D = Fn25510(m, 83053648)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[186]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[191])) = f
		L = *(*int32)(unsafe.Add(a, _consts[188]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12426(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var j, k, b, h, d, l, c, n, o, p, e, q, f, r, s, g int32
	var t, u, v, i, w, x, y, z int32
	_ = u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if base.F64_ge(l1, l2) == j {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 189198
	d = Fn22911(m, 82573472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189199
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189200
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189201
	p = *(*int32)(unsafe.Add(a, _consts[192]))
	e = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189203
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1982(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[193]))
	g = Fn1572(m, f, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189207
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = Fn1982(m, g, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189208
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189209
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1605(m, d, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189210
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, d)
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
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
a:
	return
}
func Fn12481(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, k, g, s, t, d, u, l, v, w, h, e, x int32
	var n, y, z, c, A, B, i, j, C, o, D, E, f, F, G int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	k = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == p {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41090
	s = Fn3474(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41091
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41092
	l = *(*int32)(unsafe.Add(a, _consts[194]))
	if l&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = l | 1
	Fn12459(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41093
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = Fn3618(m, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41095
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41096
	n = 0
	if e == n {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if base.B2i32(uint32(c+-1) < 7076)&base.B2i32(uint32(c+-841) < 4294966458)&(base.B2i32(uint32(c+-964) < 4294967179)&base.B2i32(uint32(c+-3637) < 4294964629))&base.B2i32(uint32(c+-3983) < 4294966952)&(base.B2i32(uint32(c+-6483) < 4294964798)&base.B2i32(uint32(c+-7075) < 4294966706)) != 0 {
		i = e
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A
d:
	j = Fn5061(m, h, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41098
	if j == o {
		goto c
	}
	D = Fn5022(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = 1
		goto b
	}
e:
	f = 0
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return f
c:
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
func Fn12505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 float64, l8 float64) int32 {
	a := m.M
	var i, j, b, k, l, n, o, d, p, f, q, r, s, t, g, u int32
	var c, v, w, e, x, h, y, z, A, B int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41298
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l3 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41299
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+108))
	d = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l3, l1, l2, l5, l6)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41301
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	f = Fn12890(m, d, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41302
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+112))
	g = m.T0[t].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41303
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 83058936)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41304
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn12458(m, c, f, l4, g, l7, l8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41305
	e = Fn22911(m, 83060304)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41306
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	h = Fn12180(m, float64(1.5))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn12507(m, e, c, c, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return e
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
func Fn12512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, g, c, e, q, f, r, d, s, t, u, v int32
	var h, w, x, i, j, k, y, z, A int32
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 177519588278275
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if p != 0 {
		goto c
	}
	g = b
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 41242
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q <= c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41333
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41334
	f = Fn7812(m, l1, 0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41335
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	d = Fn12494(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41337
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+68))
	h = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41339
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if f == 0 {
		goto b
	}
	Fn7816(m, f, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 41332
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if y == i {
		g = j
		c = c + k
		goto d
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn12533(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, g, r, h, i, s, d, t, u int32
	var e, v, w, x, y, z, A, B, f, C, D, j, E, F int32
	_, _ = w, y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == k {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177513
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+68))
	g = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177514
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn1583(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177515
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177516
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177517
	e = Fn1572(m, d, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177518
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177519
	w = Fn1586(m, e, 32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177520
	y = Fn1572(m, e, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177521
	A = Fn1573(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = A
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return j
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177523
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	C = Fn3631(m, f)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		j = C
		goto d
	}
a:
	return 0
}
func Fn12630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, d, p, q, r, f, s, g, t, u, v int32
	var h, w, x, y, c, z, i, A, B, C, j, D, E int32
	_ = u
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191641
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	e = Fn16348(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191642
	d = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191643
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191644
	r = *(*int32)(unsafe.Add(a, _consts[196]))
	f = Fn1572(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191646
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191648
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = Fn1586(m, g, 41)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191649
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1573(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191650
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	x = Fn12844(m, h, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
d:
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191651
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn22911(m, 83065192)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		i = 0
		A = *(*int32)(unsafe.Add(a, _consts[2]))
		B = *(*int32)(unsafe.Add(a, _consts[3]))
		C = base.I32_div_s(c-B, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = l3
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
		j = c
		goto d
	}
a:
	return 0
}
func Fn12778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, b, k, g, l, n, o, d, c, p, q, r, s, t, h int32
	var u, v, e, w, x, y, z, f, A, B, C, D int32
	var E float64
	_, _, _ = i, s, E
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184886
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	l = int32(*(*uint8)(unsafe.Add(a, _consts[197])))
	if l&g != 0 {
		goto c
	}
	Fn12779(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184888
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == o {
		goto b
	}
	c = Fn15345(m, d, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184889
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184890
	q = Fn15346(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184891
	s = Fn15347(m, c, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184892
	h = Fn15347(m, c, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	E = Fn12548(m, h, float64(3))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184894
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184895
	e = Fn22911(m, 82591976)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184896
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	x = *(*int32)(unsafe.Add(a, _consts[199]))
	Fn1605(m, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184897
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184898
	f = Fn22911(m, 82587408)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184899
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184900
	Fn22925(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, k, b, l, d, n, o, p, q, r, e, s, j, f, t, g int32
	var c, u, h, v, w, x, y, z, A, B, C int32
	_ = z
	i = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 445023036375044
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == i {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-5089) {
		e = d
		goto d
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103616
	if l1 != 0 {
		goto e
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103618
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == 0 {
		goto b
	}
	f = Fn13216(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103619
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103620
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	c = Fn22911(m, 83096320)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = 0
	v = *(*int32)(unsafe.Add(a, _consts[200]))
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103623
	if g == h {
		goto b
	}
	z = Fn3413(m, g, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103616
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103618
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	goto b
a:
	return
}
func Fn13375(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28721
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83098456)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28722
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[201])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28723
	e = Fn22911(m, 83098456)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28724
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[202]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[203])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 28725
	c = Fn22911(m, 83098456)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28726
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[204]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[205])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28727
	D = Fn25510(m, 83098456)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[201]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[206])) = f
		L = *(*int32)(unsafe.Add(a, _consts[203]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13432(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, h, i, o, e, p, c, q, r, s, f, t, g int32
	var u, j, v, d, w, x, y, z, A, B, C, D, E int32
	_, _, _ = k, x, z
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 117999931490307
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn1583(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27475
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27476
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27477
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27478
	s = *(*int32)(unsafe.Add(a, _consts[207]))
	f = Fn1572(m, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27480
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27482
	if g == j {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[208]))
	d = Fn1572(m, g, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27483
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27484
	x = Fn1626(m, d, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27485
	z = Fn1586(m, d, 93)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 27486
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
func Fn13468(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41445
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83103192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41446
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[209]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[125])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41447
	e = Fn22911(m, 83103192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41448
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[210]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[139])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41449
	c = Fn22911(m, 83103192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41450
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[211])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41451
	D = Fn25510(m, 83103192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[125]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[212])) = f
		L = *(*int32)(unsafe.Add(a, _consts[139]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13471(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191541
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83103488)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191542
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[90]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[213])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191543
	e = Fn22911(m, 83103488)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191544
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[214]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[215])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191545
	c = Fn22911(m, 83103488)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191546
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[216]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[217])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191547
	D = Fn25510(m, 83103488)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[213]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[218])) = f
		L = *(*int32)(unsafe.Add(a, _consts[215]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13569(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41452
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83108384)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41453
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[90]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[219])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41454
	e = Fn22911(m, 83108384)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[210]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[220])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41456
	c = Fn22911(m, 83108384)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[214]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[221])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41458
	D = Fn25510(m, 83108384)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[219]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[222])) = f
		L = *(*int32)(unsafe.Add(a, _consts[220]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, e, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z float64
	_ = l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92781
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92782
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3617(m, d, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92783
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 83104688)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92785
	if l2 == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	t = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92786
	if l3 == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	v = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92787
	if l4 == 0 {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	x = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = y
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = w
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92790
	if d == 0 {
		goto b
	}
	l = Fn3413(m, d, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn13629(m, d)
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
func Fn14109(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, j, b, k, e, l, n, o, c, p, q, r, s, f, t, d int32
	var u, v, w, x, g, y, i, z, A int32
	var B float64
	_ = n
	h = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 685386586128385
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 684707981295617
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if e == h {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+44))
	n = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	o = *(*int32)(unsafe.Add(a, _consts[223]))
	if l != o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159580
	c = Fn14108(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159582
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	f = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159583
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	i = f + 8
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	B = *(*float64)(unsafe.Add(a, uint32(i)))
	m.G0 = b + 48
	return B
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159584
	d = Fn14108(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159586
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+152))
	g = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159587
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	i = g + 16
	goto d
b:
	return float64(0)
}
func Fn14117(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, j, b, k, e, l, n, o, c, p, q, r, s, f, t, d int32
	var u, v, w, x, g, y, i, z, A int32
	var B float64
	_ = n
	h = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 685425240834049
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 684707981295617
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if e == h {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+44))
	n = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	o = *(*int32)(unsafe.Add(a, _consts[223]))
	if l != o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159589
	c = Fn14108(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159591
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	f = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159592
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	i = f + 16
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	B = *(*float64)(unsafe.Add(a, uint32(i)))
	m.G0 = b + 48
	return B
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159593
	d = Fn14108(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159595
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+152))
	g = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159596
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	i = g + 8
	goto d
b:
	return float64(0)
}
func Fn14182(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126400
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83135680)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[224]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[225])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126402
	e = Fn22911(m, 83135680)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126403
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[226])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126404
	c = Fn22911(m, 83135680)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[227]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[228])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126406
	D = Fn25510(m, 83135680)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[225]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[229])) = f
		L = *(*int32)(unsafe.Add(a, _consts[226]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14301(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109488
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83140992)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[209]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[230])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109490
	e = Fn22911(m, 83140992)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109491
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[210]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[231])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109492
	c = Fn22911(m, 83140992)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109493
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[232])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109494
	D = Fn25510(m, 83140992)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[230]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[233])) = f
		L = *(*int32)(unsafe.Add(a, _consts[231]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14373(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, l, b, n, g, o, c, p, q, r, e, s, j, t, u, v int32
	var w, x, d, k, y, z, h, A, B, C, D, f, E, F int32
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108880
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l0 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108881
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	g = Fn14421(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108883
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108884
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108885
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		f = 0
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108886
	e = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = 0
	if e == j {
		d = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-5567) {
		d = e
		goto d
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108888
	k = 1
	y = Fn14461(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108889
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108890
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	A = Fn14373(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		f = k
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108885
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C < D {
		goto e
	}
	f = 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return f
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
func Fn14744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, q, c, r, s, t, f, d, u, j, v, w int32
	var x, y, z, g, h, k, A, i, B, C, l, D, E int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 131535
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131536
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn14743(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131538
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131539
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131540
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s < t {
		goto d
	}
	l = 2147483647
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return l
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
d:
	f = 2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131541
	d = Fn3478(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131542
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	if d == j {
		g = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-6041) {
		g = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131544
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	k = Fn14740(m, h, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131545
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if f < k {
		goto g
	}
	i = k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131540
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		f = i
		goto f
	}
	l = i
	goto e
g:
	i = f
	goto h
}
func Fn14745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, q, c, r, s, t, f, d, u, j, v, w int32
	var x, y, z, g, h, k, A, i, B, C, l, D, E int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 131546
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn14743(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131549
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131550
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131551
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s < t {
		goto d
	}
	l = -2147483648
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return l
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
d:
	f = -2147483648
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131552
	d = Fn3478(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131553
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	if d == j {
		g = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-6041) {
		g = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131555
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	k = Fn14740(m, h, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131556
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if k < f {
		goto g
	}
	i = k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131551
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		f = i
		goto f
	}
	l = i
	goto e
g:
	i = f
	goto h
}
func Fn14751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, q, c, r, s, t, f, d, u, j, v, w int32
	var x, y, z, g, h, k, A, i, B, C, l, D, E int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 131524
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131525
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn14743(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131527
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131528
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131529
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s < t {
		goto d
	}
	l = 2147483647
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return l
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
d:
	f = 2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131530
	d = Fn3478(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131531
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	if d == j {
		g = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-6041) {
		g = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131533
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	k = Fn14748(m, h, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131534
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if f < k {
		goto g
	}
	i = k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131529
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		f = i
		goto f
	}
	l = i
	goto e
g:
	i = f
	goto h
}
func Fn15081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, n, e, o, h, p, f, q, c, r, s, t, u int32
	var v, i, w, d, x, y, z, A, B, g, C int32
	_ = v
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7588
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, _consts[234]))
	e = Fn5759(m, l2, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7589
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	h = Fn5742(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7590
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	f = Fn15052(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7591
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 83174496)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7592
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn9313(m, c, l1, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7593
	t = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if t&1 != 0 {
		goto c
	}
	Fn12398(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7594
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 214778429571072
	d = Fn22911(m, 83173592)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	g = c
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 48
	return g
a:
	return 0
}
func Fn15332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, f, p, g, q, h, r, s, t int32
	var c, u, v, w, x, e, y, z, A int32
	_ = s
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26319
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = Fn22911(m, 82577544)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26320
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	n = int32(*(*uint8)(unsafe.Add(a, _consts[236])))
	if n&1 != 0 {
		goto b
	}
	Fn2562(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26321
	f = *(*int32)(unsafe.Add(a, _consts[237]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1763(m, d, l0, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26322
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn15335(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26323
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn22911(m, 83189352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26324
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 95077691031552
	c = Fn22911(m, 83195264)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26325
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83189608)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26326
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn15336(m, e, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 48
		return e
	}
a:
	return 0
}
func Fn15385(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, d, c, q, e, r, s, f, t, u, v, w, x int32
	var y, g, z, i, j, A, h, B, k, C, l, D, E int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 94905892339715
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == n {
		goto b
	}
	c = Fn1642(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22099
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	r = Fn21073(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	if c == f {
		l = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22100
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[238]))
	x = Fn1952(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22103
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = c
e:
	j = Fn1953(m, i, 8211, 45)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22104
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	h = Fn22911(m, 83347544)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22105
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn19194(m, h, j, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = h
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return l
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22101
	g = Fn1703(m, c, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22103
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	i = g
	goto e
}
func Fn15455(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22330
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83194384)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22331
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[239]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[240])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22332
	e = Fn22911(m, 83194384)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22333
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[241]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[242])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22334
	c = Fn22911(m, 83194384)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22335
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[88]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[243])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22336
	D = Fn25510(m, 83194384)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[240]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[244])) = f
		L = *(*int32)(unsafe.Add(a, _consts[242]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15746(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, c, l, n, o, p, q, r, s int32
	var t, u, v, w, d, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	_, _, _, _, _, _, _, _ = o, q, s, u, z, B, D, F
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 164014
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164015
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164016
	o = Fn1586(m, c, 40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164017
	q = Fn1626(m, c, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164018
	s = Fn1586(m, c, 44)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164019
	u = Fn1626(m, c, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164020
	w = *(*int32)(unsafe.Add(a, _consts[245]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164021
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164022
	z = Fn1626(m, d, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164023
	B = Fn1586(m, d, 44)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164024
	D = Fn1626(m, d, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164025
	F = Fn1586(m, d, 41)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164026
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	H = Fn1573(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return H
}
func Fn15829(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, p, q, d, r, s, t, u, v int32
	var e, w, x, y, z, A, f, B, C, D, E, F, g, G, H, I int32
	var J, K, L, h, N, O int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 694019470393345
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+112))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161591
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+112))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161593
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+112))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161595
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+112))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161597
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+112))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		h = G
		goto d
	}
c:
	h = 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return h
b:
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
}
func Fn16024(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161521
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83223112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[99]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[246])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161523
	e = Fn22911(m, 83223112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[247]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[248])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161525
	c = Fn22911(m, 83223112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161526
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[249]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[250])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161527
	D = Fn25510(m, 83223112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[246]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[251])) = f
		L = *(*int32)(unsafe.Add(a, _consts[248]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16099(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var j, k, b, l, g, n, h, o, e, p, c, q, f, r, d, s int32
	var i, t, u, v, w, x int32
	var y, z, A, B float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181213
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l0 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181214
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	g = Fn13573(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181215
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn13574(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = Fn13525(m, g, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181217
	c = Fn22911(m, 83102656)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181218
	y = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	z = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181220
	if e == 0 {
		goto b
	}
	f = Fn13529(m, e, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181221
	d = Fn22911(m, 83102656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181222
	A = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	B = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = B
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181224
	if f == 0 {
		goto b
	}
	i = Fn13529(m, f, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181225
	u = Fn16081(m, i, l1)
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
func Fn16146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64) int32 {
	a := m.M
	var k, l, b, n, g, o, h, p, c, q, i, r, s, e, t, j int32
	var u, v, w, x, y, d, z, A, B, C, f, D, E int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181564
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[252]))
	if g&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[252])) = g | 1
	Fn16080(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181565
	h = Fn13525(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181567
	if l2 == 0 {
		goto c
	}
	c = Fn3477(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181568
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181569
	i = 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(r < s) == 0 {
		f = i
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181570
	e = Fn3478(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = 0
	if e == j {
		d = j
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-7109) < 2 {
		d = e
		goto e
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
e:
	if d == l3 {
		goto b
	}
	if d == l4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181572
	z = Fn16154(m, h, d, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	f = 0
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return f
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
f:
	f = i
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181569
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		goto h
	}
	goto f
	goto f
}
func Fn16239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	a := m.M
	var d, p, b, q, r, s, t, e, h, u, v, w, x, y, z, A int32
	var i, B, C, D, j, E, F, g, G, H, I int32
	var J, c, f, k, l, n, K, o float64
	d = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183663
	if l4 == d {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	if e == h {
		i = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183664
	x = int32(*(*uint8)(unsafe.Add(a, _consts[252])))
	if x&1 != 0 {
		goto g
	}
	Fn16163(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183665
	z = Fn16196(m, l2, l3, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = z
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	J = *(*float64)(unsafe.Add(a, uint32(l4)+32))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = J
	c = float64(1)
	f = *(*float64)(unsafe.Add(a, uint32(l4)+24))
	if base.F64_ne(c, c) != 0 {
		l = c
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto b
	}
	n = f
h:
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = n
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	D = *(*int32)(unsafe.Add(a, _consts[253]))
	if C != D {
		g = B
		goto d
	}
	j = 0
	E = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if E == j {
		g = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183666
	K = Fn16227(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	g = base.F64_gt(K, base.F64_add(o, o))
d:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = G
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(g)
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
c:
	n = l
	goto h
b:
	if base.F64_ge(c, f) != 0 {
		goto i
	}
	k = f
j:
	l = k
	goto c
i:
	k = c
	goto j
}
func Fn16375(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, i, j, r, s, k, t, d, u, v, e, w, x int32
	var l, f, y, z, g, c, A, n, B, C, D, h, E, F int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48116
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = *(*int32)(unsafe.Add(a, _consts[254]))
	if j&i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[254])) = j | 1
	Fn16368(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48117
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	s = *(*int32)(unsafe.Add(a, _consts[255]))
	k = Fn2171(m, l0, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == -1 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48119
	d = k + 3
	u = Fn1709(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= d {
		g = d
		goto d
	}
	e = d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48120
	w = Fn1702(m, l0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = w + -35
	if 28 < uint32(l) {
		goto g
	}
	if int32(1)<<(uint(l)%32)&268439553 != 0 {
		g = e
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48119
	f = e + 1
	y = Fn1709(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f < y {
		e = f
		goto f
	}
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48121
	c = Fn1706(m, l0, d, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48123
	n = Fn1729(m, c, 64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n == -1 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48124
	C = Fn1703(m, c, n+1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return h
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
func Fn16437(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, s, b, t, c, f, d, u, g, k, v, h, e, l, n, o int32
	var i, p, w, q, x, r, y, z, A, B int32
	j = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146791
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if c == j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146792
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	d = Fn22911(m, 83285088)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146793
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146794
	k = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	Fn17752(m, d, k, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146796
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h != 0 {
		n = h
		o = d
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146797
	i = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	p = Fn16436(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	x = 0
	r = *(*int32)(unsafe.Add(a, _consts[256]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146799
	if i == x {
		goto b
	}
	y = Fn18014(m, i, p, r, 0, o, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146795
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = e
	o = l
	goto c
a:
	return 0
}
func Fn16438(m *base.Module, l0 int32) float64 {
	a := m.M
	var q, r, b, s, d, e, i, t, f, u, j, k, g, l, c, v int32
	var n, h, o, w, x, y, z, A, B int32
	var p int64
	var C float64
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 630501199052805
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == q {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146801
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	i = Fn16436(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146802
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[256]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if f == u {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146803
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if e == 0 {
		goto a
	}
	c = Fn18014(m, e, i, j, 0, k, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146806
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == n {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146808
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	C = m.T0[y].(func(*base.Module, int32, int32) float64)(m, c, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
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
func Fn16448(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, b, o, e, f, i, p, j, k, q, c, r, s, t, g int32
	var u, d, v, l, w, x, y, z, A, B, C, D int32
	_, _ = w, y
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 630651522908164
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == h {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146837
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	i = Fn12489(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146838
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn1583(m, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146839
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146840
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146841
	t = *(*int32)(unsafe.Add(a, _consts[257]))
	g = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146843
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	d = Fn1572(m, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146844
	if d == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146845
	w = Fn1586(m, d, 32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146846
	y = Fn1572(m, d, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 146847
	A = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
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
func Fn16565(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132800
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83246256)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[258])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132802
	e = Fn22911(m, 83246256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132803
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[259]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[260])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132804
	c = Fn22911(m, 83246256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132805
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[224]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[261])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132806
	D = Fn25510(m, 83246256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[258]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[262])) = f
		L = *(*int32)(unsafe.Add(a, _consts[260]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16835(m *base.Module) int32 {
	a := m.M
	var j, k, b, l, d, n, o, p, c, q, e, r, s, t, u, g int32
	var v, w, x, h, f, y, z, A, B, i, C, D, E, F, G int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 59605
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = Fn22911(m, 83202992)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	o = Fn25510(m, 83183456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59607
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn22911(m, 83202184)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59608
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	s = *(*int32)(unsafe.Add(a, _consts[263]))
	t = *(*int32)(unsafe.Add(a, _consts[264]))
	Fn15624(m, e, 1, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(g)
	h = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59609
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	f = Fn22911(m, 83202184)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59610
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	z = *(*int32)(unsafe.Add(a, _consts[265]))
	A = *(*int32)(unsafe.Add(a, _consts[266]))
	Fn15624(m, f, 1, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59611
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn15648(m, d, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn16951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, h, b, i, j, c, k, l, e, n, o, p, q, f, r, s int32
	var t, u, v, w, x, y, z, g, A, B, C, D, E, F int32
	var G, H, I, J float64
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149449
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l5 == d {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	c = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	e = 2048
	n = base.I32_div_s(l0-l, e)
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(l0-p, e)
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149451
	if l2 == c {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+40)))
	if r == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149453
	G = Fn16952(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149454
	H = Fn16953(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn16954(m, l6, G, H)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
d:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149456
	I = Fn16952(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149457
	J = Fn16953(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn16955(m, l6, I, J)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		g = y
		goto d
	}
a:
	return
}
func Fn16957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, j, k, c, d, e, v, w, x, y, f, g, h, l int32
	var z, i, n, o, A, p, B, C, D, E, F, G, q, r, H int32
	var s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != 0 {
		q = j
		r = k
		goto c
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149461
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149463
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	v = Fn16531(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != -1 {
		f = d
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149465
	if d == 0 {
		goto a
	}
	x = Fn16960(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = x
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149467
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if g == 0 {
		goto a
	}
	l = Fn16409(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149469
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if i == 0 {
		goto a
	}
	o = Fn16418(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149471
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if h == 0 {
		goto a
	}
	p = Fn18015(m, h, l, f, n, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(l0-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = G
	r = p
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 48
	return r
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
func Fn17110(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, g, d, n, o, p, q, c, r, h, s, t, u int32
	var v, w, x, y, z, A, e, B, C, D, E, F, G, f, H, i int32
	var I, J int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 638455478484995
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == j {
		goto b
	}
	d = Fn16992(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148654
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	c = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148655
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148656
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	i = 0
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return i
b:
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148657
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148658
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		f = x
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-6227) {
		f = e
		goto c
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != H {
		h = f
		goto d
	}
	i = h
	goto f
}
func Fn17229(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161598
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83266560)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[267]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[268])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161600
	e = Fn22911(m, 83266560)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[269]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[270])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161602
	c = Fn22911(m, 83266560)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[271]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[272])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161604
	D = Fn25510(m, 83266560)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[268]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[273])) = f
		L = *(*int32)(unsafe.Add(a, _consts[270]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17393(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, e, f, l, n, g, c, o, p, q, r, s, t int32
	var u, v, w, x, y, z, h, A, B, d, C, D int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 643811302703106
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149900
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	l = Fn17389(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149902
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn16991(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[274]))
	if f != p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149903
	q = Fn17388(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149905
	if c == 0 {
		goto b
	}
	s = Fn15501(m, c, base.F64_convert_i32_s(q^-1))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return d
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149909
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn17390(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149910
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+80))
	d = B
	goto c
a:
	return 0
e:
	u = *(*int32)(unsafe.Add(a, _consts[275]))
	if f == u {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149906
	v = Fn17387(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149908
	if c == 0 {
		goto b
	}
	x = base.I32_div_s(v, int32(-2))
	y = Fn15501(m, c, base.F64_convert_i32_s(x))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto c
}
func Fn17588(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108199
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83278200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[276])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108201
	e = Fn22911(m, 83278200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108202
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[277]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[278])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108203
	c = Fn22911(m, 83278200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108204
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[279]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[280])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108205
	D = Fn25510(m, 83278200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[276]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[281])) = f
		L = *(*int32)(unsafe.Add(a, _consts[278]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17599(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132818
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83278904)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132819
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[282]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[283])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132820
	e = Fn22911(m, 83278904)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132821
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[284]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[285])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132822
	c = Fn22911(m, 83278904)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132823
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[286]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[287])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132824
	D = Fn25510(m, 83278904)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[283]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[288])) = f
		L = *(*int32)(unsafe.Add(a, _consts[285]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17675(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, p, g, q, e, r, f, h, c, s, i int32
	var t, u, j, v, w, x, y, z, A, B int32
	_, _ = k, w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45153
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45154
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45155
	g = *(*int32)(unsafe.Add(a, _consts[289]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[289])) = g | 1
	Fn17686(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45156
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[290]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if e == r {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	c = Fn5061(m, f, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45159
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45160
	t = Fn5018(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45161
	j = Fn5012(m, c, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45163
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == 0 {
		goto b
	}
	w = Fn3413(m, d, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45160
	y = Fn5018(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return d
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
func Fn17678(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, f, g, h, t, d, u, i, v, w, j int32
	var e, x, y, k, c, z, l, A, B, C, D, E, n, F, G int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 43524
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = int32(*(*uint8)(unsafe.Add(a, _consts[291])))
	if r&1 != 0 {
		goto c
	}
	Fn17594(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43525
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[292]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn17674(m, l0, g, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		n = h
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 43526
	d = Fn17649(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43527
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = *(*int32)(unsafe.Add(a, _consts[293]))
	if i&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[293])) = i | 1
	Fn17679(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43529
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[294]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == w {
		goto b
	}
	e = Fn17680(m, d, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43531
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[295]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if e == y {
		goto b
	}
	c = Fn17681(m, e, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43533
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if c == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+100))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = D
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
}
func Fn18020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, c, e, l, n, o, p, h, q, r, s, t, u int32
	var f, v, w, x, y, i, z, A, B, d, C, D int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 96884
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == g {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c == 0 {
		d = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96885
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn5507(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	n = Fn5548(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[296]))
	if n != p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96888
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn5507(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96889
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	r = Fn18021(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != r {
		d = 0
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96891
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn5544(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96892
	f = Fn5544(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	w = Fn5548(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[296]))
	if w != y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96895
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn5507(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96896
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	A = Fn5544(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i != A {
		d = 0
		goto c
	}
d:
	d = 1
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return d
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
func Fn18056(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, c, p, q, r, s, t, u, v int32
	var e, f, w, g, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 381405980786692
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	d = Fn22911(m, 83201928)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88804
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	n = Fn25510(m, 83183456)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn22907(m, n, 3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88805
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	q = Fn15626(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88806
	f = Fn22911(m, 83202440)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88807
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn18058(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88808
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn15628(m, f, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88809
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	D = Fn15626(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88810
	Fn15239(m, d, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn18241(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109705
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83302264)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109706
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[85]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[297])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109707
	e = Fn22911(m, 83302264)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109708
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[298]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[299])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109709
	c = Fn22911(m, 83302264)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[300]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[301])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109711
	D = Fn25510(m, 83302264)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[297]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[302])) = f
		L = *(*int32)(unsafe.Add(a, _consts[299]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18540(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203786
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83316896)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[303]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[304])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203788
	e = Fn22911(m, 83316896)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203789
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[305]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[306])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203790
	c = Fn22911(m, 83316896)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[307]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[308])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203792
	D = Fn25510(m, 83316896)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[304]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[309])) = f
		L = *(*int32)(unsafe.Add(a, _consts[306]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18683(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var f, i, b, j, c, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w int32
	var x, y, g, h float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190000
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l4 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190001
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l3 == 0 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190002
	y = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	g = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190003
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l2, h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190004
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190005
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190006
	e = Fn22911(m, 83119296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(y, h)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(x, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190009
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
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
func Fn18687(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var f, i, b, j, c, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w int32
	var x, y, g, h float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189763
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l4 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189764
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l3 == 0 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189765
	y = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	g = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189766
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l2, h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189767
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189769
	e = Fn22911(m, 83119296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189770
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(y, h)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(x, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189772
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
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
func Fn18692(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var f, i, b, j, c, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w int32
	var x, y, g, h float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189809
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l4 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189810
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l3 == 0 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189811
	y = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	g = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l2, h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189813
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189814
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189815
	e = Fn22911(m, 83119296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(y, h)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(x, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189818
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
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
func Fn19042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, h, d, s, f, i, t, u, v, w, x, y, z int32
	var e, j, A, B, C, D int32
	var k, c, g, l, n, o, E, F float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 739730807324675
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == p {
		goto b
	}
	d = Fn13722(m, h, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172233
	i = Fn22911(m, 83101624)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172234
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	k = float64(0)
	Fn13485(m, i, k, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172236
	j = Fn22911(m, 83101624)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172238
	if e == 0 {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(c, c) != 0 {
		n = c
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
	o = g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172239
	E = *(*float64)(unsafe.Add(a, uint32(e)+16))
	F = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn13485(m, j, o, base.F64_add(F, E))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172235
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+152))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
	goto f
d:
	o = n
	goto g
c:
	if base.F64_ge(c, g) != 0 {
		goto h
	}
	l = g
i:
	n = l
	goto d
h:
	l = c
	goto i
}
func Fn19197(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, o, b, p, d, q, r, h, i, e, s, t, c, u, j, k int32
	var v, l, w, x, n, y, z, A, B, C, D, E, F, G, f, H int32
	var I int32
	var J int64
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 42803644071940
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == g {
		goto d
	}
	q = Fn1709(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		f = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9967
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	e = Fn5754(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9968
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	c = Fn22911(m, 83347544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9969
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn19199(m, c, e, k, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	n = 2048
	y = base.I32_div_s(l0-x, n)
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(c-A, n)
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = C
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return f
d:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = l0
	goto c
a:
	return 0
e:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l0
	goto b
}
func Fn19354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, r, s, f, t, g int32
	var u, d, v, w, e, x, y, z, A, B, C, D int32
	_, _, _ = h, r, y
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26257
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1721(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26259
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26260
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	n = *(*int32)(unsafe.Add(a, _consts[310]))
	o = Fn2169(m, l0, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26261
	q = *(*int32)(unsafe.Add(a, _consts[310]))
	r = Fn1723(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26262
	f = Fn1583(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26263
	g = Fn19353(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26264
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26266
	e = Fn1572(m, d, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26268
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	y = Fn1572(m, e, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26269
	A = Fn1573(m, d)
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
func Fn19431(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, l, n, o, p, c, q, e, r, s, f, d, g int32
	var t, h, u, v, w, x, y, z, A, B int32
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 22166
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn19379(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22167
	n = *(*int32)(unsafe.Add(a, _consts[311]))
	Fn19382(m, l0, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22168
	Fn19379(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22169
	c = Fn22911(m, 83347544)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22170
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn19367(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22171
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	s = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 80556406603777
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22172
	Fn19194(m, c, e, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 22173
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22174
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	u = Fn19682(m, l1, l2, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[2]))
		y = *(*int32)(unsafe.Add(a, _consts[3]))
		z = base.I32_div_s(l0-y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 48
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
func Fn19538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, f, g, p, d, q, r, h, s int32
	var t, u, v, w, x, c, y, z, A, B, C, D, E, F, G int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	e = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30292
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, _consts[312]))
	Fn19533(m, l, l2, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30293
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30294
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o <= 0 {
		goto b
	}
	f = (l2 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30295
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	p = *(*int32)(unsafe.Add(a, _consts[312]))
	d = Fn19534(m, p, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r <= 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30297
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	s = *(*int32)(unsafe.Add(a, _consts[312]))
	t = Fn19535(m, s, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30299
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+108))
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30301
	if c != 0 {
		goto d
	}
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
d:
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+144))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return E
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
}
func Fn19541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, f, g, p, d, q, r, h, s int32
	var t, u, v, w, x, c, y, z, A, B, C, D, E, F, G int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	e = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30302
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, _consts[313]))
	Fn19533(m, l, l2, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30303
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30304
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o <= 0 {
		goto b
	}
	f = (l2 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	p = *(*int32)(unsafe.Add(a, _consts[313]))
	d = Fn19534(m, p, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30306
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r <= 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	s = *(*int32)(unsafe.Add(a, _consts[313]))
	t = Fn19535(m, s, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30309
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+136))
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30311
	if c != 0 {
		goto d
	}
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
d:
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+144))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return E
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
}
func Fn19686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, c, l, n, e, o, p, q, r, s, t, d, u int32
	var f, v, g, w, x, h, y, z, A int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 11734
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83361288)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11735
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11736
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn19197(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11737
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn19363(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 11738
	Fn19379(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11739
	r = *(*int32)(unsafe.Add(a, _consts[314]))
	Fn19382(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11740
	Fn19379(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11741
	d = Fn22911(m, 83347544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11742
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	f = Fn19367(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11743
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn19365(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11744
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn19194(m, d, f, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11745
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn19682(m, l0, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11746
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn19439(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
}
func Fn20520(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, i, b, j, k, l, n, o, c, p, q, r, s, t, u, d int32
	var e, f, v, w, g, x, y, z, A, B, C, D, E, F, G, H int32
	_, _, _ = k, n, u
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161177
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = Fn4163(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161178
	n = Fn4163(m, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161179
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161180
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = Fn20521(m, l2, l3)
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
	u = base.B2i32(c < 1)
	if c < 1 {
		goto c
	}
	d = l2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if c < 1 {
		goto e
	}
	e = l3
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161181
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161182
	f = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = Fn12457(m, f, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161183
	A = Fn17649(m, l5)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[2]))
		E = *(*int32)(unsafe.Add(a, _consts[3]))
		F = base.I32_div_s(l0-E, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l6
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
		G = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = l3
	goto d
e:
	e = l2
	goto f
}
func Fn20550(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103244
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83417248)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103245
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[315]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[316])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103246
	e = Fn22911(m, 83417248)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103247
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[317]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[318])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103248
	c = Fn22911(m, 83417248)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103249
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[319]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[320])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103250
	D = Fn25510(m, 83417248)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[316]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[321])) = f
		L = *(*int32)(unsafe.Add(a, _consts[318]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, f, g, d, o, h, p, c, q, r, s, t int32
	var u, v, w int32
	var i int64
	var e float64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[322]))
	if l1 != n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161208
	if l2 == 0 {
		goto b
	}
	f = 161210
	g = 161209
	e = float64(-8)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	d = Fn13603(m, l2, e, float64(4))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	h = Fn13603(m, l2, e, float64(-4))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161214
	c = Fn22911(m, 83119808)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161215
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn13868(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161216
	Fn13874(m, c, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 161217
	Fn13874(m, c, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161218
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn13874(m, c, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return c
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161211
	if l2 == 0 {
		goto b
	}
	f = 161213
	g = 161212
	e = float64(8)
	goto d
a:
	return 0
}
func Fn20609(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, d, p, q, r, s, t, u, f, v, w int32
	var g, e, x, i, y, z, A, B, C, h, D, j, E, F, G int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 103229
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn12007(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103230
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103231
	d = Fn3618(m, l0, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = k
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-4653) < 2 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103233
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103234
	Fn12009(m, c, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w < 2 {
		goto e
	}
	g = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn3618(m, l0, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = 0
	if e == i {
		h = i
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-4653) < 2 {
		h = e
		goto d
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
d:
	Fn12011(m, c, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j < E {
		g = j
		goto f
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return c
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
}
func Fn20745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, j, b, k, l, n, o, p, q, c, r, d, s, e, t, u int32
	var v, w, x, y, z, h, A, B, C, f, D, E int32
	var i int64
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 334616607064068
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l1 == g {
		c = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 1466 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77910
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	r = *(*int32)(unsafe.Add(a, _consts[323]))
	d = Fn20718(m, r, l3, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77911
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77912
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn20622(m, c, d, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77914
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l0 == 0 {
		goto c
	}
	u = Fn20733(m, b, c, l3, e, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return f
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77916
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	z = *(*int32)(unsafe.Add(a, _consts[323]))
	h = Fn20719(m, z, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77917
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	B = Fn8458(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77915
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[324]))
	x = Fn8458(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto d
}
func Fn20833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, g, p, q, h, r, c, s, t, u, d, v int32
	var e, w, i, x, f, y, z, A, B, C, D, E int32
	var j int64
	_ = z
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 338202904756228
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l2 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78745
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[325]))
	g = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78746
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = *(*int32)(unsafe.Add(a, _consts[326]))
	h = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78747
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78748
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78749
	u = *(*int32)(unsafe.Add(a, _consts[327]))
	d = Fn1572(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78751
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78753
	if e == i {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[328]))
	f = Fn1572(m, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78755
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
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
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 78756
	B = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return B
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
func Fn21593(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, b, i, j, k, c, l, n, o, p, q, g, d, r, s int32
	var t, u, v, e, w, x, y, z, A, B int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 406205121953796
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l1 == f {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94578
	c = Fn22911(m, 83460856)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94579
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn21424(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94580
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[329])))
	if p&1 != 0 {
		goto d
	}
	Fn21711(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94581
	g = *(*int32)(unsafe.Add(a, _consts[330]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn22911(m, 83466272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94582
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21719(m, d, base.F32_div(base.F32_convert_i32_s(o), float32(255)))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94584
	if c == 0 {
		goto b
	}
	Fn21410(m, c, g, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94585
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn21594(m, l0, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(e-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l1
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn21596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, b, i, j, k, c, l, n, o, p, q, g, d, r, s int32
	var t, u, v, e, w, x, y, z, A, B int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 406067683000324
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l1 == f {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94546
	c = Fn22911(m, 83460856)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn21424(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94548
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[329])))
	if p&1 != 0 {
		goto d
	}
	Fn21711(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94549
	g = *(*int32)(unsafe.Add(a, _consts[331]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn22911(m, 83466272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21719(m, d, base.F32_div(base.F32_convert_i32_s(o), float32(255)))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94552
	if c == 0 {
		goto b
	}
	Fn21410(m, c, g, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94553
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn21594(m, l0, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = v
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(e-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l1
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn22119(m *base.Module, l0 int32) {
	a := m.M
	var g, l, b, n, c, h, o, p, q, r, d, i, s, t, u, v int32
	var e, j, w, x, y, z, f, k, A, B, C, D, E, F int32
	_, _, _, _ = q, u, y, C
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 858121580838914
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn2054(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199799
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[332]))
	q = Fn3462(m, c, p, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199800
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = Fn2054(m, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199802
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[333]))
	u = Fn3462(m, d, t, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199803
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = Fn2054(m, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199805
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[334]))
	y = Fn3462(m, e, x, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199806
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	k = Fn2054(m, 3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199808
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[335]))
	C = Fn3462(m, f, B, k)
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
func Fn22288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, f, n, c, o, d, p, q, r, s, t, g, u int32
	var v, e, w, h, i, x, y, z, A, B, C int32
	_, _ = x, z
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206391
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	f = *(*int32)(unsafe.Add(a, _consts[336]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[336])) = f | 1
	Fn22289(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206392
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206393
	c = Fn22911(m, 82675720)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	if l1 == d {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = s + t<<3
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if u&-2 != 8080 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206394
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if v&-2 == 8080 {
		h = l1
		goto f
	}
	e = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206395
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	h = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206397
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == 0 {
		goto c
	}
	x = Fn3482(m, c, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
a:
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206399
	if c == 0 {
		goto c
	}
	z = Fn3486(m, c, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, q, g, h, c, r, d, s, e, t, u int32
	var i, v, j, w, x, y, z int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 853040634527748
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = *(*int32)(unsafe.Add(a, _consts[337]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[337])) = f | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198615
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198616
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto b
	}
	g = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198617
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn21983(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198618
	d = Fn22911(m, 83480720)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn22911(m, 83494752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198620
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u <= 2 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198621
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn22520(m, e, l0, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198622
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn22068(m, d, j, c, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return d
	}
a:
	return 0
b:
	Fn22930(m)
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
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, u, b, j, k, l, v, w, e, n, c, d, x, y, z, A int32
	var B, C, D, E, o, F, p, f, G, H, I, J, K, q, r, g int32
	var s, t, L, h, N int32
	var O int64
	i = 0
	u = m.G0
	b = u - 208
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	n = b + 12
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	c = v
	d = b + 188
e:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 195310
	x = Fn22736(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	D = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 208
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
	K = int32(m.ExcTag)
	O = int64(m.ExcVals[0])
	m.ExcPending = 0
	if K == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return
g:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(E)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if c != 1 {
		goto k
	}
	F = 0
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 195311
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	f = Fn22911(m, 83511080)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 195312
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	Fn2042(m, f, l2, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 195313
	Fn22925(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	Fn95(m, o, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	q = int32(O)
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	s = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t == 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == s {
		goto l
	}
	h = 0
m:
	if h != 0 {
		goto n
	}
	Fn95(m, g, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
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
	h = t
	goto m
}
func Fn22906(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f int32
	c = 0
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 14971
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = a + 8
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, _consts[0])) = f
	m.G0 = a + 32
	return l1
}
func Fn23283(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, h, o, p, q, e, r, s, t, u int32
	var v, w, c, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, g, L, N int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33651
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83632088)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33652
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[338]))
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[339])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33653
	e = Fn22911(m, 83632088)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[340]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[341])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33655
	c = Fn22911(m, 83632088)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33656
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, _consts[342]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[343])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33657
	D = Fn25510(m, 83632088)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn22907(m, D, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[339]))
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(f-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = H
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, _consts[344])) = f
		L = *(*int32)(unsafe.Add(a, _consts[341]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn23488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, l, n, d, o, p, f, q, r, c, s int32
	var t, g, u, v, w, x, y, z, A, B int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 29548
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[345]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[345])) = e | 1
	Fn23481(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29549
	l = *(*int32)(unsafe.Add(a, _consts[346]))
	Fn23484(m, l, l1, 0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29550
	d = Fn22911(m, 83682392)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29551
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn24126(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29552
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29553
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = Fn25510(m, 82571160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, f+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= 0 {
		goto d
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29555
	Fn1608(m, l1, g, c, 1, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 29556
	Fn24109(m, l0, d, c, l2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return d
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
func Fn23610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, p, e, q, r, f, c, g, h, i, s int32
	var t, j, u, v, w, x, y, z int32
	_, _ = k, v
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37080
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = *(*int32)(unsafe.Add(a, _consts[345]))
	if d&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[345])) = d | 1
	Fn23481(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37081
	p = *(*int32)(unsafe.Add(a, _consts[347]))
	e = 3
	Fn23484(m, p, l2, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37082
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37083
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn23669(m, l1, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37084
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37085
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f <= 0 {
		goto b
	}
	c = (l2 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37086
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if f == 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37087
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn23494(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37088
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t <= 2 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37089
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn24482(m, g, i, j)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		x = *(*int32)(unsafe.Add(a, _consts[348]))
		m.G0 = b + 32
		return x
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn23755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, g, h, i, c, o, p, e, q, r, d, s, t, u int32
	var v, w, x, j, y, f, z, k, A, B int32
	_, _ = t, w
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33259
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l1 == l {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == l2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33260
	i = *(*int32)(unsafe.Add(a, _consts[349]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33261
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33262
	e = Fn1572(m, c, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33264
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[350]))
	d = Fn1572(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33266
	t = Fn1626(m, d, h+-1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33267
	v = *(*int32)(unsafe.Add(a, _consts[351]))
	w = Fn1572(m, d, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33269
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f = Fn24163(m, i, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33271
	if f == k {
		goto b
	}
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
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
a:
	return
}
func Fn23933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, g, h, i, c, o, p, e, q, r, d, s, t, u int32
	var v, w, x, j, y, f, z, k, A, B int32
	_, _ = t, w
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32425
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l1 == l {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32426
	i = *(*int32)(unsafe.Add(a, _consts[349]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32427
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32428
	e = Fn1572(m, c, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32430
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[352]))
	d = Fn1572(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32431
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32432
	t = Fn1626(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32433
	v = *(*int32)(unsafe.Add(a, _consts[351]))
	w = Fn1572(m, d, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32434
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32435
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f = Fn24163(m, i, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32437
	if f == k {
		goto b
	}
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
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
a:
	return
}
func Fn24341(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, f, c, o, g, p, q, r, i, j, d, s, t int32
	var e, u, v, w, x, y, z, A, B, C, h, D, E int32
	_, _ = v, x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 113786568572931
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == k {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26494
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26496
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[353]))
	q = Fn1714(m, g, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26497
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	d = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26498
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26499
	e = Fn1572(m, d, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26500
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26501
	v = Fn1586(m, e, 46)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26502
	x = Fn1572(m, e, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26503
	z = Fn1573(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return h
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
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = C
	goto c
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = B
	goto c
a:
	return 0
}
func Fn24442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, d, g, h, q, r, i, e, s, t int32
	var u, v, w, x, j, y, f, z, A, B int32
	var C int64
	_, _ = k, q
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30715
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30716
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l1 < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30717
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30718
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	C = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	if 16777216 < C*base.I64_extend_i32_u(l1) {
		goto d
	}
	g = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30723
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	q = Fn3482(m, c, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = g + -1
	if i != 0 {
		g = i
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30724
	e = Fn22911(m, 83686488)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[2]))
		v = *(*int32)(unsafe.Add(a, _consts[3]))
		w = base.I32_div_s(e-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return e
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30719
	j = *(*int32)(unsafe.Add(a, _consts[354]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	y = *(*int32)(unsafe.Add(a, _consts[355]))
	f = Fn24163(m, j, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30721
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	Fn22925(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, j, k, e, l, n, d, o, f, p, q, r, s int32
	var c, t, u, v, w, x, y int32
	var z, A, B int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == g {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = j + k<<3
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(l+-2657) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35180
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(n+-2657) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35182
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	f = l2
e:
	p = Fn24448(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35184
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35185
	if l0 == 0 {
		goto b
	}
	z = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35186
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	Fn23673(m, l0, z)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35187
	A = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	Fn23942(m, A<<7)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35188
	B = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	Fn23669(m, l0, B<<7)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35189
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35190
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn24451(m, l1, c)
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35183
	r = Fn24168(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto f
d:
	d = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35182
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	f = d
	goto e
a:
	return
}
func Fn25119(m *base.Module) {
	a := m.M
	var f, b, u, v, g, w, x, y, h, i, z, j, A, c, B, C int32
	var k, D, E, F, l, n, G, H, d, I, J, o, K, L, N, p int32
	var q, O, P, e, Q, R, r, S, T, U, s, t, V int32
	var W, X, Y, Z int64
	_, _, _, _, _, _, _, _ = x, E, L, T, W, X, Y, Z
	f = *(*int32)(unsafe.Add(a, _consts[356]))
	if f == 0 {
		goto e
	}
	b = f
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u == v {
		goto g
	}
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == i {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	W = m.T0[z].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(h-i), 1)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j != 0 {
		b = j
		goto f
	}
e:
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[357]))
	if c == A {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B == C {
		goto i
	}
	k = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == n {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	X = m.T0[G].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(l-n), 1)
	a = m.M
b:
	H = 0
	d = *(*int32)(unsafe.Add(a, _consts[358]))
	if d == H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if I == J {
		goto j
	}
	o = 0
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, d, o, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == q {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Y = m.T0[O].(func(*base.Module, int32, int64, int32) int64)(m, d, base.I64_extend_i32_s(p-q), 1)
	a = m.M
c:
	P = 0
	e = *(*int32)(unsafe.Add(a, _consts[359]))
	if e == P {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if Q == R {
		goto k
	}
	r = 0
	S = *(*int32)(unsafe.Add(a, uint32(e)+32))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, e, r, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s == t {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+36))
	Z = m.T0[V].(func(*base.Module, int32, int64, int32) int64)(m, e, base.I64_extend_i32_s(s-t), 1)
	a = m.M
d:
	return
a:
	return
}
func Fn25234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var f, o, i, p, b, a, q, g, r, j, s, t, u, v, w, x int32
	var y, z, A, h, B, k, l, e, c, n, C, D, E, F, G, H int32
	var I, J, K int32
	if l3 == 255 {
		if l1 < 1 {
		} else {
			h = l0
			B = l1
			k = l2
			for {
				l = *(*int32)(unsafe.Add(d, uint32(h)))
				e = 8
				c = 16711935
				n = *(*int32)(unsafe.Add(d, uint32(k)))
				C = -1
				D = 24
				E = int32(uint32(n^C) >> (uint(D) % 32))
				F = int32(uint32(l) >> (uint(D) % 32))
				G = int32(uint32(l)>>(uint(e)%32))&c*E + int32(uint32(n)>>(uint(e)%32))&c*F
				H = 8388736
				I = l&c*E + F*(n&c)
				*(*int32)(unsafe.Add(d, uint32(h))) = (G+int32(uint32(G)>>(uint(e)%32))&c+H)&-16711936 | int32(uint32(I+int32(uint32(I)>>(uint(e)%32))&c+H)>>(uint(e)%32))&c
				J = 4
				K = B + C
				if K != 0 {
					h = h + J
					B = K
					k = k + J
					continue
				}
				break
				break
			}
		}
	} else {
		if l1 < 1 {
		} else {
			f = l0
			o = l1
			i = l2
			for {
				p = *(*int32)(unsafe.Add(d, uint32(i)))
				b = 8
				a = 16711935
				q = int32(uint32(p)>>(uint(b)%32)) & a * l3
				g = 8388736
				r = q + int32(uint32(q)>>(uint(b)%32))&a + g
				j = *(*int32)(unsafe.Add(d, uint32(f)))
				s = 24
				t = int32(uint32(j) >> (uint(s) % 32))
				u = -1
				v = int32(uint32(r^u) >> (uint(s) % 32))
				w = int32(uint32(r)>>(uint(b)%32))&a*t + v*(int32(uint32(j)>>(uint(b)%32))&a)
				x = p & a * l3
				y = v*(j&a) + int32(uint32(x+int32(uint32(x)>>(uint(b)%32))&a+g)>>(uint(b)%32))&a*t
				*(*int32)(unsafe.Add(d, uint32(f))) = (w+int32(uint32(w)>>(uint(b)%32))&a+g)&-16711936 | int32(uint32(y+int32(uint32(y)>>(uint(b)%32))&a+g)>>(uint(b)%32))&a
				z = 4
				A = o + u
				if A != 0 {
					f = f + z
					o = A
					i = i + z
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, N, n, e, f, o, p, g, q, r, b, s, c, h, O, t int32
	var u, v, w, i, P, x, Q, y, z, A, B, C, D, E, j, k int32
	var R, l, S, T, U, F, G, H, I, J, K, V, L, W int32
	d = l4 >> 8
	if l5 != l3 {
		goto b
	}
	Fn25341(m, l0, d, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
b:
	n = 255
	e = l2 & n
	f = l2 >> 8
	if f == d {
		J = l3
		K = e
		goto c
	}
	o = l5 - l3
	p = 1
	g = l4 - l2
	if g < p {
		goto d
	}
	q = 256
	b = g
	s = q - e
	c = p
	h = q
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = s * o
	u = base.I32_div_s(t, b)
	v = t - u*b
	w = v >> 31
	i = w + u
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O + i
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i*(h|e) + P
	x = c + f
	Fn25341(m, l0, x, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = i + l3
	if x == d {
		I = y
		goto f
	}
	z = o << 8
	A = base.I32_div_s(z, b)
	B = z - A*b
	C = B >> 31
	D = y
	E = w&b + v
	j = f
g:
	k = C&b + B + E
	R = base.B2i32(b <= k)
	l = C + A + R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l + S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l<<8 + T
	Fn25341(m, l0, c<<1+j, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if b <= k {
		goto h
	}
	F = 0
i:
	G = l + D
	H = j + c
	if d-c != H {
		D = G
		E = k - F
		j = H
		goto g
	}
	I = G
f:
	J = I
	K = 256 - h
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	L = l5 - J
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V + L
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L*(K+l4&n) + W
	return
a:
	return
d:
	r = 0
	b = r - g
	s = e
	c = -1
	h = r
	goto e
h:
	F = b
	goto i
}
