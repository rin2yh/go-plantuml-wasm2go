package p142

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p141"
	"math"
	"unsafe"
)

func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, b, j, k, d, c, l, e, n, o, p, q, f, r, s int32
	var t, u, v, w, x, y, g, z int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if h < l3 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto d
	}
b:
	if l4 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 143415
	c = Fn22907(m, 82491528, d+l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143416
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn1608(m, e, n, c, 0, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143417
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn1608(m, l1, l2, c, p, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = u + l3
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
c:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	g = l3
	goto e
a:
	return
}
func Fn299(m *base.Module) {
	a := m.M
	var k, l, b, n, d, o, p, c, q, r, e, f, s, i, t, g int32
	var h, u, j, v, w, x int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185643
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	d = Fn302(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185644
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185645
	c = Fn22907(m, 82492552, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185646
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == r {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185647
	if f < 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= f {
		goto b
	}
	i = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(i+f<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185648
	t = 0
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == t {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185649
	if h < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= h {
		goto b
	}
	j = 2
	*(*int32)(unsafe.Add(a, uint32(i+h<<(uint(j)%32)))) = j
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
a:
	return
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
func Fn306(m *base.Module) {
	a := m.M
	var k, l, b, n, d, o, p, c, q, r, e, f, s, i, t, g int32
	var h, u, j, v, w, x int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185636
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	d = Fn302(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185637
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185638
	c = Fn22907(m, 82492552, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185639
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == r {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185640
	if f < 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= f {
		goto b
	}
	i = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(i+f<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185641
	t = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == t {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185642
	if h < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= h {
		goto b
	}
	j = 2
	*(*int32)(unsafe.Add(a, uint32(i+h<<(uint(j)%32)))) = j
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
a:
	return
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
func Fn329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, c, u, v, g, w, h, x, i, y, j int32
	var k, z, l, n, o, e, f, A, d, B, C, D int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104110
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if l1 == p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s-t == l2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104112
	c = Fn220(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if uint32(c+-65) < 26 {
		goto f
	}
	g = c
g:
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	if v == w {
		goto h
	}
	h = c
i:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if h != x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104114
	i = 89434444
	y = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if j&1 == y {
		e = i
		f = j
		goto b
	}
	d = i
c:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return B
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
	*(*int32)(unsafe.Add(a, _consts[9])) = f | 1
	Fn277(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104116
	n = 89434436
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	if o&1 != 0 {
		d = n
		goto c
	}
	e = n
	f = o
	goto b
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104115
	k = 89434436
	z = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if l&1 == z {
		e = k
		f = l
		goto b
	}
	d = k
	goto c
f:
	g = c | 32
	goto g
h:
	h = g
	goto i
}
func Fn409(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, g, h, d, e, i, p, j, f, q, r int32
	var s, t, u, v, w int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89336
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn370(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89337
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < 1 {
		goto c
	}
	h = g
	d = (l0 + 15) & -4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89338
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89339
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89340
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89341
	Fn238(m, c, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = h + -1
	if j != 0 {
		h = j
		d = d + 4
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89342
	f = Fn22911(m, 82508880)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[1]))
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		u = base.I32_div_s(f-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return f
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
func Fn468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, c, p, q, r, s, g, h, t, e int32
	var u, v, w, x, y, d, z, A, B, C, D, E, f, F, G int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115014
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115015
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+104))
	c = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115018
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if base.B2i32(uint32(g+-5119) < 378)&base.B2i32(uint32(g+-5327) < 4294967220) != 0 {
		e = c
		goto d
	}
	h = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	e = h
d:
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	x = Fn25522(m, 82544760)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = m.T0[w].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115019
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = q
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-5416) < 6 {
		f = d
		goto c
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return f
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
func Fn503(m *base.Module) {
	a := m.M
	var g, h, b, i, e, j, k, l, f, n, o, p, c, q, r, s int32
	var t, u, v, d, w, x, y, z, A, B, C, D int32
	_, _ = g, C
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111341
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = Fn22911(m, 83713752)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn24747(m, e, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111343
	f = Fn22911(m, 83713752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111344
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn24747(m, f, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111345
	c = Fn22911(m, 82516056)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111346
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111347
	d = Fn22911(m, 82516312)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111348
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		x = *(*int32)(unsafe.Add(a, _consts[18]))
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[1]))
		A = *(*int32)(unsafe.Add(a, _consts[2]))
		B = base.I32_div_s(d-A, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
		C = 0
		*(*int32)(unsafe.Add(a, _consts[19])) = d
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn615(m *base.Module) {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, d, q, r, s, t int32
	var u, v, e, w, x, y, z, A, B, f, C, D, E, F, G, H int32
	var I, J int32
	_, _ = g, I
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115180
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = Fn22911(m, 82520480)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115181
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[21])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115182
	d = Fn22911(m, 82520736)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115183
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = base.I32_div_s(d-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[23])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115184
	e = Fn22911(m, 82520992)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115185
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	x = *(*int32)(unsafe.Add(a, _consts[24]))
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = base.I32_div_s(e-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, _consts[25])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115186
	f = Fn22911(m, 82521248)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115187
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		D = *(*int32)(unsafe.Add(a, _consts[26]))
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[1]))
		G = *(*int32)(unsafe.Add(a, _consts[2]))
		H = base.I32_div_s(f-G, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
		I = 0
		*(*int32)(unsafe.Add(a, _consts[27])) = f
		J = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn632(m *base.Module) {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, d, q, r, s, t int32
	var u, v, e, w, x, y, z, A, B, f, C, D, E, F, G, H int32
	var I, J int32
	_, _ = g, I
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110889
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = Fn22911(m, 82521776)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110890
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[28]))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[29])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110891
	d = Fn22911(m, 82522032)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110892
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = base.I32_div_s(d-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[31])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110893
	e = Fn22911(m, 82522288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = base.I32_div_s(e-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, _consts[33])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110895
	f = Fn22911(m, 82522544)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110896
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		D = *(*int32)(unsafe.Add(a, _consts[34]))
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[1]))
		G = *(*int32)(unsafe.Add(a, _consts[2]))
		H = base.I32_div_s(f-G, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
		I = 0
		*(*int32)(unsafe.Add(a, _consts[35])) = f
		J = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, f, c, d, e, o, p, g, q, r int32
	var s, t, u, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119687
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if k&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119688
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119689
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n < 1 {
		goto c
	}
	f = 0
	c = f
	d = f
f:
	e = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4+c)))
	if e == 0 {
		goto d
	}
	if l0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = Fn24778(m, l0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119689
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = d + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < q {
		c = c + 4
		d = g
		goto f
	}
c:
	Fn22930(m)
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119691
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r <= d {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4+c)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return s
}
func Fn772(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, f, g, e, d, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119558
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if k&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119559
	c = Fn22911(m, 82565776)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119560
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119561
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = 2
	if g < l0 {
		goto c
	}
	e = g
d:
	d = Fn24726(m, e, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119563
	if d != 0 {
		goto e
	}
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
	e = l0
	goto d
e:
	u = Fn24731(m, d, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return c
}
func Fn808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, c, d, e, f, o, g, h, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _ = i, v, y
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 148160
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if l&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148161
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if l1 <= c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148162
	d = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = 300
	o = base.I32_rem_s(l1, f)
	g = l1 - o + c + f
	h = Fn24718(m, g, d, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = h
	if h != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148163
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[39]))
	v = Fn24794(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148164
	x = *(*int32)(unsafe.Add(a, _consts[40]))
	y = Fn24794(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = g
d:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return A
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
}
func Fn824(m *base.Module, l0 float64, l1 int32) float64 {
	b := m.M
	var f, g, c, h, d, i, j int32
	var e, a float64
	_ = f
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 498765962149888
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	d = *(*int32)(unsafe.Add(b, _consts[41]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[41])) = d | 1
	Fn820(m)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	switch l1 + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		a = l0
	}
a:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[0])) = j
	m.G0 = c + 16
	return a
c:
	return float64(0)
f:
	if base.F64_ne(l0, float64(3.141592653589793)) != 0 {
		goto g
	}
	a = float64(-1.5707963267948966)
	goto a
e:
	a = base.F64_neg(l0)
	goto a
d:
	a = base.F64_add(l0, float64(-1.5707963267948966))
	goto a
g:
	if base.F64_ne(l0, float64(2.356194490192345)) == 0 {
		a = float64(-0.7853981633974483)
		goto a
	}
	e = float64(1.5707963267948966)
	if base.F64_ne(l0, e) == 0 {
		a = float64(0)
		goto a
	}
	if base.F64_eq(l0, float64(0)) != 0 {
		a = e
		goto a
	}
	if base.F64_ne(l0, float64(-0.7853981633974483)) == 0 {
		a = float64(2.356194490192345)
		goto a
	}
	if base.F64_ne(l0, float64(-1.5707963267948966)) != 0 {
		a = l0
		goto a
	}
	a = float64(3.141592653589793)
	goto a
}
func Fn901(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, c, q, r, f, s, t, u, g int32
	var v, h, w, x, d, y, z, A, e, B int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 119615
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119616
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	o = Fn24876(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		e = l0
		goto b
	}
	c = l0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119617
	q = Fn24876(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == c {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119618
	f = Fn24876(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	t = Fn24876(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn24876(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn24876(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn24877(m, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119623
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn24876(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119616
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	z = Fn24876(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = d
		goto d
	}
	e = d
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return e
a:
	return 0
}
func Fn1336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, c, g, n, o, h, p, q, r, d, i, s, j int32
	var e, t, u, v, w, x, y, z, A int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 486297672089603
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113227
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto a
	}
	Fn1337(m, c, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113229
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == h {
		goto a
	}
	Fn1338(m, d, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113231
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	Fn1338(m, e, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = u
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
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
	return
}
func Fn1628(m *base.Module, l0 int32) {
	a := m.M
	var h, u, b, i, j, k, l, v, n, w, e, c, d, x, o, y int32
	var z, p, A, B, C, q, r, f, s, D, g, E, F, t int32
	var G int64
	h = 0
	u = m.G0
	b = u - 192
	m.G0 = b
	i = l0 + 12
	j = -1
	k = h
	l = h
d:
	if j == 1 {
		c = k
		d = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	v = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == v {
		t = n
		goto b
	}
	e = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = 0
	d = b + 176
e:
	if c == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if c == 1 {
		goto h
	}
	Fn95(m, o, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 192
	return
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t = F
	goto b
f:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto j
a:
	C = int32(m.ExcTag)
	G = int64(m.ExcVals[0])
	m.ExcPending = 0
	if C == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 94929
	Fn1629(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto k
h:
	z = 0
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = z
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 94930
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	Fn22925(m, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
l:
	q = int32(G)
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if D == b {
		goto n
	}
	g = 0
o:
	if g != 0 {
		goto p
	}
	Fn95(m, f, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j = g
	k = r
	l = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g = s
	goto o
}
func Fn1801(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var q, r, b, d, c, e, l, f, n, g, s, t, u, v, w, h int32
	var i, x, y, z, A int32
	var o, p, j, B, k int64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == q {
		goto c
	}
	if 1 <= l1 {
		goto d
	}
	h = d
	k = 0
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return k
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137916
	i = Fn22911(m, 82571424)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137917
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1610(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137918
	Fn22925(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137913
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l <= f {
		g = 0
		goto f
	}
	o = base.I64_extend_i32_s(l - f)
	if l1 < o {
		goto g
	}
	p = o
h:
	n = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + n
	g = n
f:
	j = base.I64_extend_i32_s(g)
	if l1 <= j {
		h = d
		k = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137915
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	B = m.T0[u].(func(*base.Module, int32, int64) int64)(m, c, l1-j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = w
	k = base.I64_extend_i32_s(g + base.I32_wrap_i64(B))
	goto b
g:
	p = l1
	goto h
a:
	return 0
}
func Fn1821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, e, f, g, c, k, l, n, o, p, q, r, s, h int32
	var d, t, u, v, w int32
	_, _ = k, q
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l2 < i {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121489
	if l1 == f {
		goto c
	}
	if l3 < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < l2 {
		goto b
	}
	if g-l2 < l3 {
		goto b
	}
	if l3 == 0 {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121491
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 13464722472960
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	k = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+180))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = s
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 48
	return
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121492
	d = Fn22911(m, 82571680)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121493
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121494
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
	return
}
func Fn1838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, o, g, e, p, q, r, s, h, f, i, c, d, t int32
	var j, u, k, v, w, x, y, z int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3163
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	g = l2 - l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+132))
	m.T0[r].(func(*base.Module, int32, int32))(m, l0, g+e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if e+(l1^-1) < 0 {
		goto c
	}
	h = 1
	f = e<<(uint(h)%32) + -2
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3164
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3165
	d = i + -1
	if d < 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= d {
		goto a
	}
	j = (c + 13) & -2
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j+f))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3166
	k = d + g
	if k < 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= k {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(j+(l2<<(uint(h)%32)-l1<<(uint(h)%32))+f))) = uint16(u)
	if 0 < 0-l1+d {
		f = f + -2
		i = d
		goto d
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + x
	m.G0 = b + 32
	return
b:
	return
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
}
func Fn2166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, h, b, i, e, c, j, k, f, l, d, n, o, p, q, r int32
	var s int32
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 < g {
		goto b
	}
	if l2 < l1 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if c == e {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	if l4 < j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k < l2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65
	if l3 == 0 {
		goto c
	}
	f = l2 - l1
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l4+f <= l {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67
	d = Fn22911(m, 82571680)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1610(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69
	Fn22925(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66
	Fn1608(m, c, l1, l3, l4, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 48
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
func Fn2264(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, e, k, c, l, n, o, p, q, r, s, t, u, v int32
	var d, w, f, x, y, g, z, A, B, C, D, h int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49479
	c = Fn22911(m, 82686064)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49480
	n = Fn25510(m, 82685800)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn22907(m, n, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 7500
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49481
	Fn4385(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49482
	d = Fn22911(m, 82592760)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn2133(m, d)
	a = m.M
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	g = 2048
	z = base.I32_div_s(c-y, g)
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = base.I32_div_s(l0-B, g)
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = D
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
a:
	return
}
func Fn2923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, g, p, q, c, r, h, s, t, u int32
	var v, w, d, x, y int32
	var e, f int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == i {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 3960 {
		goto e
	}
d:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54901
	if l0 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54902
	e = Fn2897(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54904
	f = Fn2897(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == f {
		goto f
	}
	d = base.B2i32(f < e) - base.B2i32(e < f)
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return d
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54909
	v = Fn2925(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = v
		goto c
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54905
	c = Fn2914(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54906
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn2914(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54908
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	t = Fn2924(m, c, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto c
}
func Fn2966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, d, n, o, p, q, r, s, e int32
	var t, u, v, w, x, c, y, z int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[43]))
	if l1 == i {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if l1 == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[45]))
	if l1 == k {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[46]))
	if l1 == l {
		goto f
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	if l1 == n {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	if l1 == o {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	if l1 == p {
		c = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53013
	q = Fn2913(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = q
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
g:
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = x
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53020
	v = Fn2967(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53019
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	if e&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = e | 1
	Fn2849(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
h:
	u = *(*int32)(unsafe.Add(a, _consts[51]))
	c = u
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53014
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = s
	goto a
b:
	return 0
}
func Fn3052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, q, r, f, d, s, t, u, e int32
	var g, v, c, w, x, y int32
	var h int64
	_, _, _ = n, q, t
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 50800
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, _consts[52]))
	n = Fn4162(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50801
	p = *(*int32)(unsafe.Add(a, _consts[53]))
	q = Fn4162(m, l1, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50802
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50804
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d = Fn3449(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50805
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	t = Fn2857(m, h, base.I64_extend_i32_s(f))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50806
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 50807
	g = Fn2939(m, h, f, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50808
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82624272)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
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
func Fn3056(m *base.Module) {
	a := m.M
	var k, l, b, n, d, o, p, c, q, r, e, f, s, i, t, g int32
	var h, u, j, v, w, x int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58562
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	d = Fn2936(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58563
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58564
	c = Fn22907(m, 82492552, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58565
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == r {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58566
	if f < 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= f {
		goto b
	}
	i = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(i+f<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58567
	t = 0
	g = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == t {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58568
	if h < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= h {
		goto b
	}
	j = 2
	*(*int32)(unsafe.Add(a, uint32(i+h<<(uint(j)%32)))) = j
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
a:
	return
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
func Fn3160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, e, r, s, f, t, u, v, c, w, g, h, x int32
	var i, y, d, z, A, B, j, k, l, C, n, D, E int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53642
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	e = *(*int32)(unsafe.Add(a, _consts[57]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = e | 1
	Fn3125(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53643
	s = 0
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53644
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+116))
	c = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53645
	if c == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x << 3
	y = *(*int32)(unsafe.Add(a, uint32(h+i)+16))
	if 4294967289 < uint32(y+-3797) {
		j = c
		k = h
		l = i
		goto e
	}
	d = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	j = d
	k = B
	l = A << 3
e:
	C = *(*int32)(unsafe.Add(a, uint32(k+l)+16))
	if C&-2 != 3792 {
		n = j
		goto f
	}
b:
	n = 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return n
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
}
func Fn3280(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	*(*int32)(unsafe.Add(a, _consts[59])) = b
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	*(*int32)(unsafe.Add(a, _consts[61])) = b
	*(*int32)(unsafe.Add(a, _consts[62])) = b
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	*(*int32)(unsafe.Add(a, _consts[65])) = b
	*(*int32)(unsafe.Add(a, _consts[66])) = b
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	*(*int32)(unsafe.Add(a, _consts[68])) = b
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	*(*int32)(unsafe.Add(a, _consts[71])) = b
	*(*int32)(unsafe.Add(a, _consts[72])) = b
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int32)(unsafe.Add(a, _consts[77])) = b
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	*(*int32)(unsafe.Add(a, _consts[79])) = b
	*(*int32)(unsafe.Add(a, _consts[80])) = b
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	*(*int32)(unsafe.Add(a, _consts[82])) = b
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	*(*int32)(unsafe.Add(a, _consts[85])) = b
	*(*int32)(unsafe.Add(a, _consts[55])) = b
	*(*int32)(unsafe.Add(a, _consts[56])) = b
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	Fn25600(m, 82639600, 31)
	a = m.M
	return
}
func Fn3498(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, c, o, p, q, r, s, t, u, d int32
	var v, w, x, e, y, z, A, f, B, C, D, E, F, g, G int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3402
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+224))
	c = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3403
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3404
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+108))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	g = 1
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return g
a:
	return 0
c:
	d = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3405
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+104))
	e = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3406
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = Fn3988(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3404
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = z + d*31
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+108))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = f
		goto e
	}
	g = f
	goto d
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
func Fn3530(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, j, k, c, l, n, o, p, q, r, s, f, t int32
	var d, u, v, e, w, x, y, z int32
	_ = q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58640
	Fn3529(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58642
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+204))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + -1
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58643
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		v = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
		m.G0 = b + 32
		return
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58644
	e = Fn22911(m, 82587408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58645
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58646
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
func Fn3590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, b, l, d, n, o, p, q, r, e, s, h, f, c, i int32
	var t, u, j, v, w, x int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39548058861569
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto b
	}
	n = Fn1943(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		j = g
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9209
	if l1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9210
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
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return j
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(r+-317) < 418) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9210
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = l1
g:
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9211
	i = base.I32_div_s(f, int32(32))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9212
	if f < -31 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= i {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+i<<2)))
	j = int32(uint32(u)>>(uint(f&31)%32)) & 1
	goto c
f:
	e = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9210
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = e
	goto g
}
func Fn3647(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var s, t, b, u, f, g, h, n, c, v, o, i, j, e, k, w int32
	var l, x, y, z, A, B int32
	var d, p, q, r float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 886
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l0 == s {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < 0 {
		goto e
	}
	if f != 0 {
		goto f
	}
	k = -1
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return k
c:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 889
	l = Fn22911(m, 82573472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 890
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn1610(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 891
	Fn22925(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = f + -1
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	n = h + g
	c = base.I32_div_s(n, int32(2))
	if n < -1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v <= c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 888
	d = *(*float64)(unsafe.Add(a, uint32((l0+19)&-8+c<<3)))
	o = base.F64_gt(d, l1) - base.F64_gt(l1, d)
	if o != 0 {
		i = o
		goto h
	}
	p = float64(1)
	q = base.F64_div(p, d)
	r = base.F64_div(p, l1)
	i = base.F64_eq(l1, l1) - base.F64_eq(d, d) + base.F64_gt(q, r) - base.F64_gt(r, q)
h:
	if i < 0 {
		goto i
	}
	if i == 0 {
		k = c
		goto b
	}
	j = c + -1
	e = h
j:
	if e <= j {
		g = j
		h = e
		goto g
	}
	k = e ^ -1
	goto b
i:
	j = g
	e = c + 1
	goto j
a:
	return 0
}
func Fn3816(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, d, f, g, l, h, n, o, p, q, e, r int32
	var s, t int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 521658137837570
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == i {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121459
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121460
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d < l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121463
	h = Fn22911(m, 82670264)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121464
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1610(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121465
	Fn22925(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121461
	e = Fn22911(m, 82662264)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121462
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn3821(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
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
a:
	return 0
}
func Fn4380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, f, h, d, i, j, e, k, l, n, t, o, c int32
	var u, v, w, g, x, p, y, z, A, B, C, D, E, F int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q < f {
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101836
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto d
	}
	j = l1
e:
	e = j
f:
	if e < l1 {
		e = e << 1
		goto f
	}
	o = e
	c = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101837
	u = Fn25510(m, 82571160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101838
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = Fn22907(m, u, w+o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101839
	p = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn1608(m, c, p, g, p, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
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
	k = base.I32_rem_s(l1, f)
	l = 0
	if l < k {
		goto h
	}
	n = l
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = l1 - k + n
	c = t
	goto g
d:
	j = i
	goto e
h:
	n = f
	goto i
a:
	return
}
func Fn4402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, o, h, f, p, q, r, g, s int32
	var d, t, u, v, w, x, y, z int32
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 8063
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = Fn3988(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8064
	c = Fn4398(m, l0, l1, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8065
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	o = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34703335751681
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == o {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	if c == p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8067
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = c
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = base.I32_div_s(d-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return t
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
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 8066
	r = base.I32_rem_s(e&2147483647, q)
	g = Fn4400(m, l0, l1, r, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8067
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = g
	goto d
}
func Fn4449(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, c, d int32
	a = *(*int32)(unsafe.Add(e, uint32(l1)+16))
	b = -2
	c = -296
	d = -4
	return base.B2i32(uint32(a+-1729) < 6064) & base.B2i32(uint32(a+-1829) < 4294967198) & (base.B2i32(uint32(a+-2247) < 4294966880) & base.B2i32(uint32(a+-2279) < 4294967266)) & (base.B2i32(uint32(a+-2867) < 4294966712) & base.B2i32(uint32(a+-3659) < 4294966506)) & (base.B2i32(uint32(a+-3683) < 4294967274) & base.B2i32(uint32(a+-3713) < 4294967268)) & (base.B2i32(uint32(a+-3717) < uint32(b)) & base.B2i32(uint32(a+-3729) < 4294967286)) & (base.B2i32(uint32(a+-3803) < 4294967224) & base.B2i32(uint32(a+-4101) < uint32(c))) & (base.B2i32(uint32(a+-4319) < 4294967082) & base.B2i32(uint32(a+-4403) < 4294967214)) & (base.B2i32(uint32(a+-4417) < uint32(d)) & base.B2i32(uint32(a+-4459) < 4294967278)) & (base.B2i32(uint32(a+-4467) < uint32(b)) & base.B2i32(uint32(a+-4475) < uint32(d))) & (base.B2i32(uint32(a+-4485) < uint32(b)) & base.B2i32(uint32(a+-4489) < uint32(b))) & (base.B2i32(uint32(a+-4515) < 4294967276) & base.B2i32(uint32(a+-4693) < 4294967126)) & (base.B2i32(uint32(a+-5695) < 4294966298) & base.B2i32(uint32(a+-5995) < uint32(c))) & (base.B2i32(uint32(a+-6143) < 4294967150) & base.B2i32(uint32(a+-6535) < 4294966906)) & (base.B2i32(uint32(a+-6745) < 4294967090) & base.B2i32(uint32(a+-6749) < uint32(b))) & (base.B2i32(uint32(a+-7061) < 4294966986) & base.B2i32(uint32(a+-7345) < 4294967014)) & (base.B2i32(uint32(a+-7351) < uint32(b)) & base.B2i32(uint32(a+-7629) < 4294967030)) & base.B2i32(uint32(a+-7791) < 4294967138)
}
func Fn4480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, o, p, f, q, r, s, t, u, g, v int32
	var w, x, c, y, h, i, z, A, B, C, D, E, d, F, G int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l1 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9410
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	f = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	d = f
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return d
d:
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		d = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9411
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9413
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 1 {
		goto e
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(h == i))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(base.B2i32(z == i))
e:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(A)
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = base.I32_div_s(l0-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	d = c
	goto a
b:
	return 0
}
func Fn4835(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, f, k, l, n, d, c, o, p, q, r, s int32
	var t, u, v, e, w, x, y, z, A, B, C int32
	_, _, _, _, _ = g, q, s, u, y
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 2147483647 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14943
	k = Fn1868(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14944
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14945
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14946
	q = Fn1586(m, c, 123)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14947
	s = Fn1626(m, c, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14948
	u = Fn1586(m, c, 44)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14949
	e = Fn1572(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14951
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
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
b:
	n = *(*int32)(unsafe.Add(a, _consts[87]))
	d = n
	goto c
a:
	return 0
d:
	y = Fn1586(m, e, 125)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14952
	A = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
}
func Fn5008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, c, p, q, r, s, t int32
	var u, d, v, w, x, e, y, z, A, B, C, D int32
	_, _ = w, y
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3478
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = Fn5009(m, l0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3479
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = Fn5010(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3481
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	d = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, c, p, q)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3482
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3483
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	w = Fn1849(m, l1, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3484
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	y = Fn1723(m, l1, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3485
	A = Fn5011(m, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
		C = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return l0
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
func Fn5091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, o, d, f, h, c, i, p, g, q, r, s, j, k int32
	var t, e, u, v, w, x int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33157147525121
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == l {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7721
	h = l1 & f
	if h < 0 {
		goto a
	}
	c = h
	i = 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p <= c {
		goto a
	}
	g = (d+15)&-4 + c<<2
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7722
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r <= c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7721
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = (i + 1) & f
	k = (j + c) & f
	if 0 <= k {
		c = k
		i = j
		goto e
	}
a:
	Fn22930(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4+c<<2))) = l2
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7723
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7724
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7725
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c < u {
		goto f
	}
	goto a
c:
	goto g
d:
	return
}
func Fn5273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, e, c, g, n, o, d, h, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, f, i, C, D int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 167980465913858
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == j {
		goto b
	}
	c = 0
	g = e
d:
	n = Fn1709(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39113
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == h {
		goto b
	}
	p = Fn1709(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = p
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
c:
	i = -1
	goto f
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39115
	if d == 0 {
		goto b
	}
	r = Fn1702(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39116
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39119
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l2, l1+c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn1919(m, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn1917(m, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if r != A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39111
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = c + 1
	g = f
	goto d
	goto c
}
func Fn5463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, c, w, x, y, d, z, A, B int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191215
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	if l3 <= 0 {
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191219
	p = Fn22907(m, 82491528, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191216
	d = Fn22911(m, 82573472)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191217
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191218
	Fn22925(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191220
	c = Fn22911(m, 82572704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191221
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191222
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
	return
}
func Fn5553(m *base.Module, l0 int32) {
	a := m.M
	var k, l, b, n, c, d, o, g, p, h, i, e, q, f, j, r int32
	var s, t int32
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 414241005764610
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 73018738999297
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if c == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96450
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	g = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if d == o {
		goto a
	}
	Fn17629(m, d, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96451
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 73018738999297
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == h {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96453
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == q {
		goto a
	}
	Fn17629(m, f, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 48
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
func Fn5592(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, g, l, e, n, f, h, c, o, p, q, r int32
	var s, t, u, v int32
	_, _ = q, s
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73035918868483
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == i {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17006
	l = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 73018738999297
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	if e == l {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17007
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == n {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17008
	c = Fn22911(m, 82674944)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17009
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn4116(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17010
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17011
	q = Fn3482(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17012
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = Fn3482(m, c, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 48
	return c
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
func Fn5638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, u, b, j, k, l, n, v, w, d, e, c, x, o, y, p int32
	var z, f, A, B, C, D, E, q, r, g, s, F, h, G int32
	var t float64
	var H int64
	i = 0
	u = m.G0
	b = u - 192
	m.G0 = b
	j = -1
	k = i
	l = i
d:
	if j == 1 {
		e = k
		c = l
		goto e
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	d = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	e = v
	c = b + 176
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	switch e {
	case 0:
		goto b
	case 1:
		goto g
	default:
	}
	Fn95(m, o, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = int32(m.ExcTag)
	H = int64(m.ExcVals[0])
	m.ExcPending = 0
	if E == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 50114
	f = Fn22911(m, 83101624)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 50115
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	t = float64(42)
	Fn13485(m, f, t, t)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 192
	return f
g:
	y = 0
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = y
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 50113
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	Fn13983(m, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	q = int32(H)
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == b {
		goto j
	}
	h = 0
k:
	if h != 0 {
		goto l
	}
	Fn95(m, g, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = h
	k = r
	l = c
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = s
	goto k
}
func Fn5645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, i, b, j, c, k, g, l, n, o, p, q, e, r, s, t int32
	var u, d, v, w, x, y, z, A, f, B, C, D, E, F int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12203
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn4163(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12204
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	if c == g {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[11]))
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
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12205
	d = Fn4163(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 322 {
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
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = base.I32_div_s(l0-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return
a:
	return
}
func Fn5925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, p, q, r, s, f, t, u, v, g int32
	var w, h, x, e, i, y, c, z, A int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105370
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l0 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105371
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = Fn5523(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105372
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105373
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = Fn5523(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105374
	q = Fn5543(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	if q != s {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105375
	f = 0
	t = Fn5543(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	if t != v {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105376
	g = Fn5544(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105377
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn5544(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == 0 {
		c = f
		goto b
	}
	e = h
e:
	if e != g {
		goto f
	}
	c = 1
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
d:
	c = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = Fn5544(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto e
	}
	goto d
	goto d
}
func Fn6011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, d, n, c, o, f, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, e, C, D int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68818
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68819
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
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-1453) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68819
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
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68820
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68819
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	c = d
	goto f
a:
	return 0
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68822
	z = *(*int32)(unsafe.Add(a, _consts[92]))
	A = Fn8458(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68821
	w = *(*int32)(unsafe.Add(a, _consts[92]))
	x = Fn8458(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto b
}
func Fn6058(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, q, b, r, e, c, s, t, u, d, v, f, w, g, n, o int32
	var h, x, y, z, i, j, k, A, B, C, p, D, E int32
	l = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 455141979324418
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == l {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105972
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105973
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105974
	d = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	g = w << 3
	n = *(*int32)(unsafe.Add(a, uint32(f+g)+16))
	if uint32(n+-5062) < 4294967261 {
		goto f
	}
	o = n + -5031
	if 24 < uint32(o) {
		i = d
		j = f
		k = g
		goto c
	}
	if int32(1)<<(uint(o)%32)&16908289 == 0 {
		i = d
		j = f
		k = g
		goto c
	}
f:
	h = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	i = h
	j = z
	k = y << 3
c:
	A = *(*int32)(unsafe.Add(a, uint32(j+k)+136))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	p = 1
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
}
func Fn6074(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, d, n, c, f, o, p, q, r, g, s, h, i int32
	var t, u, v, w, x, y, j, z, A int32
	e = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 417024144572417
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 416435734052865
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d == e {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c == n {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(f+o<<3)+16))
	if p&-2 != 5056 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97099
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(f+q<<3)+16))
	if r&-2 == 5056 {
		h = c
		goto d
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
	h = g
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97100
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn6044(m, l0, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97101
	u = Fn8460(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = u
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 48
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97102
	w = *(*int32)(unsafe.Add(a, _consts[93]))
	x = Fn8458(m, w)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = x
		goto e
	}
a:
	return 0
}
func Fn6442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, d, o, p, q, r, s int32
	var t, e, u, v, w, x, y, z, A int32
	_, _, _ = l, r, v
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74628
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74630
	k = *(*int32)(unsafe.Add(a, _consts[94]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74631
	d = Fn18072(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74633
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74634
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	r = Fn1723(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74635
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	t = *(*int32)(unsafe.Add(a, _consts[96]))
	e = Fn15667(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74637
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	v = Fn1723(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74638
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
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, d, o, p, q, r, s int32
	var t, e, u, v, w, x, y, z, A int32
	_, _, _ = l, r, v
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73371
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73373
	k = *(*int32)(unsafe.Add(a, _consts[97]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73374
	d = Fn18072(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73376
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73377
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	r = Fn1723(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73378
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73379
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	t = *(*int32)(unsafe.Add(a, _consts[96]))
	e = Fn15667(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	v = Fn1723(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73381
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
func Fn6452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, d, o, p, q, r, s int32
	var t, e, u, v, w, x, y, z, A int32
	_, _, _ = l, r, v
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73167
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73169
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73170
	d = Fn18072(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73172
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73173
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	r = Fn1723(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73174
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73175
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	t = *(*int32)(unsafe.Add(a, _consts[96]))
	e = Fn15667(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73176
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	v = Fn1723(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73177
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
func Fn6457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, d, o, p, q, r, s int32
	var t, e, u, v, w, x, y, z, A int32
	_, _, _ = l, r, v
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74175
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74177
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74178
	d = Fn18072(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74180
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74181
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	r = Fn1723(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74182
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74183
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	t = *(*int32)(unsafe.Add(a, _consts[96]))
	e = Fn15667(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74184
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	v = Fn1723(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74185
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
func Fn6555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, d, o, p, q, r, s int32
	var t, e, u, v, w, x, y, z, A int32
	_, _, _ = l, r, v
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74458
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74459
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74460
	k = *(*int32)(unsafe.Add(a, _consts[100]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74461
	d = Fn18072(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74463
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74464
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	r = Fn1723(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74465
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74466
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	t = *(*int32)(unsafe.Add(a, _consts[96]))
	e = Fn15667(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74467
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	v = Fn1723(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74468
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
func Fn6560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, d, o, p, q, r, s int32
	var t, e, u, v, w, x, y, z, A int32
	_, _, _ = l, r, v
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74505
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74507
	k = *(*int32)(unsafe.Add(a, _consts[101]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74508
	d = Fn18072(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74510
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74511
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	r = Fn1723(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74512
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74513
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	t = *(*int32)(unsafe.Add(a, _consts[96]))
	e = Fn15667(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74514
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	v = Fn1723(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74515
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
func Fn7448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, n, o, p, e, q, f, g, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 808046557134852
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	c = Fn22911(m, 82822952)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188139
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188141
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+192))
	e = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188142
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 807891938312192
		t = *(*int32)(unsafe.Add(a, _consts[1]))
		u = *(*int32)(unsafe.Add(a, _consts[2]))
		v = base.I32_div_s(c-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		y = *(*int32)(unsafe.Add(a, _consts[2]))
		z = base.I32_div_s(c-y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 48
		return c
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
func Fn7488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, o, p, q, f, r, e, s, t, u int32
	var g, v, i, w, x, h, y, z int32
	var A, B float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209059
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn7478(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209061
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+228))
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209063
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	A = *(*float64)(unsafe.Add(a, uint32(f)+40))
	if base.F64_ne(A, float64(2.2250738585072014e-308)) != 0 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209065
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+228))
	g = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209067
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(g)+40))
	if base.F64_ne(B, float64(2.2250738585072014e-308)) != 0 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209069
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == i {
		goto b
	}
	w = Fn6713(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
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
}
func Fn7724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, q, r, s, e, t, f, u, v, w int32
	var x int32
	var h, i, j, y, g, k float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204601
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	c = Fn7723(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204603
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+152))
	e = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204605
	if e == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(c)+16))
	i = *(*float64)(unsafe.Add(a, uint32(e)+8))
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204606
	y = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 82797704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204607
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = base.F64_mul(j, float64(0.5))
	if base.F64_gt(i, g) != 0 {
		goto c
	}
	k = j
d:
	Fn6731(m, f, k, base.F64_add(h, y), g, float64(0), h)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return f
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
c:
	k = base.F64_add(i, g)
	goto d
}
func Fn7916(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, c, y, z, A, B, e, C, f, D, E int32
	var g, F, d float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135116
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = float64(0)
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+116))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= l1 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135118
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135119
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135121
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if B&-2 == 750 {
		f = c
		goto d
	}
	e = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = e
d:
	F = *(*float64)(unsafe.Add(a, uint32(f)+8))
	d = F
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
	return float64(0)
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var d, j, b, k, l, e, n, o, p, q, c, r, s, t, u, f int32
	var v, w, g, h, x, y, z, A int32
	var B, i float64
	_, _ = o, y
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 580344570970114
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l0 == d {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 < l {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135123
	e = Fn1980(m, float64(0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = Fn3413(m, l0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q <= l1 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135125
	c = Fn3618(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135127
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if u&-2 == 750 {
		g = c
		goto c
	}
	f = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto c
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
c:
	B = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = base.F64_add(l2, B)
	h = Fn1980(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	y = Fn3621(m, l0, l1, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return i
	}
a:
	return float64(0)
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129702
	i = Fn3712(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129703
	p = Fn3712(m, l7)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l13
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l12
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l11
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l10
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l9
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129704
	v = Fn3712(m, l14)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, _consts[2]))
		A = base.I32_div_s(l0-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = v
		B = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn8318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, c, p, d, e, q, r, g, f, s int32
	var t, u, v, w, x, y, h, z, A int32
	_ = s
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80607
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80608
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
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 != 1448 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80610
	e = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = Fn4227(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80612
	f = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == g {
		goto b
	}
	s = Fn4229(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80614
	u = Fn8460(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return h
d:
	c = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80608
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = c
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80613
	w = *(*int32)(unsafe.Add(a, _consts[102]))
	x = Fn8458(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
	goto g
}
func Fn8471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, r, c, s, t int32
	var u, v, w, x, d, e, y, z, A, B int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 66882
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66883
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[103]))
	j = Fn15667(m, l1, i, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66884
	l = *(*int32)(unsafe.Add(a, _consts[104]))
	n = Fn15667(m, l1, l, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66885
	p = *(*int32)(unsafe.Add(a, _consts[104]))
	q = Fn15667(m, l1, p, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	e = 66886
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	y = Fn5754(m, d)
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66890
	v = *(*int32)(unsafe.Add(a, _consts[103]))
	w = Fn15667(m, l1, v, 1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = w
		e = 66891
		goto e
	}
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 66887
	c = Fn22911(m, 82573472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66888
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 66889
	Fn22925(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, f, e, j, k, l, c, n, o, p, d, q, r int32
	var s, t, u, v, w, x, y, z int32
	_, _ = r, u
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80393
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80394
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = Fn21022(m, l1, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80397
	if e == 0 {
		goto b
	}
	k = Fn20800(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80398
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80399
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80400
	p = *(*int32)(unsafe.Add(a, _consts[105]))
	d = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80402
	r = Fn1626(m, d, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80403
	t = *(*int32)(unsafe.Add(a, _consts[106]))
	u = Fn1572(m, d, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80404
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn1573(m, c)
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
func Fn9110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, d, p, q, e, f, g, r, s, h, i int32
	var t, u, v, w, x int32
	var j int64
	_ = q
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 281092724621317
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = Fn22911(m, 82898640)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65448
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, _consts[107]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = d | 1
	Fn9109(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65449
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	f = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	g = *(*int32)(unsafe.Add(a, _consts[110]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = g | 1
	Fn9064(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[111]))
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65450
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn8663(m, c, f, e, h, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn10228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, d, o, e, f, c, p, q, r, g int32
	var s, t, u, v, w, x, y, z, A int32
	_, _ = h, v
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65190
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65191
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
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if base.B2i32(uint32(n+-1439) < 12) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65192
	f = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = Fn22911(m, 82767336)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65193
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	q = Fn5510(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65195
	if f == g {
		goto b
	}
	v = Fn3413(m, f, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65196
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	x = Fn8460(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
d:
	d = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65191
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	e = d
	goto e
a:
	return 0
}
func Fn10249(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[113])) = 226
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 445246374674432
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82591704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn10379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, f, c, g, d, h, i, r, j, s, t, k, l, u int32
	var v, w, x, y, n, o, z int32
	var e float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == p {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163461
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163462
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn12457(m, h, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 163463
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	s = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if s&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163464
	k = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn7004(m, i, j, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163465
	e = float64(0)
	v = Fn13747(m, l, e, e, e, float64(10))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = v
	o = x
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return n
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
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	n = y
	o = f
	goto e
a:
	return 0
}
func Fn10382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, f, c, g, d, h, i, r, j, s, t, k, l, u int32
	var v, w, x, y, n, o, z int32
	var e float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == p {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163466
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163467
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn12457(m, h, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 163468
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	s = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if s&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163469
	k = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn7004(m, i, j, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 163470
	e = float64(0)
	v = Fn13747(m, l, e, e, float64(10), e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = v
	o = x
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = b + 32
	return n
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
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	n = y
	o = f
	goto e
a:
	return 0
}
func Fn10442(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, f, n, g, d, o, p, e, q, r, s int32
	var t, u, v, w, x, y, h, z, A int32
	_, _ = r, t
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169174
	if c == 0 {
		goto b
	}
	f = Fn2002(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169175
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169177
	e = Fn1572(m, d, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169178
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169179
	r = Fn1586(m, e, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169180
	t = Fn1572(m, e, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 169181
	v = Fn1573(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = v
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169183
	if c == 0 {
		goto b
	}
	x = Fn2002(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		h = x
		goto d
	}
a:
	return 0
}
func Fn10709(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, h, n, e, i, o, c, p, q, f, r, s int32
	var g, t, u, v, w, x, y, z int32
	_ = u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 679025739563011
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == j {
		goto b
	}
	h = Fn10710(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158100
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	i = Fn10710(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158101
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158103
	f = Fn1572(m, c, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158105
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[118]))
	g = Fn1572(m, f, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158107
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	u = Fn1572(m, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 158108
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
func Fn10763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, i, d, f, c, v, w, x, j, k, y, z, A int32
	var g, l, h, n, e, o, p, B, q, C, r, D, E int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i < 1 {
		h = l1
		n = i
		goto c
	}
	d = l1
	f = 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158051
	if d == 0 {
		goto b
	}
	c = Fn11789(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, _consts[119]))
	if w != x {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158052
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158053
	k = Fn11798(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158054
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	z = Fn11741(m, j, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		g = f
		goto f
	}
e:
	g = f + 1
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g < l {
		d = c
		f = g
		goto d
	}
	h = c
	n = l
c:
	if uint32(n) < 2147483649 {
		r = h
		goto g
	}
	e = h
	o = 0
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158056
	if e == 0 {
		goto b
	}
	p = Fn11791(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = o + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q < 0-C {
		e = p
		o = q
		goto h
	}
	r = p
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return r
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
func Fn10778(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, p, q, d, r, s int32
	var t, u, v, w, e, x, y, z, A, B, C, D int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106221
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82661232)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106222
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn25522(m, 82620832)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3810(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106223
	d = Fn22911(m, 82645600)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3393(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106225
	e = Fn22911(m, 82646704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[1]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = base.I32_div_s(l0-B, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, i, b, j, k, l, n, o, p, c, q, f, r, e, s, g int32
	var t, u, v, w, x, h, y, z int32
	d = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 75928
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == d {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 1458 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75929
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	q = *(*int32)(unsafe.Add(a, _consts[120]))
	f = Fn15667(m, l3, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75931
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	e = Fn21098(m, f, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 100 < e {
		goto d
	}
	if e == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75932
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 75933
	t = Fn8460(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = t
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return h
a:
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 75934
	v = *(*int32)(unsafe.Add(a, _consts[121]))
	w = Fn8458(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto e
}
func Fn11151(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, n, c, f, g, d, o, h, p, i, j, q, r int32
	var s, t, u int32
	e = 0
	k = m.G0
	b = k - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 691386655440900
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == e {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 691008698318849
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 12
	if c == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160977
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	d = Fn12457(m, f, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160978
	h = Fn11118(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160979
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn22911(m, 83110744)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160981
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if d == 0 {
		goto b
	}
	r = Fn12499(m, d, h, i, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 64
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
func Fn11164(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, n, c, f, g, d, o, h, p, i, j, q, r int32
	var s, t, u int32
	e = 0
	k = m.G0
	b = k - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 690295733747716
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == e {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 691008698318849
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 12
	if c == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160723
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	d = Fn12457(m, f, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160724
	h = Fn11118(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160725
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn22911(m, 83110744)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160727
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if d == 0 {
		goto b
	}
	r = Fn12499(m, d, h, i, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 64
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
func Fn11176(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, n, c, f, g, d, o, h, p, i, j, q, r int32
	var s, t, u int32
	e = 0
	k = m.G0
	b = k - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 703665966940164
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l0 == e {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 691008698318849
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 12
	if c == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163836
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	d = Fn12457(m, f, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163837
	h = Fn11118(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163838
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn22911(m, 83110744)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163840
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if d == 0 {
		goto b
	}
	r = Fn12499(m, d, h, i, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 64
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
func Fn11520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, p, q, e, r, s int32
	var f, t, u, v, w, x, y, z int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128305
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-6735) < 2 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128306
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
d:
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+184))
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, f, c, 100)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128309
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
e:
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-6021) < 8) != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128308
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
		f = l3
		goto d
	}
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		f = e
		goto d
	}
	goto c
	goto c
}
func Fn11523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, o, c, p, q, r, s, t, f int32
	var d, g, u, v, w, x, y, z, A int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128325
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-6735) < 2 {
		c = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128326
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		f = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 == 3960 {
		f = l3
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128328
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto d
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = base.I32_div_s(d-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128329
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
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
func Fn11526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, o, c, p, q, r, s, t, f int32
	var d, g, u, v, w, x, y, z, A int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128330
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-6735) < 2 {
		c = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128331
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		f = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 == 3960 {
		f = l3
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128332
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128333
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto d
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = base.I32_div_s(d-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128334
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
func Fn11899(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, p, q, f, r, c, s, t, u, e int32
	var v, w, x, y, g, h, z, A, B int32
	var i int64
	_, _ = j, x
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56384330661892
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d = Fn22911(m, 82591976)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13129
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+68))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13130
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13131
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13132
	u = *(*int32)(unsafe.Add(a, _consts[123]))
	e = Fn1572(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto b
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
b:
	x = Fn1572(m, e, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13135
	h = Fn1573(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13136
	Fn1605(m, d, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13137
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11900(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, p, q, f, r, c, s, t, u, e int32
	var v, w, x, y, g, h, z, A, B int32
	var i int64
	_, _ = j, x
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56470230007812
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d = Fn22911(m, 82591976)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13149
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+68))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13150
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13151
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13152
	u = *(*int32)(unsafe.Add(a, _consts[124]))
	e = Fn1572(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13154
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto b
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
b:
	x = Fn1572(m, e, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13155
	h = Fn1573(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13156
	Fn1605(m, d, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13157
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11920(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, p, q, f, r, c, s, t, u, e int32
	var v, w, x, y, g, h, z, A, B int32
	var i int64
	_, _ = j, x
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56427280334852
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d = Fn22911(m, 82591976)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13139
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+68))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13140
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13141
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13142
	u = *(*int32)(unsafe.Add(a, _consts[125]))
	e = Fn1572(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13144
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto b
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
b:
	x = Fn1572(m, e, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13145
	h = Fn1573(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13146
	Fn1605(m, d, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13147
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11939(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, b, n, f, c, o, p, q, r, s, t, g, h, d, u int32
	var k, v, w, x, y, z, i, j, A, B, C int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 692000835764226
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == e {
		goto b
	}
	c = Fn3478(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161120
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		g = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-1) < 2 {
		g = c
		goto c
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161122
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	d = Fn3478(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161123
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = 0
	if d == k {
		i = k
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967283 < uint32(x+-1559) {
		i = d
		goto d
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161124
	j = Fn22911(m, 83035776)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return j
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
func Fn11970(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, p, b, c, q, d, r, i, s, j, t, u, k, e, l, v int32
	var f, g, w, n, x, o, y, z int32
	_ = t
	h = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190829691928578
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = r + -1
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44432
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	t = Fn1822(m, d, j, c, i-c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44434
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == k {
		goto b
	}
	l = Fn1573(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44435
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	o = l
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return o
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44436
	g = Fn22911(m, 82575928)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44437
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn1587(m, g, n, c, i-c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		o = g
		goto d
	}
a:
	return 0
}
func Fn12229(m *base.Module) {
	a := m.M
	var h, i, b, j, c, k, l, d, n, o, e, p, q, f, r, s int32
	var t, u, v, w int32
	var g int64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25784
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn22911(m, 83047504)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1095216660480
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	l = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25786
	d = Fn22911(m, 83047504)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 1095216660735
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	o = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25788
	e = Fn22911(m, 83047504)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 1095216660480
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 255
	q = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25790
	f = Fn22911(m, 83047504)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1095216660735
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	s = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25792
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	u = Fn1707(m, t)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, _consts[131])) = u
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12390(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, h, f, q, r, c, s, i, j, g, d, t, e int32
	var u, v, w, k, x, y, z, l, A, B int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110591112904706
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	f = Fn12262(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25750
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25751
	c = Fn22911(m, 83047504)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25752
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if r+-256 < -128 {
		goto c
	}
	i = 0
d:
	j = 255
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	g = i & j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25753
	d = Fn12370(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		l = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25754
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+192))
	k = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25756
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if d == 0 {
		goto b
	}
	y = Fn12363(m, d, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = y
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return l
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
c:
	i = 255
	goto d
}
func Fn12510(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, p, b, q, r, j, c, k, d, f, s, e, t, u, v, w int32
	var l, x, y, n, g, o, z, h, A, B int32
	_ = y
	i = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177485228539905
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if r != 0 {
		h = i
		goto b
	}
	j = 0
	c = j
	k = b + 8
	d = j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 41242
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s <= d {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41325
	e = Fn12494(m, l0, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41327
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	l = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41324
	y = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if c < l {
		goto e
	}
	g = c
f:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if z == 0 {
		c = g
		k = n
		d = d + o
		goto d
	}
	h = g
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
a:
	return 0
e:
	g = l
	goto f
}
func Fn12625(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var p, q, b, g, d, r, e, s, h, t, i, c, f, u, v, w int32
	var j, k, l, x, y, z, n, A int32
	var B, o float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 832557935493121
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == p {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r != 0 {
		goto d
	}
	n = g
	o = float64(0)
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return o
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193846
	e = Fn3618(m, d, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193849
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	i = t << 3
	c = *(*int32)(unsafe.Add(a, uint32(h+i)+16))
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
		j = e
		k = h
		l = i
		goto f
	}
a:
	f = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	j = f
	k = w
	l = v << 3
f:
	x = *(*int32)(unsafe.Add(a, uint32(k+l)+100))
	B = m.T0[x].(func(*base.Module, int32, int32) float64)(m, j, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		n = z
		o = B
		goto e
	}
c:
	return float64(0)
}
func Fn12952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, f, c, i, j, k, l, n, o, e, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56665
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = Fn4163(m, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56667
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-2169) < 14 {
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
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn12999(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, c, l, n, o, g, p, d, q, r, e int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _ = h, t, v
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 81393
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f = Fn1568(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81395
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+68))
	g = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81396
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81397
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81398
	e = Fn1572(m, d, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81399
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81400
	t = Fn1586(m, e, 32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81401
	v = Fn1572(m, e, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 81402
	x = Fn1573(m, d)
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
func Fn13345(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, f, o, p, q, r, e, g, h, i, s int32
	var t, u, v, w, x int32
	var d float64
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 56650
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn22911(m, 82839264)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56651
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	o = Fn13344(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56652
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 243520350715905
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == q {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto c
	}
	i = base.I32_trunc_sat_f64_s(d)
d:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 48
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
c:
	if base.F64_gt(d, float64(0)) != 0 {
		goto e
	}
	g = -2147483648
f:
	if base.F64_ne(d, d) != 0 {
		goto g
	}
	h = g
h:
	i = h
	goto d
e:
	g = 2147483647
	goto f
g:
	h = 0
	goto h
}
func Fn13430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, h, r, s, t, i, u, v, j, d, w, k, e int32
	var l, x, f, y, g, n, z, c, A, B int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l0 == l1 {
		c = 1
		goto a
	}
	h = 0
	if l1 == h {
		c = h
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = s + t<<3
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(u+-2267) < 4294967294 {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 27470
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(v+-2267) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27471
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	e = l1
	l = j
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l != x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27472
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27473
	if g == n {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y == z {
		c = 1
		goto a
	}
f:
	c = 0
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27471
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if d == 0 {
		goto b
	}
	e = d
	l = k
	goto e
c:
	return 0
}
func Fn13464(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, d, o, p, q, e, f, r, s, t, g, h int32
	var u, v, w, x, j, y, z, i, A, B int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177850300760065
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41411
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	o = Fn1736(m, d, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41412
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == q {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	r = Fn1736(m, f, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41415
	t = 0
	g = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == t {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	u = Fn1736(m, h, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[133]))
	if u != 0 {
		goto f
	}
	j = w
g:
	i = j
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return i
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
d:
	z = *(*int32)(unsafe.Add(a, _consts[122]))
	i = z
	goto c
b:
	return 0
e:
	y = *(*int32)(unsafe.Add(a, _consts[132]))
	i = y
	goto c
f:
	j = x
	goto g
}
func Fn13620(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	_, _ = d, i
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162559
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162560
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162561
	i = Fn1586(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162562
	k = Fn1573(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162563
	if l6 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(l6)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+184))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l6, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
}
func Fn13661(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, f, d, p, e, q, g, h, i, r, s, t, c int32
	var u, v, w, x, y, z, A, j, B, C int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 78078210473989
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = Fn12484(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, _consts[134]))
	if e == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18180
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	h = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn22911(m, 83110744)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18182
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if d == 0 {
		goto c
	}
	s = Fn12500(m, d, g, h, i, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = s
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 48
	return j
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18183
	c = Fn22911(m, 83111000)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	j = c
	goto d
}
func Fn13740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, d, r, s, t, g, u, h, e, v, i, w int32
	var x, y, z int32
	var A, c, B, f, j, k, l float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162587
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	A = Fn13741(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162589
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	g = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162590
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162592
	c = *(*float64)(unsafe.Add(a, uint32(g)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	e = Fn12595(m, h, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162593
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	i = Fn22911(m, 83101624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == 0 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f = *(*float64)(unsafe.Add(a, uint32(e)+16))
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
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	l = f
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162595
	Fn13485(m, i, base.F64_add(A, B), l)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return i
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
d:
	l = k
	goto e
c:
	if base.F64_ge(c, f) != 0 {
		goto f
	}
	j = f
g:
	k = j
	goto d
f:
	j = c
	goto g
}
func Fn13876(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var o, p, b, i, f, q, g, d, c, r, e, s, t, u, v, j int32
	var w, k, l, x, y, z, h, A, B, n int32
	_, _ = o, y
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if base.F64_eq(l1, float64(0)) != 0 {
		n = i
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 92382
	f = Fn12193(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92383
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = g
	c = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92384
	e = Fn3618(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-4655) {
		k = e
		goto f
	}
	j = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
f:
	l = Fn13563(m, k, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	y = Fn3621(m, d, c, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92383
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		d = h
		c = c + 1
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
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = B
	goto c
}
func Fn14246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, e, f, o, p, d, c, q, r, s, t, g, u int32
	var h, v, i, w, x, y, z, A, j, B, C int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100923
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	if f&e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = f | 1
	Fn14245(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100925
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == p {
		goto b
	}
	c = Fn3383(m, d, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100926
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 738 {
		h = c
		goto e
	}
	g = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	h = g
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100927
	i = Fn12223(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100928
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	x = Fn12305(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return j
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100929
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	z = Fn12281(m, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
	goto f
}
func Fn14356(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, f, g, r, h, i, j, k, l, n, e, s, t int32
	var u, v, w int32
	var x, c, y, d float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100333
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[137]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = g | 1
	Fn14331(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100334
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100335
	x = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	c = base.F64_ceil(x)
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto d
	}
	j = base.I32_trunc_sat_f64_s(c)
e:
	y = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	d = base.F64_ceil(y)
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto f
	}
	n = base.I32_trunc_sat_f64_s(d)
g:
	e = Fn24986(m, j, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100337
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = Fn24757(m, e)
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
	if base.F64_gt(c, float64(0)) != 0 {
		goto h
	}
	h = -2147483648
i:
	if base.F64_ne(c, c) != 0 {
		goto j
	}
	i = h
k:
	j = i
	goto e
h:
	h = 2147483647
	goto i
j:
	i = 0
	goto k
f:
	if base.F64_gt(d, float64(0)) != 0 {
		goto l
	}
	k = -2147483648
m:
	if base.F64_ne(d, d) != 0 {
		goto n
	}
	l = k
o:
	n = l
	goto g
l:
	k = 2147483647
	goto m
n:
	l = 0
	goto o
}
func Fn14610(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, c, k, g, l, n, o, p, q, e, r, s, t int32
	var u, d, v, w, x, y, z, A, f, B, C, D, E, F, G, H int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42072
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn4163(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42073
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	if c == g {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-1517) < 2 {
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
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42074
	d = Fn4163(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42076
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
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
	B = Fn14612(m, f)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[1]))
		F = *(*int32)(unsafe.Add(a, _consts[2]))
		G = base.I32_div_s(l0-F, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
		H = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14658(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, o, b, p, e, k, f, g, h, l, q, r, s, t, n, i int32
	var d, u, v, w, x, y, z, c, A, B int32
	j = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 440938522476545
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == j {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k+-1 < 0 {
		c = j
		goto a
	}
	f = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102666
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	h = f + -1
	l = Fn3618(m, g, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if l == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-6249) {
		goto f
	}
e:
	n = 0
	if n < h {
		f = h
		goto d
	}
	c = n
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102668
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto c
	}
	d = Fn3618(m, i, f+-1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102669
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto g
	}
	c = 0
	goto a
b:
	return 0
g:
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-6249) {
		c = d
		goto a
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = y
	goto a
}
func Fn14762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, v, b, j, c, f, g, d, w, k, e, l, n, o, p, h int32
	var i, x, q, r, y, s, z, t, A int32
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l3 < l2 {
		t = j
		goto d
	}
	c = l2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124734
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if f == 0 {
		goto a
	}
	d = Fn14767(m, f, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124736
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if g == k {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if e != 0 {
		goto f
	}
	l = 43
g:
	if d == l {
		goto b
	}
	if e != 0 {
		goto h
	}
	n = 43
i:
	if d == n {
		goto b
	}
	if e != 0 {
		goto j
	}
	o = 61
k:
	if d == o {
		goto b
	}
	if e != 0 {
		goto l
	}
	p = 43
m:
	if d == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124737
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if h == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124739
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if i == q {
		goto a
	}
	if x&255 != 0 {
		goto n
	}
	r = 124
o:
	Fn14719(m, i, l1, c, r)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
b:
	s = c + 1
	if s <= l3 {
		c = s
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = z
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
a:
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
	l = 9578
	goto g
h:
	n = 9575
	goto i
j:
	o = 9552
	goto k
l:
	p = 9572
	goto m
n:
	r = 9474
	goto o
}
func Fn15284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, n, b, o, p, q, r, s, t, c, u, f, v, g, w, h int32
	var i, x, y, d, j, z, A, B, C, k, D, E, F, G, H, l int32
	var I, J int32
	e = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80087
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 == e {
		c = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 == 1470 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80088
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80089
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	u = *(*int32)(unsafe.Add(a, _consts[138]))
	f = Fn15667(m, l3, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80090
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn21101(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80092
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == i {
		goto c
	}
	x = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if h < 1 {
		k = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 99411
	z = *(*int32)(unsafe.Add(a, uint32(c)+76))
	A = Fn1618(m, h, z)
	a = m.M
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = A
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	k = C
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = d + 16
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80093
	D = Fn8460(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = D
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return l
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80094
	F = *(*int32)(unsafe.Add(a, _consts[139]))
	G = Fn8458(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = G
	goto f
}
func Fn16054(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, d, e, p, q, r, f, s, g, h, i, t int32
	var j, u, k, v, w, x, y int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 527812825972739
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122893
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	e = Fn17649(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 122894
	q = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122895
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if f == s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122897
	h = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	i = Fn9364(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122899
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == 0 {
		goto a
	}
	j = Fn18232(m, g, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122901
	if e == k {
		goto a
	}
	v = Fn17680(m, e, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return v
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
}
func Fn16097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	a := m.M
	var C, D, b, E, F, G, d, H, e, I, J, K, f, L, N, g int32
	var O, P, Q, R, S int32
	var h, i, c, j, k, l, n, o, p, q, r, s, t, u, v, w float64
	var x, y, z, A, B float64
	_, _ = C, P
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	if 2 < l2 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181202
	F = Fn16098(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181203
	d = Fn13572(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181204
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn13572(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181206
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	i = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	c = float64(0.5)
	j = base.F64_mul(base.F64_add(h, i), c)
	k = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	l = base.F64_mul(base.F64_add(i, k), c)
	n = base.F64_mul(base.F64_add(j, l), c)
	o = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	p = base.F64_mul(base.F64_add(k, o), c)
	q = base.F64_mul(base.F64_add(l, p), c)
	r = base.F64_mul(base.F64_add(n, q), c)
	s = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	u = base.F64_mul(base.F64_add(s, t), c)
	v = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	w = base.F64_mul(base.F64_add(t, v), c)
	x = base.F64_mul(base.F64_add(u, w), c)
	y = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	z = base.F64_mul(base.F64_add(v, y), c)
	A = base.F64_mul(base.F64_add(w, z), c)
	B = base.F64_mul(base.F64_add(x, A), c)
	if d == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = B
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = u
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = s
d:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == J {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = o
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = y
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = p
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = z
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = q
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = B
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181207
	f = l2 + 1
	Fn16097(m, l0, d, f, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181208
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn16097(m, l0, e, f, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return
c:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181209
	g = Fn16099(m, l1, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181211
	if l4 == 0 {
		goto c
	}
	P = Fn3413(m, l4, g)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto f
	}
a:
	return
}
func Fn16108(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var F, G, b, H, g, I, J, K, h, L, N, d, O, e, P, Q int32
	var R, i, S, T, j, U, V, f, W, X int32
	var k, l, c, n, o, p, q, r, s, t, u, v, w, x, y, z float64
	var A, B, C, D, E float64
	_ = F
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181266
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	g = Fn16099(m, l1, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181267
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	J = Fn16109(m, l0, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		f = 0
		goto b
	}
	h = 1
	if l3 == 0 {
		f = h
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181268
	L = Fn16098(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181269
	d = Fn13572(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181270
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn13572(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181272
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	l = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	c = float64(0.5)
	n = base.F64_mul(base.F64_add(k, l), c)
	o = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	p = base.F64_mul(base.F64_add(l, o), c)
	q = base.F64_mul(base.F64_add(n, p), c)
	r = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	s = base.F64_mul(base.F64_add(o, r), c)
	t = base.F64_mul(base.F64_add(p, s), c)
	u = base.F64_mul(base.F64_add(q, t), c)
	v = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	x = base.F64_mul(base.F64_add(v, w), c)
	y = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	z = base.F64_mul(base.F64_add(w, y), c)
	A = base.F64_mul(base.F64_add(x, z), c)
	B = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	C = base.F64_mul(base.F64_add(y, B), c)
	D = base.F64_mul(base.F64_add(z, C), c)
	E = base.F64_mul(base.F64_add(A, D), c)
	if d == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = u
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = E
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = q
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = A
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = v
d:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == Q {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = B
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = s
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = C
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = D
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = E
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181273
	i = l3 + -1
	S = Fn16108(m, l0, d, l2, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181274
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	U = Fn16108(m, l0, e, l2, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		f = j
		goto b
	}
f:
	f = 1
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return f
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181714
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181716
	d = Fn22911(m, 82673568)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181717
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn4057(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181718
	e = Fn22911(m, 82673568)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181719
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn4057(m, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, _consts[2]))
		A = base.I32_div_s(l0-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16483(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, d, p, q, e, f, r, g, h, s int32
	var t, u, v, w, x, y, z, A int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 644863569690628
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	c = Fn16468(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150145
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150146
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= 0 {
		goto b
	}
	d = (c + 15) & -4
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150147
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	r = 0
	g = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150149
	if e == r {
		goto c
	}
	h = Fn18009(m, e, g, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150150
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= 0 {
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d))) = h
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
a:
	return 0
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
func Fn16747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _ = k, s, u, x
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62057
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62058
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62059
	j = *(*int32)(unsafe.Add(a, _consts[143]))
	k = Fn1723(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62060
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62061
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[144]))
	d = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62062
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = Fn1708(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62063
	r = *(*int32)(unsafe.Add(a, _consts[145]))
	s = Fn1723(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62064
	u = Fn1723(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62065
	w = *(*int32)(unsafe.Add(a, _consts[146]))
	x = Fn1723(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62066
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
}
func Fn16800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _ = k, s, u, x
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62099
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62100
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62101
	j = *(*int32)(unsafe.Add(a, _consts[147]))
	k = Fn1723(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62102
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62103
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[120]))
	d = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62104
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = Fn5745(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62105
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	s = Fn1723(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62106
	u = Fn1723(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62107
	w = *(*int32)(unsafe.Add(a, _consts[149]))
	x = Fn1723(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62108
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
func Fn17168(m *base.Module, l0 int32) {
	a := m.M
	var h, l, b, n, c, o, p, q, r, i, d, s, t, e, f, u int32
	var j, v, g, w, x, y int32
	var z, A, k float64
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 640435458408450
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+132))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149114
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = Fn17169(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	z = Fn15477(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149118
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn17030(m, e, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149120
	if f == j {
		goto b
	}
	A = Fn15477(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = base.F64_sub(z, A)
	if base.F64_gt(k, float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149122
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	Fn17118(m, g, k)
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
func Fn17290(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var h, i, b, j, d, c, k, l, n, f, o, p, q, r, e, s int32
	var t, u, v int32
	var g, w int64
	h = 0
	g = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if base.F64_lt(l1, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142486
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142487
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	c = Fn22911(m, 83262824)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142489
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if d == 0 {
		goto b
	}
	l = Fn15495(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	f = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 48
	return c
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142491
	e = Fn22911(m, 82573472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142492
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142493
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
func Fn17706(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, c, p, q, r, s, t int32
	var u, v, w, x, y, e, z, A, B, C, d, D int32
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188059438022657
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 188523294490624
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	j = *(*int32)(unsafe.Add(a, _consts[151]))
	k = Fn17684(m, l0, i, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43787
	o = *(*int32)(unsafe.Add(a, _consts[153]))
	c = Fn17676(m, l0, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = *(*int32)(unsafe.Add(a, _consts[154]))
	r = Fn1736(m, q, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43789
	t = *(*int32)(unsafe.Add(a, _consts[155]))
	u = Fn1736(m, t, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43790
	w = *(*int32)(unsafe.Add(a, _consts[156]))
	x = Fn1736(m, w, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	e = 89443748
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	d = z
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 48
	return d
a:
	return 0
c:
	C = *(*int32)(unsafe.Add(a, _consts[152]))
	d = C
	goto b
d:
	B = *(*int32)(unsafe.Add(a, _consts[157]))
	d = B
	goto b
e:
	A = *(*int32)(unsafe.Add(a, _consts[152]))
	d = A
	goto b
f:
	e = 89443752
	goto g
}
func Fn17832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, i, j, b, k, l, n, c, d, o, p, e, q, r, s, t int32
	var u, v, w, x, y int32
	var f, g float64
	h = l5
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186058
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if l&1 != 0 {
		goto b
	}
	Fn12095(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186059
	c = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = float64(0)
	g = float64(3)
	d = Fn17821(m, f, g, f, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186060
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn17501(m, l0, l2, l3, c, d, l6, l4, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186061
	e = Fn17489(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186062
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 != 0 {
		goto c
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186063
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = Fn17526(m, l1, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
}
func Fn17846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, c, o, p, d, q, r, e, s int32
	var t int32
	var f, u float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156420
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	f = Fn17847(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156421
	k = Fn17844(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[160]))
	if k == n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156422
	c = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156423
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156424
	if l0 == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156425
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(f, base.F64_convert_i32_s(p))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(u, float64(0))
	e = c
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return e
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156426
	d = Fn22911(m, 83102656)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156427
	if l0 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156428
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(f, base.F64_convert_i32_s(r))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = float64(0)
	e = d
	goto d
}
func Fn17853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, j, k, b, l, n, o, d, e, p, q, f, r, c, s, t int32
	var u, v, w, x, y, z, A, B int32
	var g, h float64
	i = l4
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186100
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if n&1 != 0 {
		goto b
	}
	Fn12095(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186101
	d = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = float64(0)
	h = float64(3)
	e = Fn17821(m, g, h, g, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn17501(m, l0, l1, l2, d, e, l5, l3, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186103
	f = Fn17489(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186104
	c = Fn22911(m, 83311776)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186105
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4625478292286210048
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4622945017495814144
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4616189618054758400
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[1]))
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		w = base.I32_div_s(c-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, _consts[2]))
		A = base.I32_div_s(l0-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, j, k, b, l, n, o, d, e, p, q, f, r, c, s, t int32
	var u, v, w, x, y, z, A, B int32
	var g, h float64
	i = l4
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186142
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if n&1 != 0 {
		goto b
	}
	Fn12095(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186143
	d = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = float64(0)
	h = float64(3)
	e = Fn17821(m, g, h, g, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186144
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn17501(m, l0, l1, l2, d, e, l5, l3, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186145
	f = Fn17489(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186146
	c = Fn22911(m, 83317192)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186147
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4622945017495814144
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4616189618054758400
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[1]))
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		w = base.I32_div_s(c-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, _consts[2]))
		A = base.I32_div_s(l0-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, j, k, b, l, n, o, d, e, p, q, f, r, c, s, t int32
	var u, v, w, x, y, z, A, B int32
	var g, h float64
	i = l4
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186184
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if n&1 != 0 {
		goto b
	}
	Fn12095(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186185
	d = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = float64(0)
	h = float64(3)
	e = Fn17821(m, g, h, g, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186186
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn17501(m, l0, l1, l2, d, e, l5, l3, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186187
	f = Fn17489(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186188
	c = Fn22911(m, 83317992)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186189
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4611686018427387904
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4622945017495814144
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4616189618054758400
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[1]))
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		w = base.I32_div_s(c-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, _consts[2]))
		A = base.I32_div_s(l0-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18255(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = b
	*(*int32)(unsafe.Add(a, _consts[162])) = b
	*(*int32)(unsafe.Add(a, _consts[163])) = b
	*(*int32)(unsafe.Add(a, _consts[164])) = b
	*(*int32)(unsafe.Add(a, _consts[165])) = b
	*(*int32)(unsafe.Add(a, _consts[166])) = b
	*(*int32)(unsafe.Add(a, _consts[142])) = b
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
	*(*int32)(unsafe.Add(a, _consts[185])) = b
	*(*int32)(unsafe.Add(a, _consts[186])) = b
	*(*int32)(unsafe.Add(a, _consts[187])) = b
	*(*int32)(unsafe.Add(a, _consts[188])) = b
	*(*int32)(unsafe.Add(a, _consts[189])) = b
	*(*int32)(unsafe.Add(a, _consts[190])) = b
	Fn25600(m, 83303488, 31)
	a = m.M
	return
}
func Fn18361(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 732820204945412
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170624
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170625
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170626
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170627
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170628
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170630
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170631
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170632
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170633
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
func Fn18362(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 732867449585668
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170635
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170636
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170638
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170639
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170641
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170642
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170643
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170644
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
func Fn18363(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 732914694225924
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170646
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170647
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170648
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170650
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170652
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170653
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170654
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170655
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
func Fn18364(m *base.Module, l0 int32) float64 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 732961938866180
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170657
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170658
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170659
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170660
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170661
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170663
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
	return float64(0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170664
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170665
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170666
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
func Fn18365(m *base.Module, l0 int32, l1 float64) float64 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 733009183506436
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170668
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170669
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170670
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170672
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170674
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
	return float64(0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170675
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170676
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170677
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
func Fn18366(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 733056428146692
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170679
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170680
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170681
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170683
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170685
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170686
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170687
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170688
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
func Fn18367(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 733103672786948
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170690
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170691
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170692
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170694
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170696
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170697
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170698
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170699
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
func Fn18368(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 733150917427204
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170701
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170702
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170703
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170704
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170705
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170707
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170708
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170709
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170710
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
func Fn18369(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 733198162067460
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82591976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170712
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn1944(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170713
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170714
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170715
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170716
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170718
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170719
	i = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170720
	Fn1605(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 170721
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
func Fn18441(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, r, s, h, d, t, i, u, v, w, x, f int32
	var j, k, l, g, n, y, z int32
	var A, c float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141901
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	e = Fn18442(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141903
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == s {
		goto b
	}
	d = Fn17681(m, e, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141905
	if d == i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+132))
	A = m.T0[w].(func(*base.Module, int32) float64)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141906
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = base.F64_ceil(A)
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto c
	}
	g = base.I32_trunc_sat_f64_s(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141907
	if g < j {
		goto e
	}
	n = g
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return n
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
	if base.F64_gt(c, float64(0)) != 0 {
		goto g
	}
	k = -2147483648
h:
	if base.F64_ne(c, c) != 0 {
		goto i
	}
	l = k
j:
	g = l
	goto d
g:
	k = 2147483647
	goto h
i:
	l = 0
	goto j
e:
	n = j
	goto f
}
func Fn18701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, d, o, e, p, f, q, g, h, r, s, t int32
	var c, u, i, v, w, x, y, z, A int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189628
	d = Fn12395(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189630
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn12321(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189631
	if l1 == 0 {
		goto b
	}
	g = e
	h = 189632
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+192))
	c = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189637
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+120))
	m.T0[x].(func(*base.Module, int32, int32))(m, c, i)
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189633
	f = Fn12396(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189634
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto b
	}
	g = f
	h = 189635
	goto d
a:
	return
}
func Fn18976(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, d, p, q, g, r, s, t, h, u, e, f int32
	var i, j, v, k, w, x, y, z int32
	_ = q
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 740967757905923
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172521
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 740959167971328
	r = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if r&1 != 0 {
		h = g
		goto c
	}
	Fn18312(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = t
c:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172522
	e = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172524
	i = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == 0 {
		goto b
	}
	j = Fn18001(m, e, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172526
	if d == k {
		goto b
	}
	w = Fn17680(m, d, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn18994(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, d, p, q, g, r, s, t, h, u, e, f int32
	var i, j, v, k, w, x, y, z int32
	_ = q
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 740113059414019
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172322
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 740104469479424
	r = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if r&1 != 0 {
		h = g
		goto c
	}
	Fn18312(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = t
c:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172323
	e = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172325
	i = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == 0 {
		goto b
	}
	j = Fn18001(m, e, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172327
	if d == k {
		goto b
	}
	w = Fn17680(m, d, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn19032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, d, c, n, o, p, q, g, r, h, s, i, t int32
	var u, v, e, w, x, y, z, A int32
	var j int64
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 173830
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83270200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173831
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173832
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+184))
	g = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173833
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn13616(m, l0, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173834
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173835
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83282248)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173838
	if d == 0 {
		goto b
	}
	Fn16971(m, d, l1, c, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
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
func Fn19039(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, d, p, q, g, r, s, t, h, u, e, f int32
	var i, j, v, k, w, x, y, z int32
	_ = q
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 739211116281859
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172112
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 739202526347264
	r = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if r&1 != 0 {
		h = g
		goto c
	}
	Fn18312(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = t
c:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172113
	e = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172115
	i = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == 0 {
		goto b
	}
	j = Fn18001(m, e, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172117
	if d == k {
		goto b
	}
	w = Fn17680(m, d, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn19072(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, o, b, p, d, e, q, i, j, r, f, s, t, k, c, u int32
	var g, l, v, w, x, y, z, n, A, B int32
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 725351256817666
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168886
	e = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = 0
	i = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if e == q {
		goto a
	}
	j = Fn12308(m, e, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if j != 0 {
		n = j
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn19064(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168889
	t = 0
	k = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if f == t {
		goto a
	}
	c = Fn17681(m, f, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168890
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168892
	l = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = y
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return n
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
func Fn19248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, b, j, c, k, l, n, o, f, p, q, r, g, h, s int32
	var t, u, v, w, x, d, y, z, A, B int32
	var C int64
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127060
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127061
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127062
	k = Fn13427(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127063
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, _consts[196]))
	if n == o {
		goto d
	}
	f = 1
e:
	h = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127065
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	C = Fn19240(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127066
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = Fn25074(m, C, h, base.F64_convert_i32_s(t))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127067
	d = Fn22911(m, 82587408)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127068
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	z = *(*int32)(unsafe.Add(a, _consts[197]))
	Fn1605(m, d, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127069
	Fn22925(m, d)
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
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127064
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, _consts[196]))
	if q == r {
		goto g
	}
	g = p
h:
	h = g
	goto f
a:
	return
d:
	f = 3
	goto e
g:
	g = 2
	goto h
}
func Fn19355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, k, c, l, g, n, o, p, q, r, e, s, t int32
	var u, v, d, w, x, y, z, A, B, f, C, D, E, F, G int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12011
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	Fn1610(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12012
	c = Fn4163(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12013
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	if c == g {
		e = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-1) < 2 {
		e = c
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
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12014
	d = Fn4163(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12015
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-1405) {
		f = d
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
c:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = base.I32_div_s(l0-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return
a:
	return
}
func Fn19490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, c, q, d, e, f, r, s, g, t int32
	var u, v, w, x, y, h, z, A int32
	var i int64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 54305566490628
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l0 == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12645
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+128))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12646
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12647
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12649
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto a
	}
	r = Fn1714(m, d, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12650
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+132))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		h = 1
		goto d
	}
c:
	h = 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return h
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
func Fn19691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, e, q, r int32
	var s, t, u, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 11567
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83363120)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11568
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11569
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = Fn19197(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11570
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn19363(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 11571
	Fn19379(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11572
	n = *(*int32)(unsafe.Add(a, _consts[198]))
	Fn19382(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11573
	Fn19379(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11574
	e = Fn19376(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11575
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+192))
	m.T0[t].(func(*base.Module, int32, int32))(m, l1, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn19963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, p, c, q, r, s, t, e, u, f int32
	var g, v, w, x, y, h, z, A, B, C, i, D, E int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13850
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l4 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13851
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	c = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l4, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13854
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-1777) {
		f = c
		goto c
	}
	e = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = e
c:
	g = Fn19924(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13855
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13856
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+184))
	h = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l2, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13857
	A = *(*int32)(unsafe.Add(a, _consts[87]))
	B = Fn19912(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = B
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return i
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
func Fn20141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, j, b, k, l, n, o, p, c, q, r, s, t, f, u, g int32
	var d, v, w, x, y, h, i, z, A, B, C, D int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14482
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l4 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14483
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	c = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l4, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14486
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-1777) {
		g = c
		goto c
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
c:
	d = Fn19924(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14487
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	w = int32(*(*uint8)(unsafe.Add(a, _consts[199])))
	if w&1 != 0 {
		goto d
	}
	Fn4157(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14489
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == y {
		goto b
	}
	i = Fn2186(m, d, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14490
	A = Fn19912(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn20270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, c, p, q, r, s, f, t, g int32
	var d, u, v, w, x, y, e, z, A, B int32
	_ = x
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14779
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l4 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14780
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	c = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l4, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14783
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-1777) {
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
	d = Fn19924(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14785
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	v = Fn1709(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14786
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15358
	e = Fn22911(m, 83387520)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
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
func Fn20298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, j, b, k, l, n, o, p, c, q, r, s, t, f, u, g int32
	var d, v, w, x, y, h, i, z, A, B, C, D int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14836
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l4 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14837
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	c = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l4, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14840
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-1777) {
		g = c
		goto c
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
c:
	d = Fn19924(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14841
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	w = int32(*(*uint8)(unsafe.Add(a, _consts[199])))
	if w&1 != 0 {
		goto d
	}
	Fn4157(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14843
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == y {
		goto b
	}
	i = Fn2188(m, d, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14844
	A = Fn19912(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn20416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, d, g, l, e, n, c, o, p, q, f, r, s int32
	var t, h, u, v, w, x, y int32
	_ = s
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 76265734275075
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == i {
		goto b
	}
	g = Fn19477(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17758
	e = Fn22911(m, 83355544)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17759
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17760
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17761
	q = *(*int32)(unsafe.Add(a, _consts[201]))
	f = Fn1572(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17763
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	s = Fn1572(m, f, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17765
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn19355(m, e, h, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17766
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return g
a:
	return 0
}
func Fn20607(m *base.Module, l0 float64, l1 float64) int32 {
	a := m.M
	var i, u, b, v, e, w, x, j, y, k, f, c, g, z, A, B int32
	var l, C, D int32
	var n, h, d, o, p, q float64
	var r, s, t int64
	_ = A
	i = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103221
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	e = Fn22911(m, 82646704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103222
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn3419(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103224
	j = 1
	n = base.F64_div(l1, float64(6))
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	h = base.F64_floor(n)
	if base.F64_ge(base.F64_sub(n, h), float64(0.5)) != 0 {
		goto b
	}
	d = h
c:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	t = base.I64_trunc_sat_f64_s(d)
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	k = base.I32_wrap_i64(t)
	if k < j {
		goto f
	}
	f = k
g:
	if f < 0 {
		goto h
	}
	c = i
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103225
	g = Fn22911(m, 83102656)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c&1 != 0 {
		goto j
	}
	o = float64(-1.5)
k:
	if f != c {
		goto l
	}
	p = float64(0)
m:
	if c != 0 {
		goto n
	}
	q = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_div(base.F64_mul(l1, base.F64_convert_i32_s(c)), base.F64_convert_i32_s(f))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(l0, q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103228
	if e == 0 {
		goto p
	}
	A = Fn3413(m, e, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = c + 1
	if l <= f {
		c = l
		goto i
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return e
a:
	return 0
p:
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
	if base.F64_gt(d, float64(0)) != 0 {
		goto q
	}
	r = int64(-9223372036854775807 - 1)
r:
	if base.F64_ne(d, d) != 0 {
		goto s
	}
	s = r
t:
	t = s
	goto e
b:
	d = base.F64_add(h, float64(1))
	goto c
q:
	r = 9223372036854775807
	goto r
s:
	s = 0
	goto t
f:
	f = j
	goto g
j:
	o = float64(1.5)
	goto k
l:
	p = o
	goto m
n:
	q = p
	goto o
}
func Fn20663(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, e, k, l, n, c, o, p, q, r, s int32
	var t, u, f, v, w, x, y, z, A, B, C, D int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77460
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d = Fn22911(m, 83202440)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77461
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 83201928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77462
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = Fn15629(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	f = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77464
	v = Fn20664(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77465
	Fn15239(m, e, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn15628(m, d, e)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn20996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, q, r, s, e, d, t int32
	var u, f, v, w, x, y, z, c, A, B int32
	_ = w
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 88881
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88882
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[202]))
	k = Fn1952(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88883
	n = *(*int32)(unsafe.Add(a, _consts[203]))
	o = Fn1952(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88884
	q = *(*int32)(unsafe.Add(a, _consts[204]))
	r = Fn1952(m, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = l1
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88885
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88887
	f = Fn1572(m, d, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88889
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	w = Fn1572(m, f, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 88890
	y = Fn1573(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return c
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
a:
	return 0
}
func Fn21051(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, b, k, l, c, n, o, p, q, f, g, r, d, s, t int32
	var u, v, w, x, y, z, A, h, i, B, C int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105149
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105150
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[205]))
	c = Fn15667(m, l0, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[206]))
	p = Fn2174(m, c, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105153
	if p != 0 {
		goto c
	}
	f = 89447116
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	r = *(*int32)(unsafe.Add(a, _consts[207]))
	d = Fn15668(m, l0, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105154
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	t = *(*int32)(unsafe.Add(a, _consts[208]))
	u = Fn1714(m, t, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[209]))
	i = w
f:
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
a:
	return 0
c:
	f = 89447196
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105155
	x = *(*int32)(unsafe.Add(a, _consts[210]))
	y = Fn1714(m, x, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[211]))
	if y != 0 {
		goto g
	}
	h = g
h:
	i = h
	goto f
g:
	h = A
	goto h
}
func Fn21075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, c, n, o, p, q, r, s int32
	var t, u, v, w, d, x, y int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10654
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		c = e
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if 4294967293 < uint32(j+-1515) {
		c = l1
		goto c
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10655
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = Fn21074(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10656
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10657
	p = Fn21074(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	d = -1
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = Fn21074(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10659
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10660
	t = Fn21074(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	d = 1
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = v - w
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10661
	if c == 0 {
		goto b
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10661
	goto f
}
func Fn21348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, f, j, k, l, e, n, o, p, q, c, r, s int32
	var t, u, v, w, x, d, y, z, A, B int32
	_, _ = g, z
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, _consts[212]))
	if f == j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[213]))
	if f != k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32171
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto e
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32168
	c = Fn22911(m, 82646704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	x = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	d = c
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32165
	e = Fn22911(m, 82587408)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = *(*int32)(unsafe.Add(a, _consts[214]))
	Fn1605(m, e, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32167
	Fn22925(m, e)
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
e:
	z = Fn3413(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
}
func Fn21420(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, c, l, g, n, h, o, p, q, r, d, s, e int32
	var t, u, f, v, w, x int32
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93403
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83459992)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93404
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn21419(m, c, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93405
	Fn21418(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93407
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	Fn21622(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93409
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 94453
	if f == t {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = w
	m.G0 = b + 48
	return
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
func Fn21517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, h, r, b, s, d, i, e, j, k, l, c, t, n, o, u int32
	var v, p, w, x, y, z, g, f, A, B, C, D int32
	q = l1
	h = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 242648472354818
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e <= j {
		g = d
		f = i
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56498
	k = j << 1
	if e < k {
		goto d
	}
	l = e
e:
	c = Fn22907(m, 82491528, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56499
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1608(m, n, o, c, o, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	p = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56500
	if c == p {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = c
	f = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56501
	if f < 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(A <= f) {
		*(*uint8)(unsafe.Add(a, uint32(g+f)+12)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return l0
	}
f:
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
d:
	l = k
	goto e
a:
	return 0
}
func Fn21979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, c, k, d, l, n, o, p, e, q, r, s int32
	var t, f, u, v, w, x int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206045
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == g {
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206046
	c = Fn22239(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206047
	if c == 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206048
	if c == 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206050
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	u = Fn22291(m, f, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return u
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
b:
	return 0
}
func Fn22000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, c, k, l, n, o, p, q, d, r, f int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 200946
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, _consts[215]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[215])) = e | 1
	Fn21998(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200947
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200948
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn22741(m, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200949
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200950
	l = *(*int32)(unsafe.Add(a, _consts[87]))
	n = Fn1714(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200951
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83511080)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200952
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = *(*int32)(unsafe.Add(a, _consts[216]))
	Fn22742(m, d, s, f, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200953
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, d)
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
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, b, i, j, k, l, n, o, d, c, p, q, r, s int32
	var t, e, u, v, w, x, y int32
	var z float32
	_, _ = g, v
	f = l2
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 201049
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[217]))
	k = Fn22003(m, j, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201050
	n = *(*int32)(unsafe.Add(a, _consts[218]))
	z = Fn22017(m, n, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201051
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201052
	d = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 83478032)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 201054
	e = Fn22911(m, 82586896)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201055
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*float32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201057
	if d == 0 {
		goto b
	}
	v = Fn3462(m, d, c, e)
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
func Fn22036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, b, i, j, k, l, n, o, p, d, c, q, r, s int32
	var t, u, e, v, w, x, y, z, A int32
	_, _ = g, x
	f = l2
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 201058
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[217]))
	k = Fn22003(m, j, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201059
	n = *(*int32)(unsafe.Add(a, _consts[219]))
	o = Fn22003(m, n, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201060
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201061
	d = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 83478032)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 201063
	e = Fn22911(m, 82583376)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201064
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	w = o & 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201066
	if d == 0 {
		goto b
	}
	x = Fn3462(m, d, c, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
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
func Fn22055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, f, c, r, s, t, g, u, h, v, i, d int32
	var w, x, y, j, z, A, e, B, C, D, k, E, l, F, G, H int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if q == n {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211824
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967287 < uint32(t+-8066) {
		h = c
		goto d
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
d:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(v)
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211826
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == i {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+100))
	j = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if A == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211829
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if 4294967287 < uint32(D+-8066) {
		l = e
		goto f
	}
	k = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	l = k
f:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(F)
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return j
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
func Fn22217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, d, o, p, q, g, r, s, t, h, e int32
	var u, v, w, x, y, c, i, z, A int32
	var B, C float32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	B = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	if base.F32_eq(B, float32(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208029
	f = Fn22911(m, 83472760)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208031
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208032
	C = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn21865(m, f, g, C, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = f
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208035
	if c != i {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = 12
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return c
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
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208034
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto d
	}
a:
	return 0
}
func Fn22360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, c, n, d, o, p, f, q, g, h, r int32
	var s, t, u, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197522
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[220]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197523
	c = Fn22911(m, 83498336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197524
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197525
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197526
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197527
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197528
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = 1
	Fn22541(m, c, h, h, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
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
func Fn22376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, o, p, q, g, r, c, s, d, t, u int32
	var h, e, v, w, x, y, z int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 848874516250628
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	f = *(*int32)(unsafe.Add(a, _consts[220]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = f | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197645
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197646
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	p = *(*int32)(unsafe.Add(a, _consts[221]))
	q = *(*int32)(unsafe.Add(a, _consts[222]))
	g = Fn22544(m, l0, p, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197647
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 83488464)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197648
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197649
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn22521(m, d, l0, g, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197650
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
}
func Fn22377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, o, p, q, g, r, c, s, e, t, u int32
	var h, d, v, w, x, y, z int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 848904581021700
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	f = *(*int32)(unsafe.Add(a, _consts[220]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = f | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197652
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197653
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	p = *(*int32)(unsafe.Add(a, _consts[223]))
	q = *(*int32)(unsafe.Add(a, _consts[224]))
	g = Fn22544(m, l0, p, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197654
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 83488464)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197655
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83494752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197656
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn22521(m, e, l0, g, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197657
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return c
}
func Fn22568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, j, b, k, d, e, l, n, f, o, p, q, c, r, s int32
	var t, u, v, w, x, y, g, z, A int32
	_ = i
	h = l1
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194541
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[225]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[225])) = e | 1
	Fn22547(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+49)) = uint8(n)
	f = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194542
	c = Fn22911(m, 82590736)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194543
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1721(m, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194544
	x = Fn1709(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x
	if l4 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194545
	Fn22633(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto b
}
func Fn22603(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var d, n, b, o, p, c, q, r, s, t, u, v int32
	var e, f, w, x, y, z, A, B, g, h, C, D, E, F, i, j float64
	var G, H, I, J, k, l, K, L, N, O, P, Q float64
	var R float32
	d = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 910524476817410
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l0 == d {
		goto a
	}
	Fn21924(m, l0, l1, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211999
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212000
	e = base.F64_promote_f32(l2)
	f = base.F64_promote_f32(l3)
	w = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	x = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	y = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(l1)+48)) = base.F64_add(w, base.F64_add(base.F64_mul(e, x), base.F64_mul(f, y)))
	z = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	A = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	B = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*float64)(unsafe.Add(a, uint32(l1)+56)) = base.F64_add(z, base.F64_add(base.F64_mul(e, A), base.F64_mul(f, B)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212001
	g = float64(-1)
	h = float64(1)
	C = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_mul(g, C)
	D = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l1)+24)) = base.F64_mul(g, D)
	E = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(l1)+32)) = base.F64_mul(h, E)
	F = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*float64)(unsafe.Add(a, uint32(l1)+40)) = base.F64_mul(h, F)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212003
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	R = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	m.T0[s].(func(*base.Module, int32, int32, float32, float32))(m, c, l1, base.F32_neg(R), float32(0))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212004
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = float64(-1)
	j = float64(1)
	G = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_mul(i, G)
	H = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l1)+24)) = base.F64_mul(i, H)
	I = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(l1)+32)) = base.F64_mul(j, I)
	J = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*float64)(unsafe.Add(a, uint32(l1)+40)) = base.F64_mul(j, J)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212005
	k = base.F64_promote_f32(base.F32_neg(l2))
	l = base.F64_promote_f32(base.F32_neg(l3))
	K = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	L = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	N = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(l1)+48)) = base.F64_add(K, base.F64_add(base.F64_mul(k, L), base.F64_mul(l, N)))
	O = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	P = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*float64)(unsafe.Add(a, uint32(l1)+56)) = base.F64_add(O, base.F64_add(base.F64_mul(k, P), base.F64_mul(l, Q)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return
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
	return
}
func Fn22716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, b, n, e, i, o, c, p, j, f, q, d, r, s, t int32
	var k, u, g, v, w, x int32
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 207139
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207141
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	i = Fn21917(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207142
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = Fn22616(m, l1, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207143
	if c == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207144
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207146
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	k = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207147
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		v = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(v)
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return k
	}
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
b:
	return 0
}
func Fn22740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, c, k, l, n, o, p, q, d, r, f int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209177
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, _consts[226]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[226])) = e | 1
	Fn22731(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209178
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209179
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn22741(m, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209180
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209181
	l = *(*int32)(unsafe.Add(a, _consts[87]))
	n = Fn1714(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83511080)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209183
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = *(*int32)(unsafe.Add(a, _consts[227]))
	Fn22742(m, d, s, f, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209184
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, d)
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
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, b, n, e, i, o, c, p, j, f, q, d, r, s, t int32
	var k, u, g, v, w, x int32
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 207149
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207151
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	i = Fn21917(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = Fn22616(m, l1, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207153
	if c == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207154
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207156
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	k = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207157
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		v = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(v)
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return k
	}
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
b:
	return 0
}
func Fn23069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, c, n, e, o, p, d, q, r, s int32
	var t, u, v, w, f, x, y int32
	_, _ = r, t
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16812
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16813
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = Fn1708(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16814
	l = *(*int32)(unsafe.Add(a, _consts[228]))
	c = Fn22908(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[228]))
	if e == 0 {
		goto d
	}
	base.MemoryFill(m, c, int32(0), e)
d:
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(82569200-o) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16815
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16816
	d = Fn1572(m, c, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16817
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16818
	r = Fn1586(m, d, 45)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16819
	t = Fn1572(m, d, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16820
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
a:
	return 0
}
func Fn23496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, d, h, i, j, k, l, n, c, o, p, q, r int32
	var s, t, u int32
	var v, w, x, y int64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 29745
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, _consts[229]))
	if d&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[229])) = d | 1
	Fn23481(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29746
	i = Fn24207(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29748
	v = Fn24433(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29749
	w = Fn24433(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn24086(m, v, w)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29750
	c = Fn24168(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29751
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29752
	if l0 == 0 {
		goto b
	}
	x = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29753
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	Fn23673(m, l0, x)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29754
	q = Fn24207(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29755
	y = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	Fn23669(m, l0, y*40)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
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
func Fn23668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, c, l, n, o, p, q, d, r int32
	var s, t, u int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36689
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[229])))
	if h&1 != 0 {
		goto c
	}
	Fn23502(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36690
	j = *(*int32)(unsafe.Add(a, _consts[230]))
	Fn23484(m, j, l2, 0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36691
	c = Fn22911(m, 83698008)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36692
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn24445(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36693
	if l2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36694
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36695
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn23669(m, l1, 40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36696
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q <= 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn24546(m, l1, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return c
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
}
func Fn23740(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A int32
	var d, e int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 141476222730240
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	d = Fn23739(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32941
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141433273057280
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != l {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32942
	n = *(*int32)(unsafe.Add(a, _consts[231]))
	o = Fn23738(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32943
	q = *(*int32)(unsafe.Add(a, _consts[232]))
	r = Fn23738(m, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32944
	t = *(*int32)(unsafe.Add(a, _consts[233]))
	u = Fn23738(m, l1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32945
	w = *(*int32)(unsafe.Add(a, _consts[234]))
	x = Fn23738(m, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = (base.I64_extend_i32_s(o)*3600+d*86400+base.I64_extend_i32_s(r)*60+base.I64_extend_i32_s(u))*1000000 + base.I64_extend_i32_s(x)
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return e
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
func Fn23917(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, e, z, f, A, B, d, C, D int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-2657) < 2 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-2475) < 2 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-2661) < 2 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if base.B2i32(uint32(v+-2497) < 2) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19698
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(y+-2497) < 2) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = l0
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if A != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19700
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if B != 0 {
		d = c
		goto a
	}
b:
	d = 0
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return d
f:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19699
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto f
	}
	f = e
	goto e
c:
	return 0
}
func Fn24047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, c, p, q, r, s, t, u, v int32
	var w, d, f, x, g, y, z, A, B, C, h, D, E, F, G, H int32
	var I float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34855
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, _consts[235]))
	Fn23967(m, l, l2, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34856
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34857
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o <= 0 {
		goto b
	}
	e = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34858
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto e
	}
	d = 0
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == f {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34859
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x <= 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34860
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	y = Fn24357(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34861
	h = y
g:
	D = Fn2054(m, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return D
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = Fn2063(m, 82587664, q+r<<3)
	a = m.M
	if s != p {
		d = 1
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Fn1887(m, 82582520, u+v<<3)
	a = m.M
	d = base.B2i32(w != t)
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34862
	I = Fn23956(m, l2, 0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34864
	B = Fn24368(m, base.F64_floor(I))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	goto g
}
func Fn24050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, c, p, q, r, s, t, u, v int32
	var w, d, f, x, g, y, z, A, B, C, h, D, E, F, G, H int32
	var I float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34865
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, _consts[236]))
	Fn23967(m, l, l2, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34866
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34867
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o <= 0 {
		goto b
	}
	e = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34868
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto e
	}
	d = 0
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == f {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34869
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x <= 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34870
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	y = Fn24357(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34871
	h = y
g:
	D = Fn2054(m, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return D
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = Fn2063(m, 82587664, q+r<<3)
	a = m.M
	if s != p {
		d = 1
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Fn1887(m, 82582520, u+v<<3)
	a = m.M
	d = base.B2i32(w != t)
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34872
	I = Fn23956(m, l2, 0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34874
	B = Fn24368(m, base.F64_ceil(I))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	goto g
}
func Fn24053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, c, p, q, r, s, t, u, v int32
	var w, d, f, x, g, y, z, A, B, C, h, D, E, F, G, H int32
	var I float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34875
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, _consts[237]))
	Fn23967(m, l, l2, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34876
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34877
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o <= 0 {
		goto b
	}
	e = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34878
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto e
	}
	d = 0
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == f {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34879
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x <= 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34880
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	y = Fn24357(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34881
	h = y
g:
	D = Fn2054(m, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return D
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = Fn2063(m, 82587664, q+r<<3)
	a = m.M
	if s != p {
		d = 1
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Fn1887(m, 82582520, u+v<<3)
	a = m.M
	d = base.B2i32(w != t)
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34882
	I = Fn23956(m, l2, 0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34884
	B = Fn24368(m, I)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	goto g
}
func Fn24199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, d, o, p, q, c, r, s, t, e, u int32
	var v, w, f, g, x, h, y, z, A, B int32
	_ = z
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39726
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[238])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39727
	d = 0
	o = *(*int32)(unsafe.Add(a, _consts[239]))
	Fn24093(m, l2, d, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39728
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39729
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q <= 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39731
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-2533) {
		f = c
		goto c
	}
	e = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto c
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
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[240]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39732
	Fn24200(m, g, l1, h, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	B = *(*int32)(unsafe.Add(a, _consts[240]))
	m.G0 = b + 32
	return B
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
}
func Fn24298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, f, n, o, e, p, c, q, d, r, s int32
	var t, u, v, w, x, g, y, z int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39308
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[238])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39309
	f = 1
	n = *(*int32)(unsafe.Add(a, _consts[241]))
	Fn24093(m, l2, f, f, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39310
	e = Fn24092(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39311
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	q = *(*int32)(unsafe.Add(a, _consts[241]))
	d = Fn24094(m, l2, 1, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39314
	s = Fn1952(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		g = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39316
	if d == 0 {
		goto b
	}
	u = Fn1709(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn1703(m, c, u)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return g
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
func Fn24519(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, f, k, l, n, o, p, q, e, r, s int32
	var c, t, u, v, w, x, y, z int32
	var A int64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 23149
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d = Fn24488(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23150
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	f = Fn24500(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23151
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	l = *(*int32)(unsafe.Add(a, _consts[242]))
	n = Fn24494(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 23152
	q = *(*int32)(unsafe.Add(a, _consts[243]))
	e = Fn24492(m, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23154
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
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
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23155
	c = Fn22911(m, 83530376)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23156
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if d == 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return c
}
func Fn24631(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, k, b, l, e, f, d, n, o, p, q, j, r, g, s, t int32
	var h, u, c, v, w, x int32
	i = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 164196599726082
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38232
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	d = Fn4076(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38234
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	j = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38236
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	s = Fn24128(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38237
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 83708240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return c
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
b:
	return 0
}
func Fn25197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, c, e, d, f, p, g, z, q, r int32
	var s, h, t, u, v, A, w, x, B, C, D, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if j != 255 {
		r = j
	} else {
		k = 0
		l = 24
		n = i + -1
		o = l - base.I32_clz(n)
		if uint32(l) < uint32(o) {
			c = k
		} else {
			c = o
		}
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c)
		e = k
		d = 0
		for {
			f = b + 88 + e<<2
			p = e + -1
			for {
				g = p + 1
				z = *(*int32)(unsafe.Add(a, uint32(f)))
				if uint32(z) < uint32(d) {
					f = f + 4
					p = g
					continue
				}
				break
				break
			}
			*(*uint8)(unsafe.Add(a, uint32(b+148+int32(uint32(d)>>(uint(c)%32))))) = uint8(g)
			q = int32(int64(d) + int64(int32(1)<<(uint(c)%32)))
			if uint32(q) <= uint32(n) {
				e = g
				d = q
				continue
			}
			break
			break
		}
		r = c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(l1)>>(uint(r&255)%32)))+148)))
	h = s<<2 + b + 80
	t = s + -1
	for {
		u = t + 1
		v = h + 4
		A = *(*int32)(unsafe.Add(a, uint32(h+8)))
		if uint32(A) <= uint32(l1) {
			h = v
			t = u
			continue
		}
		break
		break
	}
	if uint32(i-l1) < uint32(l2) {
		y = 0
	} else {
		w = 1
		x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + w
		B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B - l2
		C = *(*int32)(unsafe.Add(a, uint32(l0)+536))
		*(*int32)(unsafe.Add(a, uint32(l0+x&3<<2)+76)) = C
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(u)
		D = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 - D
		y = w
	}
	return y
}
func Fn25315(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, e, b, f, c, n, D, o, E, p, q, r, s, g, t int32
	var u, F, j, v, w, x, y, h, z, A, G, k, B, C, i int32
	l = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e <= d {
		i = l
		goto a
	}
	b = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	if 214 < uint32((c+-32)&255) {
		goto b
	}
	return c + -139
a:
	return i
b:
	n = base.I32_extend8_s(c)
	if -6 < n {
		goto c
	}
	if e <= b {
		o = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
	o = D
d:
	return c<<8 + o + -63124
c:
	if -2 < n {
		goto e
	}
	if e <= b {
		p = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
	p = E
f:
	return 64148 - (c<<8 | p)
e:
	switch c + -28 {
	case 0:
		goto g
	case 1:
	default:
		i = l
		goto a
	}
	x = 0
	y = 4
	h = b
h:
	z = x << 8
	if e <= h {
		k = z
		B = h
		goto i
	}
	A = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+h))))
	k = z | G
	B = A
i:
	C = y + -1
	if C != 0 {
		x = k
		y = C
		h = B
		goto h
	}
	i = k
	goto a
g:
	q = 0
	r = q
	s = q
	g = b
j:
	t = r << 8
	if e <= g {
		j = t
		v = g
		goto k
	}
	u = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	j = t | F
	v = u
k:
	w = 1
	if s&w == 0 {
		r = j
		s = w
		g = v
		goto j
	}
	i = j
	goto a
}
func Fn25356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, w, x, c, e, f, y, z, A, B, C, D, ai, E, i int32
	var F, G, H, aj, I, J, ak, j, d, al, K, am, k, l, n, L int32
	var o, N, O, P, p, g, Q, q, R, h, S, T, an, ao, ap, aq int32
	var ar, as, at, au, av, r, s, U, t, V, u, v, W, X, Y, aw int32
	var ax, ay, az, Z, aA, aB, aC, aa, aD, aE, ab, aF, aG, aH, aI, ac int32
	var aJ, aK, ad, ae, aL, af, ag int32
	var aM, aN, aO, aP int64
	ah = m.G0
	b = ah - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	w = l1*-11796480 + 5898240
	x = l0 + l1*28
	c = x + 64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = f - e
	z = -11796479
	if z < y {
		goto c
	}
	A = z
d:
	B = e + A
	C = base.B2i32(B != f)
	D = 23592960
	ai = base.I32_div_u_s(B-(f+C), D)
	E = f + (ai+C)*D
	i = E - e
	F = 11796480
	if i < F {
		goto e
	}
	G = F
f:
	H = E - (e + G) + 23592959
	aj = base.I32_rem_u_s(H, int32(23592960))
	I = aj - H + i
	J = base.I32_div_s(I, int32(2))
	if l2 == 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x)+80)))
	if ak&255 == 0 {
		goto a
	}
	if uint32(I+-11763714) < 4271439869 {
		goto a
	}
	j = 8
	d = b + j
	*(*int64)(unsafe.Add(a, uint32(d))) = 14408027
	Fn25326(m, d, J)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	K = 128
	*(*int32)(unsafe.Add(a, uint32(d))) = (al + K) >> (uint(j) % 32)
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = (am + K) >> (uint(j) % 32)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = n >> 31
	o = n ^ L - L
	if 1 <= o {
		goto g
	}
	p = 2147483647
h:
	g = 0
	Q = k>>31 | 1
	if l < g {
		goto i
	}
	q = Q
j:
	if n < 0 {
		goto k
	}
	R = q
l:
	if 0 < R {
		goto m
	}
	h = g - p
n:
	if h == 0 {
		goto a
	}
	S = h >> 31
	T = h ^ S - S
	if l2 < T {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T <= an {
		goto o
	}
a:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	Fn25332(m, b, ap+w)
	a = m.M
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + as
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + au
p:
	Z = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aA == Z {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(aB+aC<<3+-8))) = aO
r:
	af = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Z)
	ag = af
t:
	m.G0 = b + 16
	return ag
c:
	A = y
	goto d
e:
	G = i
	goto f
o:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = s >> 31
	t = s ^ U - U
	if 1 <= t {
		goto u
	}
	u = 2147483647
v:
	v = 0
	W = r>>31 | 1
	if s < v {
		goto w
	}
	X = W
x:
	if X < 0 {
		goto y
	}
	Y = u
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Fn25332(m, b, av+(J+w))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + az
	goto p
g:
	N = 31
	O = l >> (uint(N) % 32)
	P = k >> (uint(N) % 32)
	aM = base.I64_div_s(base.I64_extend_i32_s(l^O-O)*base.I64_extend_i32_s(k^P-P)+base.I64_extend_i32_u(int32(uint32(o)>>1)), base.I64_extend_i32_u(o))
	p = base.I32_wrap_i64(aM)
	goto h
i:
	q = g - Q
	goto j
k:
	R = g - q
	goto l
m:
	h = p
	goto n
u:
	V = r >> 31
	aN = base.I64_div_u_s(base.I64_extend_i32_s(r^V-V)<<16+base.I64_extend_i32_u(int32(uint32(t)>>1)), base.I64_extend_i32_u(t))
	u = base.I32_wrap_i64(aN)
	goto v
w:
	X = v - W
	goto x
y:
	Y = v - u
	goto z
q:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aa) <= uint32(aD) {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = aE + aa<<3
	aF = *(*int32)(unsafe.Add(a, uint32(ab+-8)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < uint32(aF-aG+1) {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ab+-4)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aH-aI+1) < 3 {
		ag = 0
		goto t
	}
b:
	ac = Fn25358(m, c, 1)
	a = m.M
	if ac != 0 {
		af = ac
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(aK+ad<<3))) = aP
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ+ad))) = uint8(ae)
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + ae
	goto r
}
func Fn25365(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, h, i, j, k, l, n, o, A, p, q, d, e, r, s int32
	var t, u, f, g, B, v, w, C, x, D, y, E, F, G, z, H int32
	var I, J int32
	var K, L, N int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = c + 1
	if uint32(h) < uint32(b) {
		i = b + -1
		*(*int32)(unsafe.Add(a, uint32(l0))) = i
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = 3
		l = c << (uint(k) % 32)
		n = i << (uint(k) % 32)
		K = *(*int64)(unsafe.Add(a, uint32(j+n)))
		*(*int64)(unsafe.Add(a, uint32(j+l))) = K
		o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		A = int32(*(*uint8)(unsafe.Add(a, uint32(o+i))))
		*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(A)
		if l1 == 0 {
		} else {
			p = l + 8
			if n+-8 <= p {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				d = q + p
				e = b<<3 + q + -24
				for {
					L = *(*int64)(unsafe.Add(a, uint32(d)))
					r = 8
					s = e + r
					N = *(*int64)(unsafe.Add(a, uint32(s)))
					*(*int64)(unsafe.Add(a, uint32(d))) = N
					*(*int64)(unsafe.Add(a, uint32(s))) = L
					t = d + r
					if uint32(t) < uint32(e) {
						d = t
						e = e + -8
						continue
					}
					break
					break
				}
			}
			if b+-2 <= h {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				f = u + h
				g = b + u + -3
				for {
					B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
					v = 1
					w = g + v
					C = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
					*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(C)
					*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(B)
					x = f + v
					if uint32(x) < uint32(g) {
						f = x
						g = g + -1
						continue
					}
					break
					break
				}
			}
		}
		D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		y = D + c
		E = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
		F = E | 4
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(F)
		G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		z = G + b + -2
		H = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		I = H | 8
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(I)
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	return
}
func Fn25402(m *base.Module, l0 int32, l1 float32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, k, p, q, y, c, l, z, r, s, t, d, e, A int32
	var u, B, v, f, g, n, h, i, w, o, j float32
	x = m.G0
	b = x - 48
	m.G0 = b
	if l3 < 1 {
		f = float32(0)
		goto c
	}
	u = float32(0)
	k = l2
	p = l3
d:
	B = *(*float32)(unsafe.Add(a, uint32(k)))
	v = base.F32_add(u, B)
	q = p + -1
	if q != 0 {
		u = v
		k = k + 4
		p = q
		goto d
	}
	f = v
c:
	if l3&-2147483647 == 1 {
		goto e
	}
	g = f
f:
	if base.F32_le(g, float32(0)) == 0 {
		goto g
	}
	Fn25400(m, l0, l4, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = b + 48
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	n = Fn25656(m, l1, g)
	a = m.M
	if base.F32_lt(n, float32(0)) != 0 {
		goto i
	}
	h = n
j:
	if base.F32_gt(h, float32(0)) != 0 {
		goto k
	}
	j = h
	d = 0
	e = 1
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(e)
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn25401(m, l0, 10593, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
e:
	g = base.F32_add(f, f)
	goto f
a:
	return
k:
	i = h
	c = 0
	l = 1
l:
	z = base.I32_rem_s(c, l3)
	w = *(*float32)(unsafe.Add(a, uint32(l2+z<<2)))
	if base.F32_ge(i, w) == 0 {
		j = i
		d = c
		e = l
		goto b
	}
	r = 1
	s = c + r
	t = (l ^ -1) & r
	o = base.F32_sub(i, w)
	if base.F32_gt(o, float32(0)) != 0 {
		i = o
		c = s
		l = t
		goto l
	}
	j = o
	d = s
	e = t
	goto b
i:
	h = base.F32_add(g, n)
	goto j
}
