package p141

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p140"
	"math"
	"unsafe"
)

func Fn280(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, f, g, h, i, d, n, o, e, p, q, r int32
	var s, t, u, v, w, x int32
	_, _ = q, s
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 447999448711171
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104309
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104310
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104311
	d = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104312
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104313
	e = Fn1572(m, d, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104314
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104315
	q = Fn1586(m, e, 45)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104316
	s = Fn1572(m, e, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104317
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	u = Fn1573(m, d)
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
func Fn374(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, j, b, k, d, h, l, n, o, i, p, c, q, r, s, t int32
	var e, u, v, f, w, x, y, z, A, B, C int32
	_, _ = s, x
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 394531400843267
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if d == g {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+68))
	i = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91860
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91861
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91862
	s = Fn1586(m, c, 40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91863
	e = Fn1572(m, c, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	f = Fn1572(m, e, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91867
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	x = Fn1572(m, f, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91868
	z = Fn1573(m, c)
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
func Fn439(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, c, u, f, g, v, w, h, i, j int32
	var k, l, d, n, e, x, y, z int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120706
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if r&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120707
	Fn25004(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120708
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120709
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if -1 < u {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&12 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120710
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = Fn441(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
d:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
c:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120711
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == n {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.G0 = b + 32
	return y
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
f:
	if f&112 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h == 0 {
		d = 0
		goto d
	}
	i = 0
	j = h
g:
	k = i + 1
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if l != 0 {
		i = k
		j = l
		goto g
	}
	d = k
	goto d
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, h, p, q, d, r, e, s, i, f, t int32
	var g, u, v, c, w, x int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110855
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110856
	h = Fn543(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110857
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if h != q {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110858
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110859
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = Fn552(m, l0, l1, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l3 == 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110860
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn538(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110861
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn544(m, l0, f, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110862
	Fn553(m, l0, l1, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = g
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
a:
	return 0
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
func Fn773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, l, d, n, e, c, o, f, p, q, r, g int32
	var s, t, u, v, w, x, y, z, A int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 119566
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119567
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119569
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	Fn24730(m, d, 0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119571
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = Fn24731(m, e, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119573
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == f {
		goto b
	}
	s = Fn24728(m, c, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
a:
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
}
func Fn781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, e, o, p, f, d, q, r int32
	var s, t int32
	var u, v, w, x float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128631
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128632
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn1247(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128633
	k = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128634
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128635
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	e = Fn724(m, c, n*90)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128637
	Fn1220(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128638
	u = *(*float64)(unsafe.Add(a, uint32(c)+16))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == f {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_sub(u, v)
	w = *(*float64)(unsafe.Add(a, uint32(c)+24))
	x = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_sub(w, x)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128639
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	q = Fn1247(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn936(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, d, k, l, e, n, o, p, q, f, r, s int32
	var t, u, v, w, x, c, y, z, A, B int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146687
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	k = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if k&d != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146688
	e = Fn24860(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146689
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn24907(m, l1, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146690
	p = Fn24906(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146691
	f = Fn24906(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146692
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn24920(m, f, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146693
	Fn24861(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146694
	Fn24920(m, l1, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146695
	w = Fn24906(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l1 != w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146696
	c = Fn22911(m, 82582192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146697
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146698
	Fn22925(m, c)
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
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
}
func Fn997(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, f, g, r, s, t, d, u, v, w, x, h, y int32
	var i, c, j, z, e, k, l, A, n, B, C int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141488
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = g | 1
	Fn994(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141489
	s = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if s&1 != 0 {
		goto d
	}
	Fn25009(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141490
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141492
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-5349) < 2 {
		i = d
		goto e
	}
	h = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if c != 0 {
		goto f
	}
	e = l0
	k = u
	l = 141495
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn24925(m, l0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = e
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return n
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
f:
	if c == l0 {
		n = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141493
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn997(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = j
	k = j
	l = 141494
	goto g
}
func Fn1074(m *base.Module) {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, d, q, r, s, t int32
	var u, v, e, w, x, y, z, A, B, f, C, D, E, F, G, H int32
	var I, J int32
	_ = I
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119046
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = Fn22911(m, 82537552)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119047
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[11])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119048
	d = Fn22911(m, 82537808)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119049
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = base.I32_div_s(d-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[13])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119050
	e = Fn22911(m, 82538064)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = base.I32_div_s(e-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, _consts[15])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119052
	f = Fn22911(m, 82538320)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119053
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		D = *(*int32)(unsafe.Add(a, _consts[16]))
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[4]))
		G = *(*int32)(unsafe.Add(a, _consts[5]))
		H = base.I32_div_s(f-G, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
		I = 0
		*(*int32)(unsafe.Add(a, _consts[17])) = f
		J = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1509(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, d, o, p, q, r, s int32
	var e, t, u, v, w, x, y, z int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119551
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119552
	c = Fn22911(m, 82545344)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119553
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119554
	d = Fn22911(m, 82545344)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119555
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119556
	e = Fn22911(m, 82545344)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119557
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[4]))
		w = *(*int32)(unsafe.Add(a, _consts[5]))
		x = base.I32_div_s(l0-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
		y = *(*int32)(unsafe.Add(a, _consts[18]))
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, u, i, g, h, j, k, v, l, n int32
	var d, w, x, c, f, y, z, A, B, C, D, E, e, F, G int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27522
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	Fn1639(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s != t {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if u != 0 {
		e = -1
		goto b
	}
d:
	i = 0
	if l3 == i {
		e = i
		goto b
	}
	g = l2
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27524
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = v - k
	n = l3 - h
	if l < n {
		goto f
	}
	d = n
g:
	Fn1608(m, j, k, l1, g, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + d
	c = d + h
	if l3 != c {
		goto h
	}
	e = l3
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return e
a:
	return 0
i:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = c
	goto b
f:
	d = l
	goto g
h:
	if c < 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27526
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		e = c
		goto b
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27527
	D = Fn1641(m, l0, 0, l3-c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		g = d + g
		h = c
		goto e
	}
	goto c
	goto c
}
func Fn1747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, c, l, n, o, f, g, p, h, q, r, s, t int32
	var d, u, v, w, x, e, y, z, A int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50961
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50962
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn1712(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50964
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = Fn22917(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50965
	f = 0
	g = Fn22918(m, c, 1, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	if g != h {
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = t
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50966
	e = Fn22911(m, 82577032)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50967
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50968
	Fn22925(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50969
	d = Fn22911(m, 82577032)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50970
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50971
	Fn22925(m, d)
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
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, d, s, t, l, u, v, w, e, x, y, z, f int32
	var i, g, A, B, n, j, h, C, D, k, o, E, F, G, c, H int32
	_, _ = v, C
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 124648540864513
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == p {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s < t {
		goto f
	}
	l = -1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	if u != 0 {
		c = l
		goto b
	}
	if l3 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 29023
	v = Fn1767(m, l0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29025
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if x < y {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	if z == 0 {
		goto d
	}
	c = l
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return c
e:
	c = 0
	goto b
a:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = l3
	i = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29027
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = A - B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29030
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	if f < n {
		goto h
	}
	h = n
i:
	C = Fn2492(m, j, l1, i+l2, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	k = h + i
	o = f - h
	if o < 1 {
		c = k
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 29031
	E = Fn1767(m, l0, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 0 {
		f = o
		i = k
		goto g
	}
	c = k
	goto b
f:
	if l3 == 0 {
		goto e
	}
	goto d
c:
	return 0
h:
	h = f
	goto i
}
func Fn1828(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var c, u, v, w, x, y, z, A, B, C, d, D, E, F, G, H int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2521145802752
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82586640)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn22907(m, h, 0)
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
	q = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 588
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
	c = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	if l1 == c {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 589
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+68))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
b:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
a:
	return
}
func Fn1902(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, k, b, l, d, n, o, i, f, p, q, e, r, s, t int32
	var u, v, j, w, g, x, y, z int32
	c = l0
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 56646323666946
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13190
	if c < 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o <= c {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+c<<2)))
	if i != 0 {
		g = i
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13191
	f = Fn22911(m, 82583376)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(c)
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13193
	if e == q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13194
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r <= c {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = base.I32_div_s(e-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4+c<<2))) = f
	g = f
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return g
a:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13195
	j = Fn22911(m, 82583376)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(c)
		g = j
		goto d
	}
b:
	return 0
}
func Fn2272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, f, o, d, p, e, q, r, s, g, t, u, v, w int32
	var x, y, c, h, z, A, B, i, C, D, E, F, j, G, k, H int32
	var I int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if o == l {
		k = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 635
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = Fn3577(m, d, p+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = Fn25510(m, 82586640)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	if e == g {
		c = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = Fn25509(m, r, t+u<<3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		c = e
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
c:
	h = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 637
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 638
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i <= 0 {
		goto e
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	j = -4
	*(*int32)(unsafe.Add(a, uint32((c+15)&j+i<<2+j))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = G
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return
e:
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
func Fn2321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, j, k, h, q, r, s, t, u, i, v, l, d, e int32
	var n, f, g, w, x, y, z, A, B, c int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l0 == l1 {
		goto b
	}
	k = 0
	if l1 == k {
		c = k
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 != 756 {
		c = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t != u {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != v {
		c = h
		goto a
	}
	l = -4
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = i<<2 + l
	n = i
f:
	f = n + -1
	if f < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33885
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33886
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w <= f {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+e)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33887
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33888
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y <= f {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32((d+15)&l+e)))
	if x == z {
		e = e + -4
		n = f
		goto f
	}
	c = 0
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return c
b:
	c = 1
	goto a
d:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn2419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, k, c, d, l, n, o, f, p, q, r, s int32
	var e, t, u, v, w int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 165308996255746
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38490
	j = Fn1709(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 1 {
		goto d
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38491
	d = Fn1702(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if uint32(d+-48) < 10 {
		goto c
	}
	if uint32(d&-33+-65) < 26 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38492
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38493
	n = Fn1732(m, l1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= -1 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38490
	f = c + 1
	p = Fn1709(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f < p {
		c = f
		goto e
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38494
	e = Fn22911(m, 82597624)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38495
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn2417(m, e, l0, u, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38496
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
func Fn2477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, k, f, l, n, o, c, p, q, r, d int32
	var s, t, u, v int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l3|l2 < g {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3943
	if l1 == e {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j < l3+l2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k-f < l3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3945
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l3 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryCopy(m, (l1+15)&-4+l2, l+f, l3)
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + l3
	m.G0 = b + 32
	return l0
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3949
	d = Fn22911(m, 82571680)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3950
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3951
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3946
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 82599528)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3947
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1610(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3948
	Fn22925(m, c)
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
func Fn2697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, b, i, j, k, l, n, o, p, q, r, c, s, e, t int32
	var u, f, v, w, g, x, y, z, A, B int32
	_, _ = v, y
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160377
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == d {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160378
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = Fn3689(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160380
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+104))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn1868(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160381
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160382
	e = Fn1709(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u <= e {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160383
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160384
	v = Fn1586(m, l2, 48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = f + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g < x {
		f = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160386
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
c:
	y = Fn1723(m, l2, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160386
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, f, g, q, h, r, s, i, t, j, u, c, d int32
	var k, l, e, v, w, x, y int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54621
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[21]))
	if g&f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = g | 1
	Fn2870(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	if 11 < uint32(l1) {
		e = l2
		goto b
	}
	if int32(1)<<(uint(l1)%32)&2640 == 0 {
		goto e
	}
	d = 30
	k = 54626
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if l2 < d {
		goto g
	}
	l = d
h:
	e = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54627
	v = Fn2875(m, l0, l1, e)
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
i:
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
	if l1 != 2 {
		e = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54622
	h = *(*int32)(unsafe.Add(a, _consts[22]))
	if h&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = h | 1
	Fn2873(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54624
	s = 0
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == s {
		goto i
	}
	if l0&3 != 0 {
		goto k
	}
	t = base.I32_rem_s(l0, int32(400))
	j = 29
	u = base.I32_rem_s(l0, int32(100))
	if u != 0 {
		c = j
		goto c
	}
	if t == 0 {
		c = j
		goto c
	}
k:
	c = 28
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = c
	k = 54625
	goto f
g:
	l = l2
	goto h
}
func Fn2978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, h, s, t, u, i, v, w, j, d, x, k, e int32
	var f, l, y, z, n, o, g, A, B, c, C, D int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l0 == l1 {
		c = 1
		goto a
	}
	h = 0
	if l1 == h {
		c = h
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = t + u<<3
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if v&-2 != 3852 {
		c = s
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 53141
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if w&-2 != 3852 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53142
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	e = l1
	f = j
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53144
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if f == 0 {
		goto c
	}
	y = Fn2927(m, f, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53146
	if g == o {
		goto c
	}
	A = Fn2979(m, g, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		c = 1
		goto a
	}
f:
	c = 0
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53142
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if d == 0 {
		goto c
	}
	e = d
	f = k
	goto e
b:
	return 0
}
func Fn3054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, e, l, f, n, o, p, c, q, r, s int32
	var t, u, v, w, x, y, z, d, A, B int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == g {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = j + k<<3
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l&-2 != 426 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50810
	f = *(*int32)(unsafe.Add(a, _consts[24]))
	if f&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = f | 1
	Fn2850(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
g:
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	if l1 == o {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[26]))
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50812
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	q = Fn2943(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return d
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50815
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(e)+132))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = y
		goto d
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+136))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto d
}
func Fn3113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, c, i, j, d, u, v, k, l, f int32
	var g, w, x, n, e, h, y, z, A int32
	_, _ = s, w
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 51936
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, _consts[27]))
	s = Fn4162(m, l1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51937
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 1 <= i {
		goto c
	}
	f = l1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51940
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if g == 0 {
		goto b
	}
	w = Fn3413(m, g, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51941
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51942
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.G0 = b + 32
	return z + -1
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
c:
	j = 0
	if l1 == j {
		k = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51938
	d = Fn22911(m, 82635944)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	k = d
e:
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	f = k
	goto d
}
func Fn3295(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, h, l, d, c, n, e, o, p, f, q, r, s int32
	var t, g, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 55334
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	h = *(*int32)(unsafe.Add(a, _consts[28]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = h | 1
	Fn3285(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55335
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55336
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn2894(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 3 < c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55337
	e = Fn2895(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55338
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = d - base.B2i32(c-p < -2)
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
e:
	if uint32(c) < 363 {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55339
	f = Fn2895(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55340
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55341
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = Fn2889(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d + int32(uint32(c-(r+s)+-363^-1)>>31)
	goto c
}
func Fn3310(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, e, o, p, f, q, r, s int32
	var t, u, c, v, w, x, y, z int32
	var A, B int64
	_ = p
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56110
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56111
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+136))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56112
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	if e&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = e | 1
	Fn2850(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56113
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+132))
	A = m.T0[s].(func(*base.Module, int32, int32) int64)(m, l1, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	B = base.I64_div_s(A+2, int64(3))
	return B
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56114
	c = Fn22911(m, 82644576)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56115
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn1605(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56116
	Fn22925(m, c)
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
func Fn3391(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, n, d, o, p, q, e, r, c, s int32
	var h, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _ = i, t, v, x
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 348429221888003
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81126
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81127
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81128
	q = *(*int32)(unsafe.Add(a, _consts[31]))
	e = Fn1572(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81130
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = Fn1572(m, e, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81131
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81132
	t = Fn1586(m, c, 44)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81133
	v = Fn1626(m, c, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81134
	x = Fn1586(m, c, 93)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 81135
	z = Fn1573(m, d)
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
func Fn3476(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, d, p, c, q, r, s, e, f, g int32
	var t, h, u, v, w, x, y, z, A, B, C, D int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 14693083119619
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l0 == i {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3422
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = Fn25510(m, 82571160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = Fn22907(m, n, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3424
	c = Fn3477(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3425
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3426
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s <= r {
		goto c
	}
	e = (d + 15) & -4
	f = -1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3427
	g = Fn3478(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3428
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = f + 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u <= h {
		goto e
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(d-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3426
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z < A {
		e = e + 4
		f = h
		goto d
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return d
e:
	Fn22930(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
}
func Fn3594(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, G, b, H, f, g, h, I, x, c, i, d, y, J, K, j int32
	var z, k, l, n, o, p, q, r, s, t, u, A, B, v, C, D int32
	var E, L, e, w, N, O, P int32
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 255129647316993
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == F {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59403
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = I << 5
	if x <= h {
		w = h
		goto b
	}
	c = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59404
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	y = base.I32_div_s(c, int32(32))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59406
	if c < -31 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J <= y {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+y<<2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59407
	j = int32(uint32(K) >> (uint(c) % 32))
	if j != 0 {
		goto f
	}
	v = 32
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 31 < v {
		goto h
	}
	D = C + v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	w = D
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return w
c:
	Fn22930(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = e
	goto b
f:
	z = 16
	k = j << (uint(z) % 32)
	if k != 0 {
		goto j
	}
	l = 0
k:
	if k != 0 {
		goto l
	}
	n = j
m:
	o = n << 8
	if o != 0 {
		goto n
	}
	p = l
o:
	if o != 0 {
		goto p
	}
	q = n
q:
	r = q << 4
	if r != 0 {
		goto r
	}
	s = p
s:
	if r != 0 {
		goto t
	}
	t = q
u:
	u = t << 2
	if u != 0 {
		goto v
	}
	A = s
w:
	if u != 0 {
		goto x
	}
	B = t
y:
	v = 31 - (A | base.B2i32(B&2147483644 != 0))
	goto g
j:
	l = z
	goto k
l:
	n = k
	goto m
n:
	p = l | 8
	goto o
p:
	q = o
	goto q
r:
	s = p | 4
	goto s
t:
	t = r
	goto u
v:
	A = s | 2
	goto w
x:
	B = u
	goto y
h:
	E = 32
	L = base.I32_div_s(C, E)
	e = L<<5 + E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e < x {
		c = e
		goto e
	}
	goto i
d:
	return 0
}
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, j, k, l, c, e, n, d, o, p, q, r, s int32
	var t, u, v, f, w, x, y, z int32
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 71150428225537
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 71833328025600
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	Fn3885(m, l0, l1, 263)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16567
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16568
	if e < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= e {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+e<<2)))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16569
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+76))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16570
	t = Fn2049(m, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3880(m, l0, l2, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 48
		return
	}
a:
	return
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
d:
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	f = v
	goto e
}
func Fn4009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, e, k, l, n, d, o, f, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12981
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82668728)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12983
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12984
	if l2 < 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o <= l2 {
		goto b
	}
	f = (d+15)&-4 + l2<<2
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12985
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u <= l2 {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(d-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
a:
	return 0
b:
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
func Fn4243(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, r, i, c, j, s, k, t, d, e, f, u, v int32
	var l, w, x, n, g, y, h, z, A, B, C int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == o {
		goto e
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81440
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == i {
		goto b
	}
	j = Fn1709(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j <= k {
		g = 0
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if t != 0 {
		goto d
	}
	d = k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81442
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if e == 0 {
		goto b
	}
	u = Fn1702(m, e, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81444
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if f == l {
		goto b
	}
	w = Fn1730(m, f, u, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto d
	}
	n = d + 1
	if j != n {
		d = n
		goto f
	}
	g = 0
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return g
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81445
	h = Fn22911(m, 82572704)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81446
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1610(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81447
	Fn22925(m, h)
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
d:
	g = 1
	goto c
}
func Fn4393(m *base.Module, l0 int32, l1 int32, l2 float32) {
	a := m.M
	var e, l, b, n, f, g, h, i, j, k, c, o, p, q, r, s int32
	var t, u, v, w, x, d, y, z, A int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 < e {
		goto b
	}
	if base.F32_gt(l2, float32(0)) == 0 {
		goto b
	}
	if uint32(l1) <= 1073741823 {
		goto d
	}
	c = 1073741824
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8028
	o = Fn25510(m, 82686328)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn22907(m, o, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8029
	Fn4394(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8030
	d = Fn22911(m, 82573472)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8031
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8032
	Fn22925(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 == 0 {
		c = 16
		goto c
	}
	f = l1 + -1
	g = 1
	h = int32(uint32(f)>>(uint(g)%32)) | f
	i = int32(uint32(h)>>2) | h
	j = int32(uint32(i)>>4) | i
	k = int32(uint32(j)>>8) | j
	c = int32(uint32(k)>>16) | k + g
	goto c
a:
	return
}
func Fn4673(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, n, o, g, p, c, q, r, s, t, d int32
	var u, v, w, e, x, h, y, z, A, B, C, D int32
	_, _, _, _ = i, s, v, y
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17411797417987
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+180))
	g = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4055
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4056
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4057
	s = Fn1586(m, c, 60)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4058
	d = Fn1572(m, c, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4059
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4060
	v = Fn1586(m, d, 58)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4061
	e = Fn1572(m, d, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4063
	if e == h {
		goto b
	}
	y = Fn1586(m, e, 62)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4064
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
func Fn4974(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, e, h, n, o, c, d, p, f, q, r, i, s int32
	var t, g, u, v, w int32
	_, _ = j, s
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148859271512065
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = Fn4975(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34660
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34661
	if h < 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o <= h {
		goto b
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32((e+13)&-2+h<<1))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34662
	if base.B2i32(c&64512 == 55296) == 0 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34663
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q <= f {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34664
	if f < 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r <= f {
		goto b
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32((d+13)&-2+f<<1))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34665
	if base.B2i32(i&64512 == 56320) == 0 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34666
	s = Fn4975(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34667
	g = c<<10&1047552 | i&1023 + 65536
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return g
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
func Fn4990(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, g, h, p, q, r, i, s, d, t, u int32
	var v, e, w, f, x, j, y, z, A, B, C, D int32
	_, _ = k, y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 40235253628932
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if o != 0 {
		goto c
	}
	g = 752
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+68))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9369
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9370
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9371
	v = *(*int32)(unsafe.Add(a, _consts[34]))
	e = Fn1572(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9373
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9375
	if f == j {
		goto b
	}
	y = Fn1572(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 9376
	A = Fn1573(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
c:
	g = 748
	goto d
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
func Fn5168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, k, b, l, c, n, o, p, q, r, s, d, t, u, v, g int32
	var w, h, i, x, j, e, y, z, A, B, C, D, E int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 166198054486018
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+192))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38697
	if l3 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if s < q+l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38699
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+120))
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = 0
	if h < g {
		goto d
	}
	i = h
e:
	j = i + l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38701
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+116))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, j, l2, l3)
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
c:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+46)) = uint8(x)
	j = l1
	goto f
d:
	i = g
	goto e
}
func Fn5189(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, g, h, p, q, r, i, s, d, t, u int32
	var v, e, w, f, x, j, y, z, A, B, C, D int32
	_, _ = k, y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 20048907337732
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if o != 0 {
		goto c
	}
	g = 752
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+68))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4669
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4670
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4671
	v = *(*int32)(unsafe.Add(a, _consts[34]))
	e = Fn1572(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4675
	if f == j {
		goto b
	}
	y = Fn1572(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4676
	A = Fn1573(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
c:
	g = 748
	goto d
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
func Fn5207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, n, o, p, g, q, e, r, s, t, u int32
	var v, w, f, x, y, z, h, A, B, C, i, D int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38678
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+116))
	g = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if -1 < g {
		i = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38680
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+192))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38681
	if l3 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if w < u+c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38683
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+120))
	h = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, c, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if 0 < h {
		c = h + c
		goto c
	}
f:
	i = -1
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return i
e:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+46)) = uint8(C)
	goto f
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
	return 0
}
func Fn5255(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, g, h, p, q, r, i, s, d, t, u int32
	var v, e, w, f, x, j, y, z, A, B, C, D int32
	_, _ = k, y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 40110699577348
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if o != 0 {
		goto c
	}
	g = 752
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+68))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9340
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9341
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9342
	v = *(*int32)(unsafe.Add(a, _consts[34]))
	e = Fn1572(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9344
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9346
	if f == j {
		goto b
	}
	y = Fn1572(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 9347
	A = Fn1573(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
c:
	g = 748
	goto d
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
func Fn5270(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, g, h, p, q, r, i, s, d, t, u int32
	var v, e, w, f, x, j, y, z, A, B, C, D int32
	_, _ = k, y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 166077795401732
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if o != 0 {
		goto c
	}
	g = 752
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+68))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38669
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38670
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38671
	v = *(*int32)(unsafe.Add(a, _consts[35]))
	e = Fn1572(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38675
	if f == j {
		goto b
	}
	y = Fn1572(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 38676
	A = Fn1573(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
c:
	g = 748
	goto d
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
func Fn5282(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, g, h, p, q, r, i, s, d, t, u int32
	var v, e, w, f, x, j, y, z, A, B, C, D int32
	_, _ = k, y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 165996191023108
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if o != 0 {
		goto c
	}
	g = 752
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+68))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38650
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38651
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38652
	v = *(*int32)(unsafe.Add(a, _consts[35]))
	e = Fn1572(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38656
	if f == j {
		goto b
	}
	y = Fn1572(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 38657
	A = Fn1573(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
c:
	g = 748
	goto d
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
func Fn5397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, c, k, l, n, f, o, h, d, p, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 183180355174404
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 42652
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+108))
	f = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 42653
	d = Fn22911(m, 82741552)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 42654
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 42656
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+104))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn5580(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, e, c, l, n, o, d, p, q, r, s, t int32
	var u, f, v, w, g, x, y, z, A int32
	_ = x
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 415572445626371
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == h {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96760
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96761
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(n < o) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96763
	d = Fn3478(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96764
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto f
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96766
	v = Fn5928(m, l1, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96768
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	x = Fn3413(m, g, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto g
	}
a:
	return
f:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 4984 {
		f = d
		goto d
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto d
}
func Fn5970(m *base.Module) int32 {
	a := m.M
	var i, j, b, k, f, l, g, c, n, d, o, e, p, q, r, s int32
	var t, u, v, w, x, y, z int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 292285409394692
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	f = *(*int32)(unsafe.Add(a, _consts[36]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = f | 1
	Fn5969(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 68054
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	c = Fn22911(m, 83056432)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 68055
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 82509904)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 68056
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 82509392)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 68057
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn413(m, e, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 68058
	s = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn419(m, d, s, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[4]))
		w = *(*int32)(unsafe.Add(a, _consts[5]))
		x = base.I32_div_s(c-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		z = *(*int32)(unsafe.Add(a, _consts[39]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, c, e, k, l, n, d, o, p, q, f, r, s int32
	var t, u, v, w, x, y, g, z, A int32
	var B, C float64
	_, _ = h, p
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 == c {
		goto c
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194488
	if c == e {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+232))
	d = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194489
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 835341074300928
	B = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	f = Fn12063(m, B)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194491
	if d == s {
		goto b
	}
	u = Fn12026(m, d, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 48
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
c:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194492
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 835341074300928
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	C = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	x = Fn12063(m, C)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		g = x
		goto d
	}
a:
	return 0
}
func Fn6956(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, b, g, c, o, h, p, q, d, r, i, s, t, u, v int32
	var j, w, x, y, e, z, A, B, C, k, l, D int32
	_, _ = p, z
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 437601332887554
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 0 {
		k = g
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101889
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	p = Fn3482(m, c, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101890
	d = Fn22911(m, 82804664)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101891
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn6948(m, d, s, 2147483647, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101892
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn13479(m, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(d-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101894
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == j {
		goto b
	}
	z = Fn3413(m, e, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = C
	l = B
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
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
}
func Fn6978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, n, o, p, e, q, f, g, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 818294349103108
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	c = Fn22911(m, 82807488)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190525
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190527
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+192))
	e = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190528
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 818032356098048
		u = *(*int32)(unsafe.Add(a, _consts[4]))
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		w = base.I32_div_s(c-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[4]))
		z = *(*int32)(unsafe.Add(a, _consts[5]))
		A = base.I32_div_s(c-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		B = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 48
		return c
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
func Fn7035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, k, b, l, n, o, p, d, c, q, i, r, s, e, t, u int32
	var f, g, v, w, j, x, y, z, A, B, C int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 204702
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204704
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	c = Fn3618(m, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204706
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	if c == i {
		f = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(e+-7665) < 168 {
		goto d
	}
	if uint32(e+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(e+-5855) {
		f = c
		goto c
	}
d:
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
c:
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	j = 2048
	x = base.I32_div_s(l0-w, j)
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = base.I32_div_s(l0-z, j)
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(g)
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
func Fn7084(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, e, p, q, r, s, t, u, c, v int32
	var w, x, y, f, z, A, B, C, D, E, g, F, G, i, h, H int32
	var I, J int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208542
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = Fn25510(m, 82796584)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn22907(m, n, 4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(e-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	c = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	i = 208543
	h = e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = Fn3469(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return H
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208544
	x = Fn25510(m, 82796584)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = Fn22907(m, x, 3)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[4]))
		D = *(*int32)(unsafe.Add(a, _consts[5]))
		E = base.I32_div_s(f-D, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
		g = (f + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
		G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
		i = 208545
		h = f
		goto c
	}
a:
	return 0
}
func Fn7195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, j, b, k, l, n, o, c, p, d, q, h, r, s, f, t int32
	var u, g, i, v, w, x, y, z, A, B, C, D, E int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205132
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205133
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205134
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, p+-1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205135
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = 0
	if d == h {
		g = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if base.B2i32(uint32(f+-5771) < 2064)&base.B2i32(uint32(f+-7641) < 4294965510)&base.B2i32(uint32(f+-7833) < 4294967128) != 0 {
		g = d
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205136
	i = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return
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
	return
}
func Fn7267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, k, l, n, o, c, p, d, q, e, r, f, s, g int32
	var t, u, v, w int32
	var h int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 875610687668228
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203870
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+184))
	c = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203871
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn7263(m, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203873
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn12188(m, l2, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203874
	f = Fn7264(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203876
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	g = Fn12188(m, l3, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203877
	Fn7266(m, l0, l1, e, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn7280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, k, l, n, o, c, p, d, q, e, r, f, s, g int32
	var t, u, v, w int32
	var h int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 876512630800388
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204080
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+184))
	c = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204081
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn7276(m, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204082
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204083
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn12188(m, l2, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204084
	f = Fn7277(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204085
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204086
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	g = Fn12188(m, l3, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204087
	Fn7279(m, l0, l1, e, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn7299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, k, l, n, o, c, p, d, q, e, r, f, s, g int32
	var t, u, v, w int32
	var h int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 875374464466948
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203815
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+184))
	c = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203816
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn7295(m, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203817
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203818
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn12188(m, l2, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203819
	f = Fn7296(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203820
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203821
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	g = Fn12188(m, l3, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203822
	Fn7298(m, l0, l1, e, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn7882(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, d, k, l, n, o, p, q, c, e, r, s, t int32
	var f, u, v, w, x, y, g, z, A int32
	_, _, _ = h, l, u
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124175
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22907(m, 82491784, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 533318974046208
	o = Fn7813(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	c = (d + 13) & -2
	if o != 0 {
		goto b
	}
	e = 45
c:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124177
	r = Fn7813(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	if r != 0 {
		goto d
	}
	f = 43
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124178
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 533323269013504
	w = Fn7813(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	if w != 0 {
		goto f
	}
	g = 124
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124179
	Fn7878(m, l0, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 48
		return
	}
a:
	return
b:
	e = 9472
	goto c
d:
	f = 9516
	goto e
f:
	g = 9474
	goto g
}
func Fn7883(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, d, k, l, n, o, p, q, c, e, r, s, t int32
	var f, u, v, w, x, y, g, z, A int32
	_, _, _ = h, l, u
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124180
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn22907(m, 82491784, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124181
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 533318974046208
	o = Fn7813(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	c = (d + 13) & -2
	if o != 0 {
		goto b
	}
	e = 45
c:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124182
	r = Fn7813(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	if r != 0 {
		goto d
	}
	f = 43
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124183
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 533323269013504
	w = Fn7813(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	if w != 0 {
		goto f
	}
	g = 124
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124184
	Fn7878(m, l0, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 48
		return
	}
a:
	return
b:
	e = 9472
	goto c
d:
	f = 9524
	goto e
f:
	g = 9474
	goto g
}
func Fn8267(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, z, b, A, h, e, B, C, f, D, i, j, k, l, n, o int32
	var E, F, g, G, H int32
	var c, p, q, r, d, s, t, u, v, w, x float64
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	c = base.F64_convert_i32_s(l3 + 1)
	if base.F64_ne(l2, l2) != 0 {
		q = l2
		goto c
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	r = c
h:
	d = base.F64_convert_i32_s(l3)
	if base.F64_ne(l1, l1) != 0 {
		t = l1
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), l1), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	u = d
i:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132246
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B != 0 {
		goto j
	}
	j = y
	w = float64(0.5)
k:
	x = base.F64_sub(r, u)
	if base.F64_ge(x, w) != 0 {
		goto l
	}
	if j&base.F64_ge(x, float64(0.25)) != 1 {
		g = 0
		goto f
	}
	k = base.F64_le(l1, base.F64_add(d, float64(1e-09)))
	if k != 0 {
		goto m
	}
	l = 9600
n:
	if k != 0 {
		goto o
	}
	n = 9616
p:
	if l5 != 0 {
		goto q
	}
	o = n
r:
	g = o
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return g
c:
	r = q
	goto h
a:
	if base.F64_le(l2, c) != 0 {
		goto s
	}
	p = c
t:
	q = p
	goto c
s:
	p = l2
	goto t
d:
	u = t
	goto i
b:
	if base.F64_ge(l1, d) != 0 {
		goto u
	}
	s = d
v:
	t = s
	goto d
u:
	s = l1
	goto v
e:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132247
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = base.I32_rem_s(l4, D)
	if i != 0 {
		goto w
	}
	v = float64(0.75)
x:
	j = base.B2i32(i == 0)
	w = v
	goto k
w:
	v = float64(0.5)
	goto x
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132248
	E = Fn8268(m, e, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	g = E
	goto f
m:
	l = 9604
	goto n
o:
	n = 9612
	goto p
q:
	o = l
	goto r
g:
	return 0
}
func Fn8536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, g, c, o, e, p, f, h, q, d, r, s, t, u int32
	var v, w, x, y, i, z, A, B, C, j, k, D int32
	_, _ = v, x
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l1 == l {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184347
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184348
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1571(m, c, e<<1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e < 1 {
		goto c
	}
	f = l1 + 12
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184350
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d = Fn2049(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184351
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184352
	s = Fn1709(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184353
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184354
	x = Fn1723(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = h + -1
	if i != 0 {
		f = f + 1
		h = i
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184355
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = z
	k = B
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return j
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
b:
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	j = C
	k = g
	goto g
a:
	return 0
}
func Fn8558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, b, p, h, c, q, r, s, i, j, k, e, t, l, u int32
	var v, f, w, n, x, g, y, z int32
	d = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 143295
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l1 == d {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn22911(m, 82746296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143297
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn5453(m, c, 9, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143298
	Fn5458(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 143299
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143300
	i = h << 1
	j = 1000
	if j < i {
		goto d
	}
	k = j
e:
	e = Fn22907(m, 82491528, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143301
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = Fn5454(m, c, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if v == 0 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143302
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn22907(m, 82491528, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143303
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = 0
	Fn1608(m, e, n, f, n, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = f
b:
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
d:
	k = i
	goto e
}
func Fn8753(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, s int32
	var f, t, u, v, w, x, y, z, A, B int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83695
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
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
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83696
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83697
	c = Fn22911(m, 82882864)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83698
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = e | 1
	Fn8753(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83699
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	f = Fn15447(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83700
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	v = Fn15447(m, u)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[4]))
		z = *(*int32)(unsafe.Add(a, _consts[5]))
		A = base.I32_div_s(c-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, _consts[47])) = c
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8780(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, d, l, n, o, p, c, q, e, r, s int32
	var f, t, u, v, w, x, y, z, A, B int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83733
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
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
	n = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83734
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	o = Fn3469(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83735
	c = Fn22911(m, 82884176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83736
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = e | 1
	Fn8780(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83737
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	f = Fn15447(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83738
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int32)(unsafe.Add(a, _consts[52]))
	v = Fn15447(m, u)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[4]))
		z = *(*int32)(unsafe.Add(a, _consts[5]))
		A = base.I32_div_s(c-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, _consts[53])) = c
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8830(m *base.Module) int32 {
	a := m.M
	var o, p, b, q, g, r, h, c, s, d, t, i, u, v, j, k int32
	var e, w, f, x, y, z, l, A int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 363749370232836
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = g | 1
	Fn8832(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[55]))
	if h != 0 {
		l = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84693
	c = Fn5114(m, 48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84694
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn5127(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84695
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = Fn5133(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84696
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	v = *(*int32)(unsafe.Add(a, _consts[56]))
	j = 0
	k = -1
	e = Fn5102(m, v, j, i, j, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn5134(m, c, -536870869)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn5103(m, c, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84699
	Fn5103(m, f, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = e
	l = e
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return l
a:
	return 0
}
func Fn9118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, c, q, d, e, r, s, f, t, g int32
	var u, h, v, w, x, y int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 357689171378180
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83282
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if base.B2i32(uint32(p+-1439) < 12) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83283
	e = Fn5530(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83285
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[57]))
	f = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83286
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn12457(m, e, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83288
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	v = Fn9112(m, b, l2, d, l3, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
d:
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83282
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	d = c
	goto e
a:
	return 0
}
func Fn9151(m *base.Module) {
	a := m.M
	var j, k, b, l, n, o, e, p, q, r, s, c, t, f, u, g int32
	var v, w, x, y, d, z, h, A, i, B, C, D, E, F int32
	_ = E
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67352
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = Fn25510(m, 82575928)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn22907(m, n, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67353
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = Fn3469(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67354
	c = Fn22911(m, 82755664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67355
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 82900984)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67356
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	y = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67357
	d = Fn22911(m, 82755664)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67358
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = Fn22911(m, 82901240)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67359
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
		B = *(*int32)(unsafe.Add(a, _consts[4]))
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		D = base.I32_div_s(d-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
		E = 0
		*(*int32)(unsafe.Add(a, _consts[61])) = d
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, c, q, d, e, r, s, f, t, g int32
	var u, h, v, w, x, y int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 358097193271300
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83377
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if base.B2i32(uint32(p+-1439) < 12) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83378
	e = Fn5530(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83379
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83380
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[62]))
	f = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn12457(m, e, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83383
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	v = Fn9158(m, b, l2, l3, d, 0, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
d:
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83377
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	d = c
	goto e
a:
	return 0
}
func Fn9197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, c, q, d, e, r, s, f, t, g int32
	var u, h, v, w, x, y int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 358591114510340
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83492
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if base.B2i32(uint32(p+-1438) < 16) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83493
	e = Fn5530(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83494
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[62]))
	f = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn12457(m, e, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83498
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	v = Fn9185(m, b, d, l3, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
d:
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83492
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	d = c
	goto e
a:
	return 0
}
func Fn9204(m *base.Module) {
	a := m.M
	var j, k, b, l, n, o, e, p, q, r, s, c, t, f, u, g int32
	var v, w, x, y, d, z, h, A, i, B, C, D, E, F int32
	_ = E
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67053
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = Fn25510(m, 82575928)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn22907(m, n, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67054
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = Fn3469(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67055
	c = Fn22911(m, 82755664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67056
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 82903072)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67057
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	y = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67058
	d = Fn22911(m, 82755664)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67059
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = Fn22911(m, 82903328)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67060
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
		B = *(*int32)(unsafe.Add(a, _consts[4]))
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		D = base.I32_div_s(d-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
		E = 0
		*(*int32)(unsafe.Add(a, _consts[65])) = d
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9385(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, c, k, b, l, n, d, e, o, p, q, r, s, t, f int32
	var u, v, w, g, x, y, z, A, B, C, D, E int32
	var h, F int64
	_ = i
	i = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 74483322847236
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	b = Fn22911(m, 82910760)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	F = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	if e != 0 {
		goto b
	}
	g = w
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17344
	if d != 0 {
		goto d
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
	return 0
b:
	g = e
	goto c
d:
	y = Fn5539(m, d, g, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = base.I32_div_s(b-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = c + 32
	return b
}
func Fn9694(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v int32
	var d, e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135131
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83119808)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135132
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135133
	d = float64(0)
	Fn13873(m, c, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135134
	e = base.F64_add(l2, float64(-10))
	Fn13873(m, c, e, float64(0))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135135
	Fn13873(m, c, l2, base.F64_mul(l3, float64(0.5)))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135136
	Fn13873(m, c, e, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135137
	Fn13873(m, c, float64(0), l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135138
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
}
func Fn10036(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var f, v, w, x, d, y, z, A, B, C, D, E, F, g, G int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135802
	k = Fn25510(m, 83299800)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn22907(m, k, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135803
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[68]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(q)
	f = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	v = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	g = c
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135804
	w = Fn25510(m, 83299800)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = Fn22907(m, w, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135805
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	z = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = base.I32_div_s(d-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = C
	g = d
	goto d
a:
	return 0
}
func Fn10037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, f, d, n, g, o, p, q, e, r, s int32
	var t, h, u, v, w, x, y, z int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 135806
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 82941928)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135807
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn13751(m, l3, l2, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135808
	if e == g {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if r == 0 {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = Fn13745(m, d, float64(7), float64(0))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
c:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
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
func Fn10381(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, b, j, c, k, d, l, n, o, p, e, q, r, s, t int32
	var g, u, v, w, f, x, y, z int32
	var A, B, C float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 163398
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn10382(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163400
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+132))
	A = m.T0[o].(func(*base.Module, int32, int32) float64)(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163402
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+136))
	B = m.T0[s].(func(*base.Module, int32, int32) float64)(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163404
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == g {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+152))
	f = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163405
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	C = *(*float64)(unsafe.Add(a, uint32(f)+16))
	m.G0 = b + 32
	return base.F64_add(C, base.F64_add(base.F64_add(A, float64(10)), B))
a:
	return float64(0)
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
func Fn10468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, d, n, g, o, c, p, q, r, e, s, f int32
	var t, h, u, v, w, x, y, z int32
	_ = u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80224
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l2 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80225
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[71]))
	d = Fn15667(m, l2, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80227
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	g = Fn2179(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80228
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80229
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80230
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	e = Fn1572(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80234
	if f == h {
		goto b
	}
	u = Fn1586(m, f, 34)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80235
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
func Fn10471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, p, c, q, d, r, f, s, g int32
	var t, h, u, v, w, x, y int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80238
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == e {
		c = e
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 1472 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80239
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80240
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	q = *(*int32)(unsafe.Add(a, _consts[71]))
	d = Fn15667(m, l3, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80242
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	f = Fn2179(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80244
	g = Fn5530(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80245
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn12457(m, g, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80246
	v = Fn10258(m, c, h, b)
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
func Fn10507(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, d, p, q, r, h, i, s, j, c, t int32
	var e, u, v, w, x, y, f, z, A int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 49886
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[73]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = g | 1
	Fn10506(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49887
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if p&1 != 0 {
		goto e
	}
	Fn4157(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49888
	r = 0
	h = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l0 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49889
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	i = Fn2186(m, l0, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49891
	if d == j {
		goto b
	}
	c = Fn3383(m, d, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49892
	if c == e {
		f = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-3787) {
		f = c
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return f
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
func Fn10538(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, i, b, j, c, k, l, h, n, d, o, p, e, q, r, s int32
	var t, u, v, f, w, x, y, z int32
	_, _ = s, w
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10202
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l2 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10203
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10204
	k = Fn1709(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 121 {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10205
	h = Fn1706(m, c, 0, 120)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10206
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10207
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10208
	e = Fn1572(m, d, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10210
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[77]))
	s = Fn1572(m, e, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10211
	u = Fn1573(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10213
	if l1 == 0 {
		goto b
	}
	w = Fn3413(m, l1, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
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
}
func Fn10760(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, g, k, l, c, n, o, p, q, r, e, s, t int32
	var u, d, v, w, x, y, z, f, A, B, C, D int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, _consts[78]))
	if g == k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	if g != l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158058
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+108))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158059
	f = q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = Fn10763(m, l0, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158064
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+132))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158065
	f = y
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158060
	e = Fn22911(m, 82587408)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158061
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158062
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
func Fn10890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, b, l, n, o, p, c, q, f, r, s, t, d, u, g int32
	var h, v, i, j, w, x, y, z int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91939
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91940
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+132))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91941
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91942
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+108))
	d = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91943
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91944
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn2848(m, f, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91945
	if l2 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91946
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	w = Fn10793(m, j, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn11222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var o, p, b, q, i, r, j, s, f, g, t, u, v, d, w, x int32
	var y, z, h, A, B, C int32
	var c, e, k, l, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154735
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	i = Fn11214(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154736
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn11223(m, l0, l2, l3, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154738
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn11103(m, f, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = base.F64_convert_i32_s(u)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154741
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	d = Fn11221(m, l0, v, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154743
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+152))
	h = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154744
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(h)+16))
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
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	n = e
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return n
a:
	return float64(0)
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
d:
	n = l
	goto e
c:
	if base.F64_ge(c, e) != 0 {
		goto f
	}
	k = e
g:
	l = k
	goto d
f:
	k = c
	goto g
}
func Fn11231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, h, s, t, u, i, v, w, j, d, x, k, e int32
	var f, l, y, z, n, o, g, A, B, c, C, D int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l0 == l1 {
		c = 1
		goto a
	}
	h = 0
	if l1 == h {
		c = h
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = t + u<<3
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(v+-7215) < 4294967294 {
		c = s
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182331
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(w+-7215) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182332
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	e = l1
	f = j
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if f == 0 {
		goto c
	}
	y = Fn1714(m, f, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182336
	if g == o {
		goto c
	}
	A = Fn13352(m, g, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		c = 1
		goto a
	}
f:
	c = 0
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182332
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if d == 0 {
		goto c
	}
	e = d
	f = k
	goto e
b:
	return 0
}
func Fn11464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, d, n, e, f, o, p, q, r, s int32
	var c, t, u, v, w, x int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128531
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128532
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-5889) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128532
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	e = l3
f:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128533
	if l2 != 0 {
		goto g
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128534
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128535
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn10780(m, l1, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128536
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
e:
	d = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128532
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	e = d
	goto f
a:
	return 0
g:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 == 3960 {
		c = l2
		goto c
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto c
}
func Fn11550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o, p, q int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128537
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l3 == d {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
	if i&-2 == 3960 {
		c = l3
		goto b
	}
	j = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128538
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != l2 {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128542
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128543
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn10783(m, l1, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128544
	n = Fn8460(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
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
func Fn11659(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, d, o, e, p, f, g, q, r, s int32
	var t, u, v, w, x, y, z int32
	var h int64
	_, _ = i, x
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 371939872866308
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	c = Fn22911(m, 82646704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86600
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn3419(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86601
	d = Fn22911(m, 83022192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, _consts[81]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = e | 1
	Fn11452(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86603
	f = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn22911(m, 83006192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(d-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86604
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn11836(m, d, f, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86606
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if c != 0 {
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
	x = Fn3413(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
}
func Fn11689(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, h, c, l, n, o, d, p, q, r, s int32
	var t, u, v, e, w, x, y, z, A int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189245
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	d = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, c, h, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189246
	if d != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(d)+12))
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[4]))
		t = *(*int32)(unsafe.Add(a, _consts[5]))
		u = base.I32_div_s(l0-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return d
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 189247
	e = Fn22911(m, 82587408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189248
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	x = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn1605(m, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189249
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
func Fn11839(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, g, h, n, e, f, o, i, p, c, q, r, d int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _ = j, t, v
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 430437327437827
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn1583(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100221
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn1944(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100223
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	i = Fn1945(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100224
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100226
	d = Fn1572(m, c, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100227
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100228
	t = Fn1586(m, d, 32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100229
	v = Fn1572(m, d, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100230
	x = Fn1573(m, c)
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
func Fn11935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, b, o, c, e, p, d, q, i, f, j, k, r, s, t int32
	var g, u, v, l, w, x, y int32
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 56337086021634
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13118
	e = Fn11933(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13119
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13120
	if e < 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q <= e {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d+12+e))))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13122
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	j = i + -1
	k = Fn3618(m, f, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13123
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13124
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = Fn1714(m, l1, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		l = j
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13126
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	u = Fn3492(m, g, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = u
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return l
c:
	Fn22930(m)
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
func Fn12562(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, k, b, l, c, g, n, h, o, p, q, d, r, e, i, s int32
	var j, t, u, v, w, x, y int32
	var z, A float64
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 408159332073476
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == f {
		goto b
	}
	g = Fn12854(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 95033
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95034
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	d = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95036
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	i = Fn12854(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 95037
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	z = m.T0[v].(func(*base.Module, int32, int32, int32) float64)(m, l1, i, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 95038
	if d != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		A = *(*float64)(unsafe.Add(a, uint32(d)+16))
		m.G0 = b + 32
		return base.F64_sub(A, z)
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
	return float64(0)
}
func Fn12642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, o, p, c, d, q, r, s, f int32
	var t, u, v, w, x, y, z, A, B, g, C, D int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 187111
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[84]))
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+144))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187113
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187115
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+128))
	f = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, u, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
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
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 187118
	if c == 0 {
		goto b
	}
	A = Fn14056(m, c, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto d
}
func Fn12748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, o, h, p, q, r, c, d, s, t int32
	var u, e, v, w, x, i, y, z int32
	_, _ = j, n
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184843
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	if g&f != 0 {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = g | 1
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 794036373815296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	o = *(*int32)(unsafe.Add(a, _consts[87]))
	h = Fn15447(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = h
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	c = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn15345(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184846
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184847
	t = Fn15346(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184848
	e = Fn15347(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184850
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = Fn1709(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return i
c:
	r = *(*int32)(unsafe.Add(a, _consts[86]))
	c = r
	goto d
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
func Fn12754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, o, h, p, q, r, c, d, s, t int32
	var u, e, v, w, x, i, y, z int32
	_, _ = j, n
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185026
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[88]))
	if g&f != 0 {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = g | 1
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 794779403157504
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	o = *(*int32)(unsafe.Add(a, _consts[90]))
	h = Fn15447(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = h
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	c = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185028
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn15345(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185029
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185030
	t = Fn15346(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185031
	e = Fn15347(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = Fn1709(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return i
c:
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	c = r
	goto d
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
func Fn12760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, o, h, p, q, r, c, d, s, t int32
	var u, e, v, w, x, i, y, z int32
	_, _ = j, n
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185001
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if g&f != 0 {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = g | 1
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 794672028975104
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	h = Fn15447(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = h
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	c = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185003
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn15345(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185004
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185005
	t = Fn15346(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185006
	e = Fn15347(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185008
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = Fn1709(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return i
c:
	r = *(*int32)(unsafe.Add(a, _consts[92]))
	c = r
	goto d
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
func Fn12771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, o, h, p, q, r, c, d, s, t int32
	var u, e, v, w, x, i, y, z int32
	_, _ = j, n
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184904
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	if g&f != 0 {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = g | 1
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 794311251722240
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	o = *(*int32)(unsafe.Add(a, _consts[96]))
	h = Fn15447(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = h
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	c = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184906
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn15345(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184907
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184908
	t = Fn15346(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184909
	e = Fn15347(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = Fn1709(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return i
c:
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	c = r
	goto d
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
func Fn12777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, o, h, p, q, r, c, d, s, t int32
	var u, e, v, w, x, i, y, z int32
	_, _ = j, n
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184878
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[97]))
	if g&f != 0 {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = g | 1
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 794143747997696
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	o = *(*int32)(unsafe.Add(a, _consts[99]))
	h = Fn15447(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = h
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	c = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn15345(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184881
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184882
	t = Fn15346(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184883
	e = Fn15347(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184885
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = Fn1709(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return i
c:
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	c = r
	goto d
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
func Fn12791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, o, h, p, q, r, c, d, s, t int32
	var u, e, v, w, x, i, y, z int32
	_, _ = j, n
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185096
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[100]))
	if g&f != 0 {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = g | 1
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 795088640802816
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	h = Fn15447(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = h
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	c = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185098
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn15345(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185099
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185100
	t = Fn15346(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185101
	e = Fn15347(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185103
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = Fn1709(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return i
c:
	r = *(*int32)(unsafe.Add(a, _consts[101]))
	c = r
	goto d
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
func Fn12797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, o, h, p, q, r, c, d, s, t int32
	var u, e, v, w, x, i, y, z int32
	_, _ = j, n
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185052
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	if g&f != 0 {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = g | 1
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 794972676685824
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	h = Fn15447(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = h
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	c = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185054
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn15345(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185055
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185056
	t = Fn15346(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185057
	e = Fn15347(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185059
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = Fn1709(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return i
c:
	r = *(*int32)(unsafe.Add(a, _consts[104]))
	c = r
	goto d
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
func Fn12868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, j, b, k, g, h, l, e, n, o, p, q, r, s, c, t int32
	var u, v, d, w, x, f, y, z, A, B, C int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 159201
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = *(*int32)(unsafe.Add(a, _consts[106]))
	if h&g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = h | 1
	Fn12869(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159202
	e = Fn22911(m, 82645600)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159203
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3393(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 159204
	c = Fn4163(m, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		f = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if base.B2i32(uint32(d+-3119) < 3430)&base.B2i32(uint32(d+-3805) < 4294966612)&(base.B2i32(uint32(d+-5065) < 4294966038)&base.B2i32(uint32(d+-6541) < 4294965822)) != 0 {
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
b:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
a:
	return
}
func Fn13230(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var k, l, b, f, g, c, n, o, p, d, q, e, r, h, s, t int32
	var i, u, v, w, x, j, y int32
	_ = s
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if base.F64_gt(l2, float64(0)) == k {
		j = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107600
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107601
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107602
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107604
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107606
	if e == h {
		goto b
	}
	s = Fn1586(m, e, 41)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 107607
	i = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107608
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107609
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn13211(m, l1, v, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = x
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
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
func Fn13435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, d, i, p, c, q, e, r, s, t, u int32
	var v, f, w, x, g, h, y, z, A, B int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25403
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if n&1 != 0 {
		goto c
	}
	Fn13383(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25404
	d = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = Fn22911(m, 83099272)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25406
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if d == 0 {
		goto d
	}
	c = Fn4161(m, d, l0, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25407
	if c == e {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-2449) < 2 {
		f = c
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
	if l1 != 0 {
		g = l1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25408
	w = Fn13395(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25409
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn22911(m, 83100184)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25410
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn13411(m, h, f, g, l2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return h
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
func Fn13456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, d, t, u, v, w, x int32
	var e, f, g, h, j, k, l, i, n, o float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188846
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	c = Fn22911(m, 83102400)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188848
	if l1 == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = f
	j = base.F64_sub(f, g)
	k = base.F64_sub(e, h)
	l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
	i = base.F64_sqrt(l)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = i
	if base.F64_ne(l, float64(0)) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188849
	d = Fn22911(m, 82573472)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188850
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188851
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
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	n = base.F64_div(base.F64_sub(g, f), i)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = n
	o = base.F64_div(base.F64_sub(h, e), i)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_neg(o)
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
}
func Fn13750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, e, i, c, n, d, o, p, j, q, r, s, t, u int32
	var f, v, w, x, y, z, A, B, g, h, C int32
	_, _, _ = k, t, v
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	i = *(*int32)(unsafe.Add(a, _consts[111]))
	if l0 != i {
		goto d
	}
	g = e
	h = l1
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return h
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
	if l1 == i {
		g = e
		h = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17055
	c = Fn22911(m, 83112920)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17056
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17057
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17059
	if d == j {
		goto c
	}
	t = Fn3413(m, d, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17061
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	v = Fn3413(m, f, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[4]))
		z = *(*int32)(unsafe.Add(a, _consts[5]))
		A = base.I32_div_s(c-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = B
		h = c
		goto b
	}
a:
	return 0
}
func Fn13751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, e, i, c, n, d, o, p, j, q, r, s, t, u int32
	var f, v, w, x, y, z, A, B, g, h, C int32
	_, _, _ = k, t, v
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	i = *(*int32)(unsafe.Add(a, _consts[111]))
	if l0 != i {
		goto d
	}
	g = e
	h = l1
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return h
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
	if l1 == i {
		g = e
		h = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17062
	c = Fn22911(m, 83115008)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17063
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17064
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17066
	if d == j {
		goto c
	}
	t = Fn3413(m, d, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17068
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	v = Fn3413(m, f, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[4]))
		z = *(*int32)(unsafe.Add(a, _consts[5]))
		A = base.I32_div_s(c-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = B
		h = c
		goto b
	}
a:
	return 0
}
func Fn13769(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, j, e, k, l, n, o, p, d, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47794
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47795
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47796
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o <= 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47801
	if c != 0 {
		goto d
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
d:
	t = Fn3482(m, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47798
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47799
	Fn22925(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, c, p, e, q, d, r, g, s, t, u, v, w int32
	var f, h, x, i, y, z, j, A, B, C, D, E int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 544326975225860
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	c = Fn22911(m, 83111256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126737
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e = Fn22911(m, 82750104)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126738
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	d = Fn4163(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126739
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = 0
	if d == g {
		f = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-2263) < 2 {
		f = d
		goto b
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126740
	h = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn5598(m, e, f, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = 0
		y = *(*int32)(unsafe.Add(a, _consts[4]))
		z = *(*int32)(unsafe.Add(a, _consts[5]))
		j = 2048
		A = base.I32_div_s(c-z, j)
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(i)
		*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		B = *(*int32)(unsafe.Add(a, _consts[4]))
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		D = base.I32_div_s(l0-C, j)
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, p, c, q, r, s, t, u, d int32
	var g, v, f, h, w, x, y, z int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170722
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == e {
		c = e
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-6861) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170723
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 == 0 {
		d = e
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-6861) {
		d = l2
		goto d
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170724
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = *(*int32)(unsafe.Add(a, _consts[113]))
	if g&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = g | 1
	Fn13990(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170725
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170728
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto b
	}
	w = Fn2167(m, f, h)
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
func Fn14157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, i, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _ = n, s, u, x
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 76080
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76081
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	h = *(*int32)(unsafe.Add(a, _consts[114]))
	d = Fn15667(m, l2, h, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76082
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76083
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76084
	l = *(*int32)(unsafe.Add(a, _consts[115]))
	n = Fn1723(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76085
	p = Fn1708(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76086
	r = *(*int32)(unsafe.Add(a, _consts[116]))
	s = Fn1723(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76087
	u = Fn1723(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 76088
	w = *(*int32)(unsafe.Add(a, _consts[117]))
	x = Fn1723(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 76089
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return z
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
a:
	return 0
}
func Fn14193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, e, d, n, o, p, q, r, f, s int32
	var t, g, u, v, w, x, y, z int32
	var A float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124460
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124461
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn14168(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124462
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124463
	d = Fn17681(m, c, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124465
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+132))
	A = m.T0[q].(func(*base.Module, int32) float64)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124466
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g = Fn18016(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124467
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn7831(m, f, base.B2i32(t != s), base.F64_gt(A, float64(0)), g, v)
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
func Fn14331(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, s, t, c, u, g, v, w, x, y, z int32
	var A, B, C, D, E, F, h, d, G, e, f, i, j, k, H, l int32
	var I, J, K int32
	_ = n
	n = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 100841
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn22911(m, 82571160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 100842
	s = Fn25510(m, 82575928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn22907(m, s, 10)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 16
	v = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b+g))) = v
	w = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
	x = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = x
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = y
	z = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = z
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = A
	B = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = F - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = G
	i = h
c:
	j = 4
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	l = i + -1
	if l != 0 {
		e = e + j
		f = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 100843
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	I = Fn3469(m, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, _consts[131])) = I
		K = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn14421(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, f, c, o, p, q, e, r, h, s int32
	var t, u, v, w, g, x, y, z, A, B, C int32
	_, _ = i, x
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110261
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	d = Fn22911(m, 82646704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110262
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110264
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110265
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110266
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(p < q) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110267
	e = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = 0
	if e == h {
		g = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-862) < 26 {
		g = e
		goto c
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110270
	if d == 0 {
		goto b
	}
	x = Fn3482(m, d, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110266
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z < A {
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
func Fn14626(m *base.Module) int32 {
	a := m.M
	var i, j, b, k, c, l, d, n, e, o, p, q, g, r, s, t int32
	var f, u, v, h, w, x, y, z, A int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9710
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83156272)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9711
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83154896)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9712
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 82576512)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9713
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = *(*int32)(unsafe.Add(a, _consts[132]))
	Fn1710(m, e, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = base.I32_div_s(d-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	f = Fn22911(m, 82646704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3419(m, f)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		h = 0
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = *(*int32)(unsafe.Add(a, _consts[5]))
		y = base.I32_div_s(c-x, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
		z = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(z)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn14738(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, o, b, p, e, f, q, c, r, s, t, j, d, u, k, v int32
	var w, x, y, z, g, h, A, B, l, C, D, n, E, F int32
	i = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 531012576608258
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto b
	}
	f = Fn14727(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123638
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn4355(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123640
	s = Fn4366(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		n = 0
		goto d
	}
	j = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123641
	d = Fn4367(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123643
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = 0
	if d == k {
		g = k
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = Fn14827(m, l0, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123640
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	l = B + j
	C = Fn4366(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		j = l
		goto e
	}
	n = l
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return n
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
func Fn14887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, f, p, q, r, d, s, t, u int32
	var v, w, e, x, y, g, z, A int32
	var h float64
	_, _ = i, n
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162089
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn14880(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 696145479204865
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+152))
	d = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162092
	if d == t {
		goto c
	}
	v = Fn13583(m, d, float64(0), float64(4))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 48
	return g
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162093
	e = Fn22911(m, 83101624)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162094
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = float64(0)
	Fn13485(m, e, h, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		g = e
		goto d
	}
a:
	return 0
}
func Fn14918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, b, o, d, h, p, q, i, c, r, e, s, j, f, t int32
	var k, u, v, w, x, y, l, z, A int32
	g = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 665629736566786
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == g {
		goto a
	}
	h = Fn14876(m, d, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if h != 0 {
		l = h
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 154980
	q = 0
	i = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l1 == q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154981
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn17681(m, l1, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154983
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 695711687507969
	if f == s {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154985
	k = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if c == t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	l = x
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 48
	return l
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
b:
	return 0
}
func Fn15248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, p, q, c, r, e, s, f, t, g int32
	var h, u, v, w, x, y, z, i, A int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80048
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == d {
		c = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 1470 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80049
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80050
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	e = Fn15667(m, l3, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn21101(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80052
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == h {
		goto c
	}
	if g < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80054
	u = Fn8460(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return i
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80053
	x = *(*int32)(unsafe.Add(a, _consts[135]))
	y = Fn8458(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = y
	goto f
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
func Fn15252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, k, b, l, n, o, p, q, r, c, s, f, t, g, u, h int32
	var e, i, v, w, x, y, z, j, A, B int32
	d = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80058
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 == d {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 1470 {
		c = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80059
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80060
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[136]))
	f = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80061
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn21101(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80063
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e < h {
		goto e
	}
	i = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80062
	if c == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_s(i)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80064
	v = Fn8460(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return j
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80065
	x = *(*int32)(unsafe.Add(a, _consts[137]))
	y = Fn8458(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
	goto g
e:
	i = h
	goto f
}
func Fn15383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, n, e, o, p, q, r, g, s, t int32
	var f, u, v, w int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 94845762797572
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	c = Fn22911(m, 82573992)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22084
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn22911(m, 82577544)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22085
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 82574504)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22086
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1648(m, e, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22087
	q = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if q&1 != 0 {
		goto b
	}
	Fn2562(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22088
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1763(m, d, e, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22089
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn1634(m, c, d, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22090
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83191592)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22091
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn15342(m, f, c, l1, 0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn15811(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, f, p, g, h, q, d, r, s int32
	var e, t, u, v, w, x, y, z, A, B int32
	_, _ = u, w
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 579773340319747
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+68))
	f = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134990
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134992
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134993
	e = Fn1572(m, d, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134994
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134995
	u = Fn1586(m, e, 32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134996
	w = Fn1572(m, e, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 134997
	y = Fn1573(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn16222(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var k, u, b, v, h, w, d, x, y, z int32
	var A, B, C, D, l, i, n, c, e, f, o, p, g, q, r, s float64
	var t, E, j float64
	k = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 788998377177089
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 788843758354433
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if h == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if w != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183705
	if d == 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(d)+24))
	B = *(*float64)(unsafe.Add(a, uint32(d)+8))
	l = base.F64_sub(A, B)
i:
	i = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	n = base.F64_sub(l, base.F64_add(i, i))
	c = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	if base.F64_le(n, base.F64_add(c, c)) != 0 {
		goto j
	}
	if l1 != 0 {
		t = c
		goto k
	}
	e = float64(12)
	f = base.F64_mul(n, float64(0.25))
	if base.F64_ne(e, e) != 0 {
		p = e
		goto d
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	g = f
l:
	if base.F64_ne(c, c) != 0 {
		r = c
		goto e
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
	s = g
m:
	t = s
k:
	j = base.F64_add(i, t)
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return j
a:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183707
	if d == 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+32))
	D = *(*float64)(unsafe.Add(a, uint32(d)+16))
	l = base.F64_sub(C, D)
	goto i
j:
	if l1 != 0 {
		j = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183708
	E = Fn16227(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	j = base.F64_mul(E, float64(0.5))
	goto f
d:
	g = p
	goto l
b:
	if base.F64_le(e, f) != 0 {
		goto n
	}
	o = f
o:
	p = o
	goto d
n:
	o = e
	goto o
e:
	s = r
	goto m
c:
	if base.F64_ge(c, g) != 0 {
		goto p
	}
	q = g
q:
	r = q
	goto e
p:
	q = c
	goto q
g:
	return float64(0)
}
func Fn16376(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, g, h, n, c, o, p, q, r, s, t, u, v int32
	var w, f, i, d, x, y, z, A, B, e, C, D int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48132
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = *(*int32)(unsafe.Add(a, _consts[140]))
	if h&g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = h | 1
	Fn16368(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48133
	c = Fn16375(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	e = -2
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return e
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = *(*int32)(unsafe.Add(a, _consts[141]))
	q = Fn1952(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48135
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	t = Fn2171(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t + 1
g:
	i = -1
	if f < 1 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48137
	d = Fn1703(m, c, f+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48138
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48139
	y = Fn1708(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48140
	A = Fn21098(m, d, -2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48136
	v = Fn1732(m, c, 58)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto g
}
func Fn16409(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, e, i, o, c, p, f, g, j, q, r, d, s int32
	var t, h, u, v, w, x, y, z, A int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 449322298638339
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = Fn16410(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104618
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if e == 0 {
		goto b
	}
	c = Fn17680(m, e, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		d = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104619
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if g != 0 {
		goto d
	}
	d = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104621
	s = Fn25510(m, 83283184)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = Fn22907(m, s, 1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = *(*int32)(unsafe.Add(a, _consts[5]))
		y = base.I32_div_s(h-x, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
		*(*int32)(unsafe.Add(a, uint32((h+15)&-4))) = d
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return h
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104620
	j = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	q = Fn18009(m, c, j, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto c
}
func Fn16508(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, g, h, i, c, o, p, e, q, r, f, s, d int32
	var t, j, u, v, w, x, y, z, A, B int32
	_, _ = u, w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 676934090489860
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157612
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157613
	e = Fn1572(m, c, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157615
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[144]))
	f = Fn1572(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157617
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	d = Fn1572(m, f, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157618
	if d == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157619
	u = Fn1586(m, d, 32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157620
	w = Fn1572(m, d, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 157621
	y = Fn1573(m, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn16603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, f, d, c, o, p, e, q, r, s, t, i, u int32
	var j, v, g, w, h, x, y, z, A int32
	_ = y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 247759483437058
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == k {
		goto a
	}
	d = f
	c = 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57687
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57688
	p = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e = Fn3618(m, d, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57690
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-4941) {
		j = e
		goto f
	}
	i = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	j = i
f:
	v = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if v <= p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57692
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	Fn3622(m, g, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57693
	y = Fn3413(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto h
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
	goto a
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57686
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		d = h
		c = c + 1
		goto d
	}
	goto c
	goto c
}
func Fn17023(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, n, o, e, c, p, f, d, q, r, s, g, t int32
	var u, h, v, w, x, y int32
	var z, i, A float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148314
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = Fn17022(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148316
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = Fn16991(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148318
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn16991(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148320
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	z = Fn15477(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148322
	if d == 0 {
		goto b
	}
	i = base.F64_convert_i32_s(n)
	A = Fn15477(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.F64_gt(z, A) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148324
	g = Fn15501(m, d, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148326
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn15496(m, c, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148328
	h = Fn15501(m, c, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148330
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn15496(m, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17106(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, c, r, g, s, t, h, d, e, u, v int32
	var w, x, i, f, y, z, j, A, B int32
	var C, k float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148670
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = Fn17107(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148672
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = 0
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if c == r {
		goto b
	}
	s = Fn16969(m, c, l0, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148674
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn16975(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148675
	C = Fn17108(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148677
	if e == 0 {
		goto b
	}
	if s != 0 {
		goto d
	}
	k = float64(0)
e:
	w = Fn15501(m, e, base.F64_sub(base.F64_neg(C), k))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = w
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148679
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	y = Fn16975(m, f, i)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = y
		goto f
	}
a:
	return 0
d:
	k = float64(5)
	goto e
}
func Fn17266(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, o, b, p, c, q, d, r, e, s, t, f, g, u, h, i int32
	var v, w, x, y int32
	var j, z, A, l, k float64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149773
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	c = Fn17271(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	d = Fn16958(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149777
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = *(*int32)(unsafe.Add(a, _consts[146]))
	if s != t {
		k = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149778
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149780
	g = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	z = Fn15477(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149782
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	i = Fn17030(m, h, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	A = Fn15477(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	l = base.F64_sub(A, z)
	if base.F64_lt(j, l) == 0 {
		k = j
		goto c
	}
	k = l
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return k
b:
	return float64(0)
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
}
func Fn17401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, p, b, q, c, f, r, g, s, t, h, u, v, d, i, j int32
	var w, k, l, n, x, y, z, A int32
	var o int64
	e = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 149993
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149994
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	f = Fn16546(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	s = *(*int32)(unsafe.Add(a, _consts[147]))
	if g == s {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[148]))
	if g == t {
		goto d
	}
	h = 89443304
e:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	d = u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149995
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = Fn16552(m, l2, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149997
	k = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if c == 0 {
		goto b
	}
	x = Fn17998(m, c, f, d, j, k, l, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 48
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
c:
	v = *(*int32)(unsafe.Add(a, _consts[149]))
	d = v
	goto f
d:
	h = 89443436
	goto e
}
func Fn17423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) {
	a := m.M
	var k, l, b, n, f, c, o, g, p, q, h, r, d, s, i, t int32
	var e, u, j, v, w, x int32
	var y float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151178
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l2 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151179
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn13826(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151181
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	g = Fn13685(m, c, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151183
	y = Fn17418(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = Fn12063(m, y)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151185
	if l1 == 0 {
		goto b
	}
	d = Fn16962(m, l1, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151186
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151187
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	i = Fn12321(m, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151189
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if d == 0 {
		goto b
	}
	e = Fn16962(m, d, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151191
	if e == j {
		goto b
	}
	Fn17043(m, e, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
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
func Fn17443(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var j, r, b, s, f, d, t, k, u, e, v, w, x, y, l, z int32
	var g, h, i, A, B, C, D int32
	var E, F, c, n, o, p, q float64
	_ = F
	j = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 559385130565634
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == j {
		goto a
	}
	d = Fn17438(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130243
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u <= k {
		q = l1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130244
	e = Fn3618(m, d, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130246
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-6455) {
		g = e
		goto f
	}
	l = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	g = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130247
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130249
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	E = Fn15477(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = Fn17362(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = base.F64_add(E, float64(21))
	if base.F64_ne(c, c) != 0 {
		o = c
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), l1), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	p = l1
g:
	q = p
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return q
a:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
d:
	p = o
	goto g
c:
	if base.F64_le(c, l1) != 0 {
		goto h
	}
	n = l1
i:
	o = n
	goto d
h:
	n = c
	goto i
}
func Fn17550(m *base.Module) int32 {
	a := m.M
	var o, p, b, q, d, r, h, e, s, t, i, j, u, f, v, w int32
	var k, l, x, c, g, y, z, A int32
	var n int64
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 448849852235781
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	d = Fn22911(m, 83263904)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104507
	h = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	e = Fn17547(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104509
	t = 0
	i = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if e == t {
		goto b
	}
	j = Fn17548(m, e, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	f = Fn17547(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104512
	w = 0
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if f == w {
		goto b
	}
	l = Fn17548(m, f, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104513
	c = 0
	g = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	Fn16896(m, d, h, j, l, g, g, c, c, float64(1), c, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 48
		return d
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
func Fn17614(m *base.Module) {
	a := m.M
	var b int32
	b = 0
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
	*(*int32)(unsafe.Add(a, _consts[166])) = b
	*(*int32)(unsafe.Add(a, _consts[167])) = b
	*(*int32)(unsafe.Add(a, _consts[168])) = b
	*(*int32)(unsafe.Add(a, _consts[169])) = b
	*(*int32)(unsafe.Add(a, _consts[170])) = b
	*(*int32)(unsafe.Add(a, _consts[171])) = b
	*(*int32)(unsafe.Add(a, _consts[172])) = b
	*(*int32)(unsafe.Add(a, _consts[173])) = b
	*(*int32)(unsafe.Add(a, _consts[174])) = b
	*(*int32)(unsafe.Add(a, _consts[175])) = b
	*(*int32)(unsafe.Add(a, _consts[176])) = b
	*(*int32)(unsafe.Add(a, _consts[177])) = b
	*(*int32)(unsafe.Add(a, _consts[178])) = b
	*(*int32)(unsafe.Add(a, _consts[179])) = b
	*(*int32)(unsafe.Add(a, _consts[180])) = b
	*(*int32)(unsafe.Add(a, _consts[181])) = b
	*(*int32)(unsafe.Add(a, _consts[182])) = b
	*(*int32)(unsafe.Add(a, _consts[183])) = b
	*(*int32)(unsafe.Add(a, _consts[184])) = b
	Fn25600(m, 83280560, 32)
	a = m.M
	return
}
func Fn19073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, o, h, c, p, i, q, r, s, t, f int32
	var u, v, g, w, d, x, y, z int32
	var A, B float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168857
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = Fn19064(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168859
	o = 0
	h = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == o {
		goto b
	}
	c = Fn17681(m, e, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168861
	if c == i {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+132))
	A = m.T0[s].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168862
	f = Fn19064(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168864
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	B = Fn17892(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168865
	g = Fn13826(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168867
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn13685(m, g, A)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168868
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = B
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return d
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
func Fn19204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, u, k, l, v, w, d, f, n, g, h, x, o int32
	var y, p, q, e, c, z, A, i, B, j, C, D, E, F, G int32
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u != 0 {
		goto d
	}
	if l3 == 0 {
		i = r
		goto c
	}
	if l2 == 0 {
		d = l1
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38621
	k = 65536
	if l3 < k {
		goto f
	}
	l = k
g:
	v = Fn22907(m, 82491528, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38622
	if d == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38623
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l3 < n {
		goto i
	}
	g = n
j:
	h = 0
	if g < 1 {
		c = h
		goto b
	}
	if f < 0 {
		c = h
		goto b
	}
	x = 0
	o = *(*int32)(unsafe.Add(a, _consts[186]))
	if o == x {
		c = h
		goto b
	}
	y = 0
	p = *(*int32)(unsafe.Add(a, _consts[187]))
	if uint32(p) <= uint32(f) {
		c = y
		goto b
	}
	q = p - f
	if uint32(q) < uint32(g) {
		goto k
	}
	e = g
l:
	if e == 0 {
		c = e
		goto b
	}
	base.MemoryCopy(m, d+12, o+f, e)
	c = e
b:
	if 1 <= c {
		goto m
	}
	i = -1
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return i
h:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38625
	j = Fn22911(m, 82571424)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38626
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	D = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn1605(m, j, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38627
	Fn22925(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = l3
	goto g
a:
	return 0
m:
	if d == l1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38624
	Fn1608(m, d, 0, l1, l2, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A + c
	i = c
	goto c
i:
	g = l3
	goto j
k:
	e = q
	goto l
}
func Fn19294(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, k, b, l, h, i, n, e, o, f, p, g, q, r, s, t int32
	var u, j, v, w, x, y, z, A, c, B, C int32
	d = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18985
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = *(*int32)(unsafe.Add(a, _consts[188]))
	if i&h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = i | 1
	Fn19285(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18986
	e = Fn19289(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e < 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18987
	f = Fn19291(m, l0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == e {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18988
	g = Fn19286(m, l0, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18989
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18990
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	r = Fn1709(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= g {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18991
	t = Fn1702(m, l0, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 61 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18992
	j = g + 1
	v = Fn1709(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18993
	x = Fn1702(m, l0, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 61 {
		c = d
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18994
	z = Fn1706(m, l0, e, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return c
a:
	return 0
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
}
func Fn19493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, j, c, k, d, l, e, h, i, q, r, f, s, t int32
	var n, u, v, g, w, x int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if 127 < l1 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto f
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k < 1 {
		g = o
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = 0
	e = l
	h = (d + 13) & -2
	i = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12606
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12607
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q <= e {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if l1 != r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12608
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12609
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s <= e {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+i)))
	g = t
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return g
c:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12605
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= l1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
	g = v
	goto b
i:
	g = 0
	goto b
h:
	n = e + 1
	if k != n {
		e = n
		h = h + 2
		i = i + 4
		goto g
	}
	goto i
d:
	return 0
}
func Fn19523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, e, j, k, l, n, o, p, c, d, q, r, s int32
	var t, u, f, v, w, x, y, z int32
	_, _, _, _ = n, r, t, w
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 19256
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, _consts[189]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = e | 1
	Fn19510(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19257
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19258
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19259
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[190]))
	n = Fn1723(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p < 1 {
		goto e
	}
	c = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19260
	d = Fn1846(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 92 {
		goto g
	}
	if d != 34 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19261
	r = Fn1586(m, l0, 92)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19262
	t = Fn1586(m, l0, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = c + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f < v {
		c = f
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19263
	w = Fn1586(m, l0, 34)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn19759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, j, b, k, c, l, n, o, h, d, p, e, q, r, f, s int32
	var t, g, u, v, w, x, y int32
	_ = q
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10915
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 83382640)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10916
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn21080(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[191]))
	if l3 == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10917
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = Fn19760(m, h, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10919
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = Fn3462(m, e, d, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10921
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	Fn19496(m, f, d)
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
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10922
	g = Fn22911(m, 83355544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10923
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int32)(unsafe.Add(a, _consts[192]))
	Fn19355(m, g, v, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10924
	Fn22925(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, k, b, l, n, d, o, c, p, e, q, r, s, i, t, u int32
	var v, w, x, f, y, z, j, A, B, C, D, g, E, F, G, H int32
	var I, J, K int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105444
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	Fn20499(m, l0, l1, l2, l3, l4, l5, h, l6, 100)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105445
	d = Fn22911(m, 83417904)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105446
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 82682920)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105447
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	i = 2048
	t = base.I32_div_s(c-s, i)
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	u = *(*int32)(unsafe.Add(a, _consts[193]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = base.I32_div_s(c-w, i)
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(e)
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	f = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	j = 2048
	A = base.I32_div_s(d-z, j)
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = base.I32_div_s(l0-C, j)
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105448
	g = Fn22911(m, 82646704)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105449
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn3419(m, g)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[4]))
		I = *(*int32)(unsafe.Add(a, _consts[5]))
		J = base.I32_div_s(l0-I, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
		K = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, d, f, o, p, q, g, e, r, s, t, h, c int32
	var u, i, v, w, x, y, z, j, A, B int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161142
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = Fn12308(m, d, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161144
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == q {
		goto b
	}
	r = Fn12308(m, e, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = r
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161145
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l2 == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161146
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = Fn17681(m, l2, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161147
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161149
	i = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = y
		goto d
	}
a:
	return 0
}
func Fn20498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, k, b, l, d, e, n, o, p, q, f, i, r, j, s, g int32
	var c, t, u, v, w, x, y int32
	_ = v
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 452977315807234
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105468
	o = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105470
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == q {
		goto b
	}
	i = Fn18001(m, f, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105472
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if e == 0 {
		goto b
	}
	j = Fn17680(m, e, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105473
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	c = Fn22911(m, 83412336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105475
	if g == 0 {
		goto b
	}
	v = Fn3413(m, g, c)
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
a:
	return
}
func Fn20754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, j, b, k, c, l, f, g, n, o, p, h, q, d, r, s int32
	var t, u, v, w, x, y int32
	var i int64
	_ = r
	e = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 331786223616005
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77251
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn22911(m, 83415192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77252
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77253
	h = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn20469(m, c, l3, f, g, base.B2i32(l4|n != 0), l5, l6, h, float64(1))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77255
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto b
	}
	r = Fn4068(m, d, l2, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(l1-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = c
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 48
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
func Fn20819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, j, b, k, c, l, f, g, n, o, p, h, q, d, r, s int32
	var t, u, v, w, x, y int32
	var i int64
	_ = r
	e = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 331811993419781
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77257
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn22911(m, 83416216)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77258
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77259
	h = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn20469(m, c, l3, f, g, base.B2i32(l4|n != 0), l5, l6, h, float64(1))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77261
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto b
	}
	r = Fn4068(m, d, l2, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(l1-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = c
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 48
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
func Fn20822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, j, b, k, c, l, f, g, n, o, p, h, q, d, r, s int32
	var t, u, v, w, x, y int32
	var i int64
	_ = r
	e = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 331395381592069
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn22911(m, 83416728)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77161
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77162
	h = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn20469(m, c, l3, f, g, base.B2i32(l4|n != 0), l5, l6, h, float64(2.5))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77164
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto b
	}
	r = Fn4068(m, d, l2, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(l1-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = c
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 48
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
func Fn20869(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var o, p, b, q, r, f, s, t, g, u, h, v, w, x, y, e int32
	var z, i, A, B, C, D, E, F int32
	var j, c, d, k, l, n float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 176231
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = Fn20870(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176233
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn20601(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 176235
	d = Fn20870(m, l0, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		l = c
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	n = d
e:
	g = Fn13825(m, base.F64_sub(n, j))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176236
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn12063(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176238
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	e = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176240
	if e == i {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+120))
	m.T0[C].(func(*base.Module, int32, int32))(m, e, g)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
d:
	n = l
	goto e
c:
	if base.F64_le(c, d) != 0 {
		goto f
	}
	k = d
g:
	l = k
	goto d
f:
	k = c
	goto g
}
func Fn20886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, b, h, f, n, c, o, d, p, q, r, e, s, t, u int32
	var v, w, x, y, z, i, j, A int32
	var k, B, C float64
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l2 == g {
		i = h
		j = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176259
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	k = Fn20590(m, f, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 176260
	c = Fn22911(m, 83429568)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176261
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83102656)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176263
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	q = *(*int32)(unsafe.Add(a, _consts[199]))
	B = Fn20887(m, l0, l1, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = B
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176264
	e = Fn22911(m, 83102656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 176266
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[199]))
	C = Fn20887(m, l0, l1, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = C
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = k
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = z
	j = c
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return j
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
func Fn21053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, e, f, o, p, d, q, r, s, t, u, v, c, w int32
	var g, h, i, j, k float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105161
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105162
	if l1 == 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	h = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	i = base.F64_abs(base.F64_sub(g, h))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	f = base.F64_lt(base.F64_abs(base.F64_sub(j, k)), float64(0.001))
	if f == 0 {
		goto d
	}
	if base.F64_lt(i, float64(0.001)) != 0 {
		c = 0
		goto a
	}
d:
	if f != 0 {
		goto e
	}
	if base.F64_lt(i, float64(0.001)) == 0 {
		goto f
	}
	if base.F64_gt(k, j) == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[200]))
	c = o
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.F64_gt(h, g) == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[201]))
	c = u
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105163
	d = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[202]))
	Fn1605(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105165
	Fn22925(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = *(*int32)(unsafe.Add(a, _consts[203]))
	c = p
	goto a
b:
	return 0
h:
	v = *(*int32)(unsafe.Add(a, _consts[204]))
	c = v
	goto a
}
func Fn21103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64 {
	a := m.M
	var x, y, b, z, i, A, j, k, d, l, e, B, C, n, D, o int32
	var E int32
	var p, f, q, r, F, s, g, t, u, v, h, w, c int64
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if l0 == x {
		c = l4
		goto a
	}
	if l2 <= l1 {
		c = l4
		goto a
	}
	if 34 < uint32(l3+-2) {
		c = l4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29141
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	i = Fn1702(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if i <= 47 {
		goto d
	}
	d = l1
	l = 0
	f = -9223372036854775807
e:
	q = 0
	r = base.I64_extend_i32_u(l3)
	F = base.I64_div_u_s(q-f, r)
	if l2 <= d {
		h = q
		goto f
	}
	s = 0
	e = d
	g = s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29143
	B = Fn1702(m, l0, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = Fn21100(m, B, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if g < s-F {
		c = l4
		goto a
	}
	if n < 0 {
		c = l4
		goto a
	}
	t = g * r
	u = base.I64_extend_i32_u(n)
	if t < f+u {
		c = l4
		goto a
	}
	v = t - u
	o = e + 1
	if l2 != o {
		e = o
		g = v
		goto g
	}
	h = v
f:
	if l != 0 {
		goto h
	}
	w = 0 - h
i:
	c = w
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return c
d:
	switch i + -43 {
	case 0:
		j = 0
		p = -9223372036854775807
		goto c
	default:
		c = l4
		goto a
	case 2:
		goto j
	}
b:
	return 0
c:
	k = l1 + 1
	if k == l2 {
		c = l4
		goto a
	}
	d = k
	l = j
	f = p
	goto e
j:
	j = 1
	p = int64(-9223372036854775807 - 1)
	goto c
h:
	w = h
	goto i
}
func Fn21130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, d, f, q, r, s, h, i, t int32
	var u, v, j, c, w, x int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 29107
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[205]))
	if g&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[205])) = g | 1
	Fn21129(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29108
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29109
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	e = Fn1709(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e <= l1 {
		c = 0
		goto b
	}
	d = l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29110
	f = Fn1702(m, l0, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29111
	r = Fn1936(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	if f == 92 {
		goto h
	}
	if f != 64 {
		c = 0
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29112
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = d + 1
	i = Fn1709(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e < h+i {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29114
	u = Fn2168(m, l0, h, l2, 0, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
a:
	return 0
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
d:
	c = 0
	goto b
g:
	j = d + 1
	if e != j {
		d = j
		goto f
	}
	goto d
	goto d
}
func Fn21403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, e, f, n, c, o, p, g, q, r, s, d, t int32
	var u, v, w, x, y, z, A int32
	var h, i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91062
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[206]))
	if f&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = f | 1
	Fn21404(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91063
	c = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91064
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(g)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91065
	d = Fn22911(m, 83452304)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[207]))
		v = 1
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(v)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = *(*int32)(unsafe.Add(a, _consts[5]))
		z = base.I32_div_s(l0-y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
		i = 4760304807238959104
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = i
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
		A = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21600(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var l, n, b, o, c, p, d, q, e, r, f, s, g, t, h, u int32
	var i, v, j, w, x, k, y, z, A, B, C int32
	_, _ = l, A
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 404216552095745
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
b:
	d = Fn21524(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn21517(m, d, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn21524(m, e, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn21517(m, f, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn21524(m, g, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn21517(m, h, 32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94126
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn21524(m, i, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	x = *(*int32)(unsafe.Add(a, _consts[208]))
	k = Fn21519(m, j, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94130
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = Fn21517(m, k, z)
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
func Fn21706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, p, b, q, d, e, f, g, h, k, c, r, l, s, t, n int32
	var u, o, i, v, w, x int32
	j = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 231043470721026
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53795
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53796
	if e == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53797
	if f < g {
		goto f
	}
	h = g
g:
	if h < 1 {
		goto b
	}
	k = 12
	c = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53798
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r <= c {
		goto c
	}
	l = d + k + c
	s = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53799
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if t <= c {
		goto c
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(e+k+c))))
	if s <= n {
		goto i
	}
	i = 1
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return i
c:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = base.B2i32(g < f) - base.B2i32(f < g)
	goto d
f:
	h = f
	goto g
j:
	i = -1
	goto d
i:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if u < n {
		goto j
	}
	o = c + 1
	if h == o {
		goto b
	}
	c = o
	goto h
e:
	return 0
}
func Fn21734(m *base.Module) {
	a := m.M
	var p, q, b, r, s, t, e, u, v, i, f, w, g, h, j, k int32
	var l, x, n, y, z, c, A, o, B, C, D, E, F, G, d, H int32
	var I, J, K int32
	var L, N int64
	_ = p
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 190116
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	s = Fn25510(m, 82575928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = Fn22907(m, s, 4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, _consts[209]))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, _consts[210]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	v = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = v - 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	if i < 1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = (e + 15) & -4
	h = w
	j = i
c:
	k = 4
	l = h + k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	n = j + -1
	if n != 0 {
		g = g + k
		h = l
		j = n
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[211])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 190117
	y = Fn25510(m, 83464920)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn22907(m, y, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 190118
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	o = *(*int32)(unsafe.Add(a, _consts[212]))
	if o&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[212])) = o | 1
	Fn21704(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[213]))
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(C)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, _consts[214])) = c
	H = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	I = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	J = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 48
	return
a:
	return
}
func Fn21824(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, o, c, i, e, p, g, q, h, r, s, t, d int32
	var u, j, v, w, x, y, z, A, f, B int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if o != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto g
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170575
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170576
	Fn1805(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170577
	g = Fn22907(m, 82491528, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170579
	if h == 0 {
		goto c
	}
	r = Fn22921(m, h, g, 0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 1 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	f = t
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return f
d:
	f = -1
	goto b
e:
	Fn22930(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
f:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	f = y
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d < j {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= d {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+12+d))))
	f = w
	goto b
a:
	return 0
}
func Fn22177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, e, k, l, n, c, o, d, p, q, r, h, s int32
	var t int32
	var u, v, f float32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 888564309032962
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206886
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83491128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn22249(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206888
	Fn22244(m, d, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206889
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if h == 114 {
		goto d
	}
	if h != 108 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206890
	if c == 0 {
		goto a
	}
	u = *(*float32)(unsafe.Add(a, uint32(c)+20))
	f = base.F32_neg(u)
c:
	*(*float32)(unsafe.Add(a, uint32(c)+32)) = f
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206892
	if c == 0 {
		goto a
	}
	f = float32(0)
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206891
	if c == 0 {
		goto a
	}
	v = *(*float32)(unsafe.Add(a, uint32(c)+20))
	f = base.F32_mul(v, float32(-0.5))
	goto c
}
func Fn22336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, c, l, d, n, o, f, p, g, q, r int32
	var s, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199132
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[218]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[218])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199133
	c = Fn22911(m, 83500384)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199134
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199135
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199136
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199137
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22520(m, d, l0, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199138
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = *(*int32)(unsafe.Add(a, _consts[219]))
	Fn22534(m, c, g, float64(180), q)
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
func Fn22732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, B, b, j, k, l, n, o, p, q, g, r, c, d, e, s int32
	var C, D, E, F, t, G, H, u, v, h, w, x, I, i, J, y int32
	var K, z, A int32
	var L int64
	f = 0
	B = m.G0
	b = B - 208
	m.G0 = b
	j = -1
	k = f
	l = f
	n = f
c:
	if j == 1 {
		c = k
		d = l
		e = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	q = *(*int32)(unsafe.Add(a, _consts[220]))
	if q == o {
		z = o
		A = p
		goto e
	}
	g = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	r = b + 12
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	c = 0
	d = q
	e = b + 188
d:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 194499
	s = Fn22735(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 194501
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = s
	D = Fn19219(m, d, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	y = D
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+184))
	z = y
	A = K
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 208
	return z
i:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto i
a:
	H = int32(m.ExcTag)
	L = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(F)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if c == 1 {
		y = 0
		goto h
	}
	Fn95(m, t, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	u = int32(L)
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	w = b + 12
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x == 0 {
		goto b
	}
	if w == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I == w {
		goto m
	}
	i = 0
n:
	if i != 0 {
		goto o
	}
	Fn95(m, h, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	j = i
	k = v
	l = d
	n = e
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	i = x
	goto n
}
func Fn22783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, l, b, n, f, g, c, o, d, p, q, r, s, k, t, e int32
	var h, u, v, w, x, y, i, z, A int32
	_ = w
	j = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 863460225187842
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == j {
		goto b
	}
	g = f
	c = 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if o <= c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201041
	d = Fn3618(m, g, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201043
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-8027) {
		e = d
		goto e
	}
	k = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	e = k
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201045
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	u = Fn1714(m, h, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201047
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l2 == 0 {
		goto b
	}
	w = Fn3413(m, l2, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201048
	Fn22783(m, e, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201040
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i != 0 {
		g = i
		c = c + 1
		goto c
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
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
a:
	return
}
func Fn22879(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, i, e, c, q, j, r, f, s, k, t int32
	var g, u, v, h, w, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p <= d {
		goto e
	}
	i = d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 200077
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	c = Fn1702(m, e, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 38 < c {
		goto g
	}
	if uint32(c+-9) < 2 {
		goto b
	}
	switch c + -32 {
	case 0, 2:
		goto b
	case 1:
		goto c
	default:
	}
	if c != 13 {
		goto c
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != d {
		goto h
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 200078
	t = *(*int32)(unsafe.Add(a, _consts[221]))
	g = Fn22782(m, l0, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 200080
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	Fn22925(m, g)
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
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 200082
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto d
	}
	w = Fn1706(m, h, d, k)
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f < s {
		i = f
		goto f
	}
	goto b
g:
	j = c + -39
	if 23 < uint32(j) {
		goto c
	}
	if int32(1)<<(uint(j)%32)&14680321 != 0 {
		goto b
	}
	goto c
a:
	return 0
}
func Fn23565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, f, o, p, g, d, q, r, h, s int32
	var c, t, u, v, w, x, y, z, A int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36879
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, _consts[222]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[222])) = e | 1
	Fn23481(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36880
	n = *(*int32)(unsafe.Add(a, _consts[223]))
	f = 1
	Fn23484(m, n, l2, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36881
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36882
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p <= 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36883
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn23496(m, l1, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36884
	r = 0
	h = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn24200(m, d, l1, h, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36885
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 83686488)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36886
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[4]))
		w = *(*int32)(unsafe.Add(a, _consts[5]))
		x = base.I32_div_s(c-w, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
}
func Fn23604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, d, r, e, f, g, h, i, s, t int32
	var u, j, k, v, w, x, y int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37062
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	c = *(*int32)(unsafe.Add(a, _consts[222]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[222])) = c | 1
	Fn23481(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37063
	q = *(*int32)(unsafe.Add(a, _consts[225]))
	d = 2
	Fn23484(m, q, l2, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37064
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37065
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e <= 0 {
		goto b
	}
	f = (l2 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37066
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37067
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn23494(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37068
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	t = Fn23495(m, g, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37069
	if t != j {
		goto e
	}
	k = 89435048
f:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return v
a:
	return 0
b:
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
e:
	k = 89435044
	goto f
}
func Fn23634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, d, e, n, o, f, p, q, g, h, r, i, s int32
	var c, t, u, v, w, x, y, z int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 37214
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[222]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[222])) = e | 1
	Fn23481(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37215
	o = *(*int32)(unsafe.Add(a, _consts[226]))
	f = 1
	Fn23484(m, o, l2, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37216
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37217
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q <= 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37218
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn24179(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if uint32(h) <= 1114111 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37220
	i = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	s = *(*int32)(unsafe.Add(a, _consts[228]))
	c = Fn24163(m, i, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37222
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto f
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
f:
	Fn22925(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 37219
	w = Fn24294(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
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
}
func Fn23734(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) {
	a := m.M
	var i, j, b, k, c, f, l, n, o, p, d, g, q, r, s, t int32
	var e, h, u, v, w, x, y, z int32
	_, _, _ = o, s, w
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32875
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l0 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32876
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn2054(m, base.I32_wrap_i64(l1))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32878
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[229]))
	o = Fn4068(m, c, n, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32879
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn2054(m, base.I32_wrap_i64(l2))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32881
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[230]))
	s = Fn4068(m, d, r, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32882
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	h = Fn2054(m, base.I32_wrap_i64(l3))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32884
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[231]))
	w = Fn4068(m, e, v, h)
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
a:
	return
}
func Fn23857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, e, d, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37493
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37494
	i = *(*int32)(unsafe.Add(a, _consts[232]))
	Fn23755(m, i, l2, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37495
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37496
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37497
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	d = Fn23737(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37498
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	n = *(*int32)(unsafe.Add(a, _consts[229]))
	o = Fn23738(m, d, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37499
	q = *(*int32)(unsafe.Add(a, _consts[230]))
	r = Fn23738(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37500
	t = *(*int32)(unsafe.Add(a, _consts[231]))
	u = Fn23738(m, d, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37501
	w = Fn23732(m, c, base.I64_extend_i32_s(o), base.I64_extend_i32_s(r), base.I64_extend_i32_s(u))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
c:
	Fn22930(m)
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
func Fn24083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, c, h, n, o, p, q, r, s, t, u, i, v int32
	var d, w, x, y, z, A, B int32
	var e, f, g float64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160030481448962
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn23967(m, h, l2, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37261
	e = Fn23956(m, l2, 0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37262
	f = Fn23956(m, l2, 1, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37264
	if c == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	g = m.T0[s].(func(*base.Module, int32, float64, float64) float64)(m, c, e, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if base.F64_eq(g, g) != 0 {
		goto b
	}
	if base.F64_ne(e, e) != 0 {
		goto b
	}
	if base.F64_ne(f, f) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37265
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	i = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	v = *(*int32)(unsafe.Add(a, _consts[233]))
	d = Fn24163(m, i, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37267
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	Fn22925(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn1980(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return y
}
func Fn24392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, e, f, k, c, l, n, g, o, p, q, r, s int32
	var d, t, u, v, w, x, y, z, A, B int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26525
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[234]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[234])) = f | 1
	Fn24393(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26526
	c = Fn22911(m, 82646704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26527
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26528
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26529
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	r = *(*int32)(unsafe.Add(a, _consts[235]))
	s = *(*int32)(unsafe.Add(a, _consts[236]))
	d = Fn2175(m, l1, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26531
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	u = Fn1953(m, d, 13, 10)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = *(*int32)(unsafe.Add(a, _consts[5]))
		z = base.I32_div_s(l0-y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
		A = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn24407(m *base.Module) int32 {
	a := m.M
	var o, p, b, q, g, r, h, c, s, d, t, i, u, v, j, k int32
	var e, w, f, x, y, z, l, A int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 115302692028420
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[234]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[234])) = g | 1
	Fn24393(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[237]))
	if h != 0 {
		l = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26847
	c = Fn5114(m, 48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26848
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn5127(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26849
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = Fn5133(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26850
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	v = *(*int32)(unsafe.Add(a, _consts[56]))
	j = 0
	k = -1
	e = Fn5102(m, v, j, i, j, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26851
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn5134(m, c, -536870869)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26852
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn5103(m, c, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 26853
	Fn5103(m, f, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[237])) = e
	l = e
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return l
a:
	return 0
}
func Fn24626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, k, c, e, g, l, n, o, p, q, r, s, t, u int32
	var v, w, h, x, i, d, y, z int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l0 == f {
		d = f
		goto b
	}
	c = l0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32000
	if l1 == g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32001
	l = *(*int32)(unsafe.Add(a, _consts[238]))
	n = Fn1714(m, l1, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32002
	q = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if q&1 != 0 {
		goto h
	}
	Fn23502(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[239]))
	d = s
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return d
f:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = 0
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		c = i
		goto d
	}
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32005
	h = Fn4067(m, e, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	goto c
a:
	return 0
g:
	t = *(*int32)(unsafe.Add(a, _consts[240]))
	if c != t {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32003
	u = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if u&1 != 0 {
		goto j
	}
	Fn23502(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[241]))
	d = w
	goto b
}
func Fn24680(m *base.Module) {
	a := m.M
	var w, x, b, y, z, A, c, B, C, D, k, d, E, e, f, l int32
	var n, o, F, p, G, H, g, I, q, J, r, h, K, i, j, s int32
	var t, u, L, v, N int32
	var O, P, Q, R, S, T, U, V, W int64
	_ = w
	w = 0
	x = m.G0
	b = x - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 141089675673600
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = Fn25510(m, 82575928)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = Fn22907(m, z, 7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, _consts[242]))
	*(*int64)(unsafe.Add(a, uint32(b+64))) = O
	C = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = C
	P = *(*int64)(unsafe.Add(a, _consts[244]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[245]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	D = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = D - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 48
	if k < 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = E
	l = k
c:
	n = 4
	o = f + n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	p = l + -1
	if p != 0 {
		e = e + n
		f = o
		l = p
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[246])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 32851
	G = Fn25510(m, 82575928)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = Fn22907(m, G, 12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 16
	R = *(*int64)(unsafe.Add(a, _consts[247]))
	*(*int64)(unsafe.Add(a, uint32(b+q))) = R
	S = *(*int64)(unsafe.Add(a, _consts[248]))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = S
	T = *(*int64)(unsafe.Add(a, _consts[249]))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = T
	U = *(*int64)(unsafe.Add(a, _consts[250]))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = U
	V = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, _consts[252]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	J = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = J - q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	if r < 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = (g + 15) & -4
	j = K
	s = r
e:
	t = 4
	u = j + t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	v = s + -1
	if v != 0 {
		i = i + t
		j = u
		s = v
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, _consts[253])) = g
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 96
	return
a:
	return
}
func Fn24727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, o, c, p, d, h, i, q, r, f, s int32
	var t, u, v, w, g, x, y int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == j {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120433
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n < l0 {
		goto e
	}
	g = l1
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return g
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120441
	v = Fn24726(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120434
	c = Fn24726(m, l0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120435
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120437
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	i = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn1608(m, d, i, h, i, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = c
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120438
	f = Fn22911(m, 82587408)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120439
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1610(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120440
	Fn22925(m, f)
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
func Fn24972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, f, n, g, o, p, c, q, d, r, s, t, h int32
	var u, i, e, v, w, x, y int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 112269
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = f | 1
	Fn24793(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112270
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112271
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	o = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = Fn24727(m, p+2, g, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = base.I32_div_s(l1-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112273
	if c == d {
		goto b
	}
	Fn24730(m, c, h, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112275
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == i {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn24730(m, e, v, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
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
func Fn25097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, g, h, e, r, i, s, f int32
	var c, t, u, v, w, j, d, k, l, n, o, p, x, y, z int64
	q = m.G0
	b = q - 64
	m.G0 = b
	g = -1
	h = Fn34(m, l0, (l3^g)&1, l1, b)
	a = m.M
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
		t = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = v
		*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
		w = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = w
		*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(l2)+84)) = e
		j = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		k = base.I64_div_u_s(j, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+104)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		n = base.I64_div_u_s(l, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		p = base.I64_div_u_s(o, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = p
		x = o - p*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(x)
		y = l - n*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(y)
		z = j - k*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(z)
		*(*int32)(unsafe.Add(a, uint32(l2)+140)) = e
		*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (r + -1) & 255
		if 6 < uint32(i) {
			f = e
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[255])))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = s
			f = e
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[256])) = h
		f = g
	}
	m.G0 = b + 64
	return f
}
func Fn25130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, h, z, A, i, B, d, j, k, l, e, C, n int32
	var o, D, E, f, g, p, F, G, H, q, I, r, s, t, u, v int32
	var c int64
	_ = G
	w = m.G0
	b = w - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l2
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l2
	x = Fn25131(m, 0, l1, b+280, b+80, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 <= x {
		goto b
	}
	v = -1
c:
	m.G0 = b + 288
	return v
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h & -33
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	d = A
e:
	j = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k + j | k
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&8 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l | 32
	n = -1
g:
	if n != 0 {
		f = j
		g = d
		goto h
	}
	o = d
i:
	D = Fn25131(m, l0, l1, b+280, b+80, b+240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	g = o
h:
	if g == 0 {
		s = f
		goto j
	}
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if I != 0 {
		goto k
	}
	r = -1
l:
	s = r
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | h&32
	if t&32 != 0 {
		goto m
	}
	u = s
n:
	v = u
	goto c
a:
	return 0
d:
	i = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 0 {
		o = i
		goto i
	}
	d = i
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + C
	n = 0
	goto g
k:
	r = f
	goto l
m:
	u = -1
	goto n
}
func Fn25218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	g := m.M
	var k, d, l, C, n, o, h, i, p, q, r, a, s, b, t, u int32
	var v, e, w, j, f, c, x, y, z, A, B int32
	if l3 != 255 {
		if l1 < 1 {
		} else {
			a = 16711935
			s = l2 & a * l3
			b = 8
			t = 8388736
			u = 255 - l3
			v = int32(uint32(l2)>>(uint(b)%32)) & a * l3
			e = l0
			w = l1
			for {
				j = *(*int32)(unsafe.Add(g, uint32(e)))
				f = 8
				c = 16711935
				x = int32(uint32(j) >> 24)
				y = int32(uint32(j)>>(uint(f)%32))&c*u + x*(int32(uint32(v+int32(uint32(v)>>(uint(b)%32))&a+t)>>(uint(b)%32))&a)
				z = 8388736
				A = j&c*u + x*(int32(uint32(s+int32(uint32(s)>>(uint(b)%32))&a+t)>>(uint(b)%32))&a)
				*(*int32)(unsafe.Add(g, uint32(e))) = (y+int32(uint32(y)>>(uint(f)%32))&c+z)&-16711936 | int32(uint32(A+int32(uint32(A)>>(uint(f)%32))&c+z)>>(uint(f)%32))&c
				B = w + -1
				if B != 0 {
					e = e + 4
					w = B
					continue
				}
				break
				break
			}
		}
	} else {
		if l1 < 1 {
		} else {
			k = 16711935
			d = l0
			l = l1
			for {
				C = *(*int32)(unsafe.Add(g, uint32(d)))
				n = int32(uint32(C) >> 24)
				o = n * (l2 & k)
				h = 8
				i = 16711935
				p = 8388736
				q = n * (int32(uint32(l2)>>8) & k)
				*(*int32)(unsafe.Add(g, uint32(d))) = int32(uint32(o+int32(uint32(o)>>(uint(h)%32))&i+p)>>(uint(h)%32))&i | (q+int32(uint32(q)>>(uint(h)%32))&i+p)&-16711936
				r = l + -1
				if r != 0 {
					d = d + 4
					l = r
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var e, k, i, l, a, n, b, f, o, p, q, r, s, t, u, v int32
	var g, w, j, x, d, y, z, A, B, h, C, D, E, F int32
	if l3 == 255 {
		if l1 < 1 {
		} else {
			g = l0
			w = l1
			j = l2
			for {
				x = *(*int32)(unsafe.Add(c, uint32(j)))
				d = 16711935
				y = *(*int32)(unsafe.Add(c, uint32(g)))
				z = -1
				A = int32(uint32(y^z) >> 24)
				B = x & d * A
				h = 8
				C = 8388736
				D = int32(uint32(x)>>(uint(h)%32)) & d * A
				*(*int32)(unsafe.Add(c, uint32(g))) = int32(uint32(B+int32(uint32(B)>>(uint(h)%32))&d+C)>>(uint(h)%32))&d + y + (D+int32(uint32(D)>>(uint(h)%32))&d+C)&-16711936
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
			k = l1
			i = l2
			for {
				l = *(*int32)(unsafe.Add(c, uint32(i)))
				a = 16711935
				n = l & a * l3
				b = 8
				f = 8388736
				o = *(*int32)(unsafe.Add(c, uint32(e)))
				p = -1
				q = int32(uint32(o^p) >> 24)
				r = int32(uint32(n+int32(uint32(n)>>(uint(b)%32))&a+f)>>(uint(b)%32)) & a * q
				s = int32(uint32(l)>>(uint(b)%32)) & a * l3
				t = int32(uint32(s+int32(uint32(s)>>(uint(b)%32))&a+f)>>(uint(b)%32)) & a * q
				*(*int32)(unsafe.Add(c, uint32(e))) = int32(uint32(r+int32(uint32(r)>>(uint(b)%32))&a+f)>>(uint(b)%32))&a + o + (t+int32(uint32(t)>>(uint(b)%32))&a+f)&-16711936
				u = 4
				v = k + p
				if v != 0 {
					e = e + u
					k = v
					i = i + u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25286(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, v, w, x, d, y, z, A, B, C, e, h, b, f, D int32
	var E, i, F, G, H, I, j, k, J, c, l, n, K, L, o, N int32
	var O, P, Q, p, q, R, r int32
	var S, s, T, t int64
	_, _, _, _ = G, O, S, T
	if l0 != 0 {
		goto d
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[257]))
	if u == g {
		d = g
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[257]))
	w = Fn25286(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
e:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[258]))
	if z == y {
		e = d
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[258]))
	B = Fn25286(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B | d
f:
	h = *(*int32)(unsafe.Add(a, _consts[259]))
	if h == 0 {
		n = e
		goto g
	}
	b = h
	f = e
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D == E {
		c = f
		goto b
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, b, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I != 0 {
		goto i
	}
	c = -1
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l != 0 {
		b = l
		f = c
		goto h
	}
	n = c
g:
	return n
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == L {
		goto c
	}
	o = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q != 0 {
		goto c
	}
	return -1
a:
	return 0
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == k {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = m.T0[J].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(j-k), 1)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = s
	c = f
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == q {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = m.T0[R].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(p-q), 1)
	a = m.M
k:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = t
	return r
}
func Fn25297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, d, r, e, s, t, u, J, K, g, c, v, w, L, N int32
	var h, x, i, y, j, z, f, A, B, C, O, P, k, l, D, E int32
	var F, n, G, o, H, I, p, Q int32
	q = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = q
	e = d
	s = q
	for {
		t = r << 8
		if b <= e {
			g = t
			c = e
		} else {
			u = e + 1
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
			J = *(*int32)(unsafe.Add(a, uint32(l1)))
			K = int32(*(*uint8)(unsafe.Add(a, uint32(J+e))))
			g = t | K
			c = u
		}
		v = 1
		if s&v == 0 {
			r = g
			e = c
			s = v
			continue
		}
		break
		break
	}
	if g == 0 {
		H = c
	} else {
		if c < b {
			w = c + 1
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
			L = *(*int32)(unsafe.Add(a, uint32(l1)))
			N = int32(*(*uint8)(unsafe.Add(a, uint32(L+c))))
			h = N
			x = w
		} else {
			h = 0
			x = c
		}
		i = x + h*g
		if i < b {
			y = i
		} else {
			y = b
		}
		if i < 0 {
			j = b
		} else {
			j = y
		}
		if h != 0 {
			z = 0
			f = j
			A = h
			for {
				B = z << 8
				if b <= f {
					k = B
					l = f
				} else {
					C = f + 1
					*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
					O = *(*int32)(unsafe.Add(a, uint32(l1)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(O+f))))
					k = B | P
					l = C
				}
				D = A + -1
				if D != 0 {
					z = k
					f = l
					A = D
					continue
				}
				break
				break
			}
			E = k + -1
			F = l
		} else {
			E = -1
			F = j
		}
		n = E + F
		if n < b {
			G = n
		} else {
			G = b
		}
		if n < 0 {
			o = b
		} else {
			o = G
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
		H = o
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	p = H - d
	if p|d < I {
	} else {
		if b < d {
		} else {
			if b-d < p {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
				Q = *(*int32)(unsafe.Add(a, uint32(l1)))
				*(*int32)(unsafe.Add(a, uint32(l0))) = Q + d
			}
		}
	}
	return
}
func Fn25298(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, e, a, t, f, u, v, w, x, T, y, z, j, c, A, U int32
	var B, d, C, k, D, l, E, F, g, G, H, V, I, n, J, o int32
	var K, L, N, h, O, W, p, P, Q, q, R, S, r, i int32
	s = 0
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	a = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	t = a >> 31 & a
	f = t
	u = s
	v = t
	w = s
	for {
		x = u << 8
		if a <= f {
			z = f
			j = x
			c = v
		} else {
			T = int32(*(*uint8)(unsafe.Add(b, uint32(e+f))))
			y = f + 1
			z = y
			j = x | T
			c = y
		}
		A = 1
		if w&A == 0 {
			f = z
			u = j
			v = c
			w = A
			continue
		}
		break
		break
	}
	if c < a {
		U = int32(*(*uint8)(unsafe.Add(b, uint32(e+c))))
		B = c + 1
		d = U
	} else {
		B = c
		d = 0
	}
	C = 0
	if d == C {
		q = 0
		R = C
	} else {
		k = B + d*l2
		if k < a {
			D = k
		} else {
			D = a
		}
		if k < 0 {
			l = a
		} else {
			l = D
		}
		E = 0
		F = d
		g = l
		G = l
		for {
			H = E << 8
			if a <= g {
				n = H
				J = g
				o = G
			} else {
				V = int32(*(*uint8)(unsafe.Add(b, uint32(e+g))))
				I = g + 1
				n = H | V
				J = I
				o = I
			}
			K = F + -1
			if K != 0 {
				E = n
				F = K
				g = J
				G = o
				continue
			}
			break
			break
		}
		L = d
		N = 0
		h = o
		for {
			O = N << 8
			if a <= h {
				p = O
				P = h
			} else {
				W = int32(*(*uint8)(unsafe.Add(b, uint32(e+h))))
				p = O | W
				P = h + 1
			}
			Q = L + -1
			if Q != 0 {
				L = Q
				N = p
				h = P
				continue
			}
			break
			break
		}
		q = n
		R = p
	}
	S = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	r = R - q
	i = d*(j+1) + q + 2
	if r|i < S {
	} else {
		if a < i {
		} else {
			if a-i < r {
			} else {
				*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
				*(*int32)(unsafe.Add(b, uint32(l0))) = e + i
			}
		}
	}
	return
}
func Fn25398(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32, l5 float32, l6 float32) {
	a := m.M
	var y, f, z, g, A, B, h, C, D, E, o, F, G, i, p, H float32
	var j, q, I float32
	var J, K, L, aA, aB, aC, aD, N, r, O, k, aE, aF, P, s, Q int32
	var t, aG, R, l, aH, S, aI, T, U, u, aJ, aK, V, aL, aM, W int32
	var aN, aO, b, aP, aQ, X, aR, aS, Y, Z, aT, aa, aU, aV, c, aW int32
	var aX, ab, aY, aZ, ac, ad, a0, ae, a1, a2, d, a3, a4, af, a5, a6 int32
	var ag, ah, a7, ai, a8, a9, e, ba, bb, aj, bc, bd, ak, al, be, am int32
	var v, an, w, bf, ao, n, bg, ap, bh, aq, ar, x, bi, bj int32
	var bk, as, at, au, av, aw, ax, ay, az, bl int64
	y = base.F32_mul(l4, float32(0.5))
	if base.F32_lt(l6, y) != 0 {
		goto b
	}
	f = y
c:
	z = base.F32_mul(l3, float32(0.5))
	if base.F32_lt(l5, z) != 0 {
		goto d
	}
	g = z
e:
	if base.F32_ne(g, float32(0)) != 0 {
		goto a
	}
	if base.F32_ne(f, float32(0)) != 0 {
		goto a
	}
	J = 0
	Fn25395(m, l0, 12)
	a = m.M
	K = 1
	L = Fn25391(m, l0, J, K)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(L)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(L))) = l1
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = l1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA + K
	A = base.F32_add(l1, l3)
	Fn25392(m, l0, A, l2)
	a = m.M
	B = base.F32_add(l2, l4)
	Fn25392(m, l0, A, B)
	a = m.M
	Fn25392(m, l0, l1, B)
	a = m.M
	Fn25392(m, l0, l1, l2)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aB == J {
		goto f
	}
	aC = Fn25391(m, l0, 3, 1)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bk
f:
	return
b:
	f = l6
	goto c
a:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = aD + 28
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if N <= r {
		goto g
	}
	if r != 0 {
		goto h
	}
	O = 8
i:
	k = O
j:
	if k < N {
		k = k << 1
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aF = Fn89(m, aE, k<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aF
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = 2
	Q = P + s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t < Q {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = P
	U = aG
l:
	u = U + T<<3
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aJ + s
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK + 1
	V = u + 8
	h = base.F32_add(l2, f)
	*(*float32)(unsafe.Add(a, uint32(V)+4)) = h
	*(*float32)(unsafe.Add(a, uint32(V))) = l1
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = l1
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL + 1
	C = float32(0.5522848)
	D = base.F32_mul(f, C)
	E = base.F32_sub(h, D)
	o = base.F32_add(l1, g)
	F = base.F32_mul(g, C)
	G = base.F32_sub(o, F)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aM != 0 {
		goto m
	}
	W = 1
	aN = Fn25391(m, l0, 0, W)
	a = m.M
	as = 0
	*(*int64)(unsafe.Add(a, uint32(aN))) = as
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = as
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO + W
m:
	b = Fn25391(m, l0, 2, 3)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*float32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*float32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*float32)(unsafe.Add(a, uint32(b))) = l1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP + 1
	i = base.F32_add(l1, l3)
	p = base.F32_sub(i, g)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aQ != 0 {
		goto n
	}
	X = 1
	aR = Fn25391(m, l0, 0, X)
	a = m.M
	at = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = at
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = at
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS + X
n:
	Y = 1
	Z = Fn25391(m, l0, Y, Y)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(Z)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(Z))) = p
	H = base.F32_add(p, F)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aT != 0 {
		goto o
	}
	aa = 1
	aU = Fn25391(m, l0, 0, aa)
	a = m.M
	au = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = au
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV + aa
o:
	c = Fn25391(m, l0, 2, 3)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*float32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*float32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*float32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(c))) = H
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW + 1
	j = base.F32_add(l2, l4)
	q = base.F32_sub(j, f)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aX != 0 {
		goto p
	}
	ab = 1
	aY = Fn25391(m, l0, 0, ab)
	a = m.M
	av = 0
	*(*int64)(unsafe.Add(a, uint32(aY))) = av
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aZ + ab
p:
	ac = 1
	ad = Fn25391(m, l0, ac, ac)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(ad)+4)) = q
	*(*float32)(unsafe.Add(a, uint32(ad))) = i
	I = base.F32_add(q, D)
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a0 != 0 {
		goto q
	}
	ae = 1
	a1 = Fn25391(m, l0, 0, ae)
	a = m.M
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(a1))) = aw
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aw
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2 + ae
q:
	d = Fn25391(m, l0, 2, 3)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*float32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*float32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*float32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*float32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*float32)(unsafe.Add(a, uint32(d))) = i
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a3 + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a4 != 0 {
		goto r
	}
	af = 1
	a5 = Fn25391(m, l0, 0, af)
	a = m.M
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(a5))) = ax
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6 + af
r:
	ag = 1
	ah = Fn25391(m, l0, ag, ag)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(ah)+4)) = j
	*(*float32)(unsafe.Add(a, uint32(ah))) = o
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a7 != 0 {
		goto s
	}
	ai = 1
	a8 = Fn25391(m, l0, 0, ai)
	a = m.M
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(a8))) = ay
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ay
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a9 + ai
s:
	e = Fn25391(m, l0, 2, 3)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*float32)(unsafe.Add(a, uint32(e)+16)) = l1
	*(*float32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*float32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*float32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*float32)(unsafe.Add(a, uint32(e))) = G
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bb != 0 {
		goto t
	}
	aj = 1
	bc = Fn25391(m, l0, 0, aj)
	a = m.M
	az = 0
	*(*int64)(unsafe.Add(a, uint32(bc))) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bd + aj
t:
	ak = 1
	al = Fn25391(m, l0, ak, ak)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(al)+4)) = h
	*(*float32)(unsafe.Add(a, uint32(al))) = l1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if be == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = 2
	an = am + v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w < an {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = am
	ar = bf
w:
	x = ar + aq<<3
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x))) = 3
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bi + v
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj + 1
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = bl
u:
	return
d:
	g = l5
	goto e
h:
	O = r
	goto i
k:
	if t != 0 {
		goto x
	}
	R = 8
y:
	l = R
z:
	if l < Q {
		l = l << 1
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = Fn89(m, aH, l<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	T = aI
	U = S
	goto l
x:
	R = t
	goto y
v:
	if w != 0 {
		goto A
	}
	ao = 8
B:
	n = ao
C:
	if n < an {
		n = n << 1
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ap = Fn89(m, bg, n<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ap
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aq = bh
	ar = ap
	goto w
A:
	ao = w
	goto B
}
func Fn25619(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, G, H, h, I, p, J, i, q, r, s, j, x, y, g int32
	var t, K, k, u, z, e, L, f, d, v, l, A, n, o, B, c int32
	var C, w, D, N, O, P, E int32
	F = m.G0
	b = F - 32
	m.G0 = b
	if l0 != 0 {
		goto f
	}
	E = 0
g:
	m.G0 = b + 32
	return E
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967295
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = G
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if I != 0 {
		h = h + 1
		goto h
	}
	p = h + 0
	J = m.G0
	i = J - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	if p != 0 {
		goto i
	}
	g = 0
b:
	m.G0 = i + 16
	t = Fn25609(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if g < 1 {
		goto d
	}
	k = l0
	u = p
	z = g
	e = (t + 13) & -2
j:
	L = m.G0
	f = L - 16
	m.G0 = f
	if b != 0 {
		goto k
	}
	d = 98526576
l:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto m
	}
	if v < 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = -3
a:
	m.G0 = f + 16
	if c == -1 {
		goto d
	}
	C = 0
	if C < c {
		goto o
	}
	w = C
p:
	D = z + -1
	if D != 0 {
		k = k + w
		u = u - w
		z = D
		e = e + 2
		goto j
	}
d:
	N = Fn25610(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	E = N
	goto g
i:
	q = l0
	r = p
	s = 0
e:
	j = Fn25613(m, 0, q, r, i+8)
	a = m.M
	if j == -1 {
		g = s
		goto b
	}
	if j <= -1 {
		goto e
	}
	x = s + 1
	y = r - j
	if y != 0 {
		q = q + j
		r = y
		s = x
		goto e
	}
	g = x
	goto b
c:
	return 0
k:
	d = b
	goto l
m:
	if v < 1 {
		goto q
	}
	if e == 0 {
		goto r
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = -3
	goto a
n:
	l = Fn25612(m, f+12, 68806271, 1, d)
	a = m.M
	if 4 < uint32(l) {
		c = l
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A < 65536 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A&1023 | 56320
	c = l
	goto a
q:
	n = Fn25612(m, f+8, k, u, d)
	a = m.M
	if 4 < uint32(n) {
		c = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o < 65536 {
		B = o
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o&1023 | 56320
	B = int32(uint32(o)>>10) + 55232
s:
	if e == 0 {
		c = n
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
	c = n
	goto a
o:
	w = c
	goto p
}
func Fn25666(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	k := m.M
	var b, c, a, d, z, e, f, l, A, B, g, C, n, h, o, p int64
	var i, D, q, j, r, s, E, F, t, u, v, G, w, x, y, H int64
	b = 4294967295
	c = l2 & b
	a = 32
	d = int64(uint64(l0) >> (uint(a) % 64))
	z = c * d
	e = int64(uint64(l2) >> (uint(a) % 64))
	f = l0 & b
	l = z + e*f
	A = l << (uint(a) % 64)
	B = A + c*f
	*(*int64)(unsafe.Add(k, uint32(l5))) = B
	g = l1 & b
	C = g * c
	n = C + e*d
	h = l3 & b
	o = n + h*f
	p = o + (int64(uint64(l)>>(uint(a)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(z)))<<(uint(a)%64))
	i = int64(uint64(l1) >> (uint(a) % 64))
	D = c * i
	q = D + g*e
	j = int64(uint64(l3) >> (uint(a) % 64))
	r = q + f*j
	s = r + h*d
	E = p + s<<(uint(a)%64)
	*(*int64)(unsafe.Add(k, uint32(l5)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(A))) + E
	F = d * j
	t = F + e*i
	u = t + h*g
	v = u + (base.I64_extend_i32_u(base.B2i32(uint64(n) < uint64(C))) + base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(n))))
	G = h * i
	w = G + g*j
	x = v + w<<(uint(a)%64)
	y = x + (int64(uint64(s)>>(uint(a)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(D)))+base.I64_extend_i32_u(base.B2i32(uint64(r) < uint64(q)))+base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(r))))<<(uint(a)%64))
	H = y + (base.I64_extend_i32_u(base.B2i32(uint64(p) < uint64(o))) + base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(p))))
	*(*int64)(unsafe.Add(k, uint32(l4))) = H
	*(*int64)(unsafe.Add(k, uint32(l4)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(F))) + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(t))) + j*i + base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(u))) + (base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(G)))<<(uint(a)%64) | int64(uint64(w)>>(uint(a)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(v))) + base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(x))) + base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(y)))
	return
}
