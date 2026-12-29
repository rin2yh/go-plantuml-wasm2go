package p154

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p153"
	"math"
	"unsafe"
)

func Fn71(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, j, b, h, e, d, k, f, l, t, u, i, n, o, p int32
	var q, g int32
	var r int64
	s = m.G0
	c = s - 16
	m.G0 = c
	j = l3 & 63
	b = l1
	h = 0
e:
	e = c + 12
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = d + -48
	if uint32(k&255) <= 9 {
		f = k
		goto b
	}
	if uint32((d+-65)&255) < 26 {
		goto f
	}
	if 26 <= uint32((d+-97)&255) {
		goto g
	}
	f = d + -87
b:
	l = 255
	if uint32(f&l) < uint32(j&l) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
c:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if u != 0 {
		goto i
	}
	r = base.I64_extend_i32_s(h) * base.I64_extend_i32_u(j)
	i = base.I32_wrap_i64(r)
	if base.I32_wrap_i64(int64(uint64(r)>>32)) == i>>31 {
		goto j
	}
	if l2 == 0 {
		goto d
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + n
	g = n
a:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	m.G0 = c + 16
	return
d:
	g = 1
	goto a
k:
	if l2 == 0 {
		goto d
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + q
	g = q
	goto a
i:
	if l2 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	g = 0
	goto a
f:
	f = d + -55
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(f)
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	goto c
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	p = i - o
	if base.B2i32(0 < o)^base.B2i32(p < i) != 0 {
		goto k
	}
	b = b + 1
	h = p
	goto e
}
func Fn72(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, j, b, h, e, d, k, f, l, t, u, i, n, o, p int32
	var q, g int32
	var r int64
	s = m.G0
	c = s - 16
	m.G0 = c
	j = l3 & 63
	b = l1
	h = 0
e:
	e = c + 12
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = d + -48
	if uint32(k&255) <= 9 {
		f = k
		goto b
	}
	if uint32((d+-65)&255) < 26 {
		goto f
	}
	if 26 <= uint32((d+-97)&255) {
		goto g
	}
	f = d + -87
b:
	l = 255
	if uint32(f&l) < uint32(j&l) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
c:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if u != 0 {
		goto i
	}
	r = base.I64_extend_i32_s(h) * base.I64_extend_i32_u(j)
	i = base.I32_wrap_i64(r)
	if base.I32_wrap_i64(int64(uint64(r)>>32)) == i>>31 {
		goto j
	}
	if l2 == 0 {
		goto d
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + n
	g = n
a:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	m.G0 = c + 16
	return
d:
	g = 1
	goto a
k:
	if l2 == 0 {
		goto d
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + q
	g = q
	goto a
i:
	if l2 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	g = 0
	goto a
f:
	f = d + -55
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(f)
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	goto c
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	p = i + o
	if base.B2i32(o < 0)^base.B2i32(p < i) != 0 {
		goto k
	}
	b = b + 1
	h = p
	goto e
}
func Fn84(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, d, o, e, p, q, r, f, b, g, E, s, t, u, h int32
	var F, v, w, x, i, y, z, A, B, j, G, C, D, c, k int32
	l = 0
	n = l0 + 4
	if uint32(n) < uint32(l0) {
		goto b
	}
	d = n
c:
	o = int32(1) << (uint(l1) % 32)
	if uint32(o) < uint32(d) {
		goto d
	}
	e = o
e:
	p = base.I32_clz(e + -1)
	if p == 0 {
		k = l
		goto a
	}
	q = 32 - p
	r = q&65535 + -3
	if 13 <= uint32(r) {
		goto f
	}
	f = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(q)&65535) % 64))
	b = r << 2
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if g == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+g+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = E
	return g
a:
	return k
b:
	d = -1
	goto c
d:
	e = d
	goto e
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if i&65535 != 0 {
		goto h
	}
	y = 0
	z = 32 - base.I32_clz(y)
	A = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(z)&65535) % 64))
	B = z & 65535 << 2
	j = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	if j == y {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(A<<16+j+-4)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0]))) = G
	c = j
j:
	if c == 0 {
		k = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c + f
	return c
f:
	s = 32 - base.I32_clz(int32(uint32(e+65539)>>16)+-1)
	t = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(s)&65535) % 64))
	u = s & 65535 << 2
	h = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	if h == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(t<<16+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0]))) = F
	x = h
l:
	k = x
	goto a
k:
	v = base.MemoryGrow(m, t)
	a = m.M
	if v == -1 {
		goto m
	}
	w = v << 16
n:
	x = w
	goto l
m:
	w = 0
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i + f
	return i
i:
	C = base.MemoryGrow(m, A)
	a = m.M
	if C == -1 {
		goto o
	}
	D = C << 16
p:
	c = D
	goto j
o:
	D = 0
	goto p
}
func Fn328(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _, _, _ = d, j, l, o
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104104
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104106
	j = Fn1586(m, c, 91)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104107
	l = Fn1586(m, c, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104108
	o = Fn1586(m, c, 93)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104109
	q = Fn1573(m, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = s
		m.G0 = b + 32
		return q
	}
a:
	return 0
}
func Fn376(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, c, l, d, n, e, o, p, q, r, f int32
	var s, t, u int32
	_, _ = g, q
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55966
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55967
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = j - k
	Fn1571(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d < 1 {
		goto b
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55969
	o = Fn220(m, l0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn1586(m, c, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = e + 1
	if d != f {
		e = f
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55970
	s = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		m.G0 = b + 32
		return s
	}
a:
	return 0
}
func Fn425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, e, o, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89364
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82499608)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89365
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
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
a:
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	e = 2048
	o = base.I32_div_s(c-n, e)
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = base.I32_div_s(l0-q, e)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.G0 = b + 32
	return
}
func Fn434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, e, o, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134305
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82499096)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134306
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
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
a:
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	e = 2048
	o = base.I32_div_s(c-n, e)
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = base.I32_div_s(l0-q, e)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.G0 = b + 32
	return
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120948
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120949
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g <= 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120950
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120952
	if c != 0 {
		goto e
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
e:
	l = Fn25037(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return l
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
a:
	return 0
}
func Fn677(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u, v int32
	_, _ = e, u
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115061
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82524872)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115062
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[8])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115063
	d = Fn22911(m, 82525128)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115064
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		p = *(*int32)(unsafe.Add(a, _consts[9]))
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		s = *(*int32)(unsafe.Add(a, _consts[5]))
		t = base.I32_div_s(d-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
		u = 0
		*(*int32)(unsafe.Add(a, _consts[10])) = d
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = v
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1042(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u, v int32
	_, _ = e, u
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119506
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82536776)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119507
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[12])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119508
	d = Fn22911(m, 82537032)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119509
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		p = *(*int32)(unsafe.Add(a, _consts[13]))
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		s = *(*int32)(unsafe.Add(a, _consts[5]))
		t = base.I32_div_s(d-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
		u = 0
		*(*int32)(unsafe.Add(a, _consts[14])) = d
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = v
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, h, d, i, j, c, k, l, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 118793
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[3])) = b + h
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118794
	c = Fn24882(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118795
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
	return
c:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_s(l2)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118796
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn24900(m, l0, base.F64_convert_i32_s(l2-l1))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118797
	Fn24930(m, l0, base.F64_convert_i32_s(l3-l2))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return
}
func Fn1210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, t, b, j, k, u, v, c, d, l, e, f, g, n, o, h int32
	var p, q, r, s, w int32
	i = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 494728692891648
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if l0 == i {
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
		k = l1 + -1
		if k < 0 {
			s = i
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			c = v
			d = k
			l = 0
			e = u
			for {
				f = 1
				g = int32(uint32(e)>>(uint(d)%32)) & f
				n = int32(uint32(c)>>(uint(d)%32)) & f
				o = g<<(uint(f)%32) | l<<2 | (g ^ n)
				h = -1
				p = n + h
				q = (0-g)&p ^ p&(e^c)
				r = d + h
				if r != h {
					c = q ^ c
					d = r
					l = o
					e = q ^ e
					continue
				}
				break
				break
			}
			s = o
		}
		*(*int32)(unsafe.Add(a, _consts[3])) = j
		m.G0 = b + 16
		return s
	}
}
func Fn1339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, e, i, j, k, f, l, c, d, n, o, p int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == g {
		c = l0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == 0 {
		c = l0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	if l1 != j {
		goto c
	}
	f = 36
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	c = l
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = e
	m.G0 = b + 32
	return c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113232
	d = Fn22911(m, 82591976)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113233
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113234
	Fn22925(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if l1 != k {
		goto e
	}
	f = 32
	goto d
a:
	return 0
}
func Fn1358(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o, p, q, r int32
	var s int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110921
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn1335(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110922
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l0
	c = Fn22911(m, 82554536)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110923
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1359(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		q = *(*int32)(unsafe.Add(a, _consts[5]))
		r = base.I32_div_s(l0-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, e, i, j, k, f, l, c, d, n, o, p int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == g {
		c = l0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == 0 {
		c = l0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	if l1 != j {
		goto c
	}
	f = 16
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	c = l
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = e
	m.G0 = b + 32
	return c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114643
	d = Fn22911(m, 82591976)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114645
	Fn22925(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int32)(unsafe.Add(a, _consts[15]))
	if l1 != k {
		goto e
	}
	f = 12
	goto d
a:
	return 0
}
func Fn1402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, e, i, j, k, f, l, c, d, n, o, p int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == g {
		c = l0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == 0 {
		c = l0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	if l1 != j {
		goto c
	}
	f = 16
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	c = l
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = e
	m.G0 = b + 32
	return c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120764
	d = Fn22911(m, 82591976)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120765
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120766
	Fn22925(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int32)(unsafe.Add(a, _consts[18]))
	if l1 != k {
		goto e
	}
	f = 12
	goto d
a:
	return 0
}
func Fn1455(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, b, j, c, f, k, g, h, d, l, n, o int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 485958369673219
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113148
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto a
	}
	Fn1220(m, c, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113150
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == g {
		goto a
	}
	Fn1220(m, d, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	m.G0 = b + 32
	return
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
	return
}
func Fn1692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	_, _, _ = d, h, n
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 6326486827009
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	h = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12657268621312
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+128))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, c, i, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1474
	Fn1793(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = r
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, d, c, j, k, e, l, n, o, f, g, p int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto c
	}
	if l2 != l1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	f = j
	g = d
a:
	*(*int32)(unsafe.Add(a, _consts[3])) = g
	m.G0 = b + 32
	return f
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
d:
	if l1 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l2 == k {
		f = l0
		g = d
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157
	e = Fn22911(m, 82575928)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1587(m, e, c, l1, l2-l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		f = e
		g = o
		goto a
	}
b:
	return 0
}
func Fn1711(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, e, c, l, n, f, o, g, p, q int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10695
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn1712(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = Fn1707(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10699
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = Fn25621(m, (c+13)&-2, n)
	a = m.M
	o = Fn25102(m, f, 4)
	a = m.M
	Fn88(m, f)
	a = m.M
	if o == 0 {
		g = 1
		goto d
	}
c:
	g = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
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
func Fn2182(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q int32
	_, _ = d, h
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 283
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, c, 16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[3])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 285
	l = Fn1626(m, c, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 286
	o = Fn1573(m, l)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = q
		m.G0 = b + 48
		return o
	}
a:
	return 0
}
func Fn2192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, e, j, k, d, l, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 435
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82664296)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 436
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn4153(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 437
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3867(m, c, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 438
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn3870(m, c, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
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
	o = Fn3869(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return o
}
func Fn2196(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 463
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn22907(m, 82491784, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 464
	c = Fn22911(m, 82575928)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[20])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 466
	p = Fn22911(m, 82590464)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, _consts[22])) = p
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = r
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn2251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, c, f, g, d, q, r, h, i, j, e, s, t int32
	var u int32
	var k, l int64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 == n {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	f = base.I32_wrap_i64(k)
	g = int32(1) << (uint(f) % 32)
	Fn86(m, l0-g, int32(int64(g)+int64(base.I32_wrap_i64(int64(uint64(k)>>5)))), f)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 761
	d = Fn22907(m, 82491784, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = r << 1
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, (d+15)&-4, c, h)
c:
	if c == 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	i = base.I32_wrap_i64(l)
	j = int32(1) << (uint(i) % 32)
	Fn86(m, c-j, int32(int64(j)+int64(base.I32_wrap_i64(int64(uint64(l)>>5)))), i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 762
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 82575928)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 763
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1720(m, e, d)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		m.G0 = b + 32
		return e
	}
a:
	return 0
}
func Fn2331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21562
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = e | 1
	Fn2302(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21563
	c = Fn22911(m, 82572704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21565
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
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21566
	Fn2307(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return
}
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, c, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32130
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn1605(m, l0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	m.G0 = b + 32
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32131
	c = Fn22911(m, 82572704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32132
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32133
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
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, e, j, k, c, l, d, n, o int32
	_ = j
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3937
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3938
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn4181(m, l1, l2, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3939
	c = Fn22911(m, 82599784)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 0
	Fn2474(m, c, d, l0, d, l0, (l0+15)&-4, e, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2 + l1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn2636(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151639
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 82610624)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, _consts[24]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = d | 1
	Fn2636(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151641
	j = Fn23203(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(c-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, _consts[25])) = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn2743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o, p, q, r int32
	var s, t, u int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21020
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = Fn25510(m, 82617128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21021
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 82617968)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21022
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(d-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		s = *(*int32)(unsafe.Add(a, _consts[5]))
		t = base.I32_div_s(c-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = d
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn2873(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n int32
	_, _ = f, l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52524
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22911(m, 82622976)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52525
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = d | 1
	Fn2873(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52526
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = e | 1
	Fn3093(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	m.G0 = b + 32
	return
a:
	return
}
func Fn2893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p, q, r int32
	var s int32
	var t int64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50177
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+128))
	c = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+132))
	t = m.T0[n].(func(*base.Module, int32, int32) int64)(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50180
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
	q = Fn3377(m, c, t, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.G0 = b + 32
	return q
}
func Fn2913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, j, k, l, n, o, p, q, r, s, d int32
	var e int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	h = *(*int32)(unsafe.Add(a, _consts[29]))
	if l1 == h {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[30]))
	if l1 == i {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[31]))
	if l1 == k {
		d = c
		e = j
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50181
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = r
	e = p
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = d
	m.G0 = b + 32
	return e
a:
	d = c
	e = 0
	goto b
d:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn3061(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, e, l, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 218613835366401
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	i = Fn2980(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50901
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50902
	if e != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50903
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = n
		m.G0 = b + 32
		return base.I32_rotl(l, int32(3)) ^ (k ^ i)
	}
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
func Fn3242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, d, o, p, e, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56199
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto a
	}
	j = Fn2887(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56201
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	l = Fn2884(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = l
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return e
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56203
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	o = Fn3053(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		e = o
		goto d
	}
b:
	return 0
}
func Fn3372(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var e, f, b, g, d, h, i, j, k, c, l, n int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 <= l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55209
	d = Fn22911(m, 82573472)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55210
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn1605(m, d, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55211
	Fn22925(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55212
	c = Fn22911(m, 82644832)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l1
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = l1
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = l0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = l0
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn3412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if -1 < l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3245
	c = Fn22911(m, 82573472)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3246
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3247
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3248
	j = Fn25510(m, 82571160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn22907(m, j, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		q = *(*int32)(unsafe.Add(a, _consts[5]))
		r = base.I32_div_s(l0-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn3435(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, e, l, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 828649515253761
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	i = Fn2980(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192936
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 192937
	if e != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 192938
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = n
		m.G0 = b + 32
		return base.I32_rotl(l, int32(16)) ^ (k ^ i)
	}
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
func Fn3492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, d, e, c, q, r, s, f int32
	var t, u, v, g, w int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+116))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	e = -1
	c = d + e
	if c < 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3380
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	f = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	u = Fn3990(m, l1, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = c
		goto b
	}
	g = c
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = w
	m.G0 = b + 32
	return g
a:
	return 0
}
func Fn3495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3385
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82649360)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3386
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+116))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		q = *(*int32)(unsafe.Add(a, _consts[5]))
		r = base.I32_div_s(c-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn3662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, c, p, q, r int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 < d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4341
	g = base.I32_div_s(l1+31, int32(32))
	h = Fn22907(m, 82492552, g)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4342
	c = Fn22911(m, 82588512)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4343
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4344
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
	return
}
func Fn3701(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o, p, q int32
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3469
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82743624)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3470
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 14894946582528
	d = Fn22911(m, 82743112)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(c-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = q
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn3715(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, e, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17884243820545
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == f {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4166
	c = Fn22911(m, 82573472)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4167
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4168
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4165
	e = Fn22911(m, 82678824)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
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
func Fn3772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, o, p, q, e, r int32
	var s int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 402056183545857
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93612
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93613
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	e = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = s
		m.G0 = b + 32
		return base.B2i32(e < d) - base.B2i32(d < e)
	}
a:
	return 0
}
func Fn3775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, p, q, r, s int32
	var d, e int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 240337779949569
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55959
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	d = m.T0[l].(func(*base.Module, int32, int32) int64)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55960
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+104))
	e = m.T0[q].(func(*base.Module, int32, int32) int64)(m, c, l2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = s
		m.G0 = b + 32
		return base.B2i32(e < d) - base.B2i32(d < e)
	}
a:
	return 0
}
func Fn3854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, e, h, c, i, j, k, l, n int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 8713
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8714
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	e = Fn2005(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = Fn3849(m, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8717
	Fn3853(m, c, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 8718
	Fn3853(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	m.G0 = b + 32
	return c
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
func Fn4005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, f, d, l, g, h, c, n, o, i, e, p, q int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 55697135894529
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12969
	if l2 < 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l <= l2 {
		goto a
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+l2<<2)))
	if h == g {
		e = g
		goto b
	}
	c = h
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != l3 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 != o {
		goto c
	}
	e = c
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = f
	m.G0 = b + 32
	return e
a:
	Fn22930(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = 0
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i != 0 {
		c = i
		goto f
	}
	goto g
d:
	return 0
}
func Fn4076(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, d, n, g, o, p, q, e, r, s, c, h int32
	var t, u, i, v int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		e = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3703
	d = Fn22911(m, 82673232)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3704
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = *(*int32)(unsafe.Add(a, _consts[19]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	h = -4
	if base.B2i32(uint32(c+-862) < 78)&base.B2i32(c&1016 != 888)&(base.B2i32(uint32(c+-903) < 4294967291)&base.B2i32(uint32(c+-907) < 4294967294))&(base.B2i32(uint32(c+-913) < uint32(h))&base.B2i32(uint32(c+-919) < uint32(h)))&(base.B2i32(uint32(c+-924) < 4294967293)&base.B2i32(uint32(c+-936) < 4294967286)) != 0 {
		i = e
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = t
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = v
	m.G0 = b + 32
	return i
a:
	return 0
}
func Fn4116(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o, p, q int32
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13386
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82673568)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15655155793920
	Fn3393(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
		*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(d)
		l = *(*int32)(unsafe.Add(a, uint32(b)+32))
		*(*int32)(unsafe.Add(a, _consts[3])) = l
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13388
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = q
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn4189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, d, c, j, k, l, e, n, o, p, q, f, g, r int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == h {
		f = l0
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26452
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26453
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26454
	o = Fn4186(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = o
	g = q
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = g
	m.G0 = b + 32
	return f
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
func Fn4275(m *base.Module) int32 {
	a := m.M
	var h, i, b, j, e, f, k, l, d, n, c, o, g, p, q, r int32
	_, _ = h, n
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15052
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	if f&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = f | 1
	Fn3995(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[34]))
	if d == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15054
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = d
d:
	p = Fn3997(m, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = r
		m.G0 = b + 32
		return p
	}
a:
	return 0
c:
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[34])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15054
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		g = c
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
}
func Fn4286(m *base.Module, l0 int32) {
	a := m.M
	var c, o, b, p, f, q, d, g, r, e, h, i, j, s, k, l int32
	var n, t, u int32
	c = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == c {
		d = c
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(f)+24))
		d = q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		e = c
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(g)+24))
		e = r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86632
	if e < d {
		h = d
	} else {
		h = e
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h + i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		l = 1
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(j)+28))
		k = s + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
		l = k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(n)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t + l
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = u
	m.G0 = b + 16
	return
}
func Fn4355(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28603
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82684248)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28605
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+224))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	m.G0 = b + 32
	return c
}
func Fn4439(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -2
	return base.B2i32(uint32(a+-1789) < 5918) & base.B2i32(uint32(a+-2249) < 4294966838) & (base.B2i32(uint32(a+-2505) < 4294967042) & base.B2i32(uint32(a+-2897) < 4294966906)) & (base.B2i32(uint32(a+-3083) < 4294967112) & base.B2i32(uint32(a+-3731) < 4294966650)) & (base.B2i32(uint32(a+-3757) < 4294967272) & base.B2i32(uint32(a+-4309) < 4294966746)) & (base.B2i32(uint32(a+-4569) < 4294967038) & base.B2i32(uint32(a+-5897) < 4294965970)) & (base.B2i32(uint32(a+-7215) < 4294965982) & base.B2i32(uint32(a+-7325) < 4294967188)) & (base.B2i32(uint32(a+-7369) < 4294967254) & base.B2i32(uint32(a+-7521) < 4294967146)) & (base.B2i32(uint32(a+-7529) < 4294967290) & base.B2i32(uint32(a+-7535) < uint32(b))) & (base.B2i32(uint32(a+-7667) < 4294967168) & base.B2i32(uint32(a+-7691) < 4294967274)) & (base.B2i32(uint32(a+-7695) < uint32(b)) & base.B2i32(uint32(a+-7705) < 4294967288)) & 1
}
func Fn4670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, d, e, c, l, n, o, p, q, f, g, r, h, i int32
	var s int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4051
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l3 == j {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if e < l1 {
		h = d
		i = -1
		goto c
	}
	c = l1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4052
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+116))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= -1 {
		goto e
	}
	g = c
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = r
	i = g
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = h
	m.G0 = b + 32
	return i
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
g:
	g = -1
	goto f
e:
	f = c + 1
	if f <= e {
		c = f
		goto d
	}
	goto g
a:
	return 0
}
func Fn4773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, e, n, o, f, p, q int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183455233081345
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	j = Fn4751(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42715
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42717
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	n = Fn3669(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != l {
		f = 0
		goto d
	}
c:
	f = 1
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return f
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
func Fn4776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, e, n, o, f, p, q int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183433758244865
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	j = Fn4751(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42710
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42712
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	n = Fn3669(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != l {
		f = 1
		goto d
	}
c:
	f = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return f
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
func Fn5118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, p, b, k, c, l, f, g, d, q, n, h, r, e, i, o int32
	var s, t int32
	_ = r
	j = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37812892073985
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < 1 {
		o = j
		goto c
	}
	f = 0
	g = l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8805
	d = int32(uint32(g+f) >> 1)
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= d {
		goto e
	}
	n = 1
	h = int32(*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+d<<(uint(n)%32)))))
	r = base.B2i32(l1 < h)
	if l1 < h {
		goto f
	}
	e = d + n
g:
	if l1 < h {
		goto h
	}
	i = g
i:
	if e < i {
		f = e
		g = i
		goto d
	}
	o = e
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = k
	m.G0 = b + 32
	return o
e:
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
f:
	e = f
	goto g
h:
	i = d
	goto i
a:
	return 0
}
func Fn5188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var d, t int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4663
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4664
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+104))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4666
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+104))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.G0 = b + 32
	if q != 0 {
		goto c
	}
	d = -1
d:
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
c:
	d = 1
	goto d
}
func Fn5210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, d, g, h, k, l, c, n, o, p, q, r, s, e int32
	var f, t int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l1 == i {
		goto d
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 8739
	if l3 == g {
		goto a
	}
	h = -1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+45)))
	if k == 0 {
		e = d
		f = h
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if l1 != l {
		e = d
		f = h
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8741
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+116))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = s
	f = q
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = e
	m.G0 = b + 32
	return f
a:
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
	return 0
}
func Fn5228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37602438676481
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+184))
	d = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d < 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8756
	if l4 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8757
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	Fn4958(m, l4, l, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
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
func Fn5400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, g, c, h, i, j, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 685743068413953
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159663
	if d < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(h <= d) {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[4]))
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		l = base.I32_div_s(c-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2))) = l1
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = n
		m.G0 = b + 32
		return 1
	}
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
a:
	return 0
}
func Fn5503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41469
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82759688)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41470
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if i&1 != 0 {
		goto b
	}
	Fn12513(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn5506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, b, i, c, j, d, g, e, k, l, n, o int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 412819371589633
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96118
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96120
	e = Fn3496(m, d, 1, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	Fn3493(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	m.G0 = b + 32
	return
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
	return
}
func Fn5521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, o, p, e, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96185
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = Fn5522(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96187
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	c = Fn10692(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96188
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-4975) < 2 {
		e = c
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return e
a:
	return 0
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
func Fn5527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, l, e, n, o, p, c, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 413467911651329
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = *(*int32)(unsafe.Add(a, _consts[38]))
	j = Fn1714(m, i, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96269
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96270
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[38]))
	e = Fn1716(m, l1, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == -1 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96271
	o = Fn1703(m, l1, e+2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return c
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
func Fn5685(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, e, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34337
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82573992)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34338
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82577544)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34339
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1762(m, d, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34340
	Fn1637(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34341
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = Fn5684(m, c, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
}
func Fn5691(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, j, k, c, l, n, o, e, p, q, r, s, t int32
	var u, v, f, g, w int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j == h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = d
	g = k
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = f
	m.G0 = b + 32
	return g
c:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14924
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+108))
	e = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		s = *(*int32)(unsafe.Add(a, _consts[5]))
		t = base.I32_div_s(l0-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		u = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		f = v
		g = e
		goto b
	}
d:
	return 0
}
func Fn5823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, i, e, c, j, k, l, n, o, p, d, q, r, s int32
	var g, t int32
	_ = q
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 450726752944129
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == f {
		goto c
	}
	c = Fn3826(m, e, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104944
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		d = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-862) < 26 {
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
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	s = *(*int32)(unsafe.Add(a, _consts[39]))
	m.G0 = b + 32
	if d != 0 {
		goto d
	}
	g = s
e:
	return g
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
a:
	return 0
d:
	g = d
	goto e
}
func Fn5930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, h, i, j, c, k, d, l, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if l1 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105392
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	Fn5821(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105394
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	Fn5821(m, d, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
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
func Fn6136(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, v, w, g, d, x int32
	var e, f, h, i, j, y, k, z, A, B int32
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 72093
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn25510(m, 82575928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = w - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = x
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 72094
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	z = Fn3469(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, _consts[44])) = z
		B = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, _consts[3])) = B
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn6164(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, c, s, g, t, u, v, w, h, d, x int32
	var e, f, i, j, k, y, l, z, A, B int32
	var C int64
	_ = n
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 74325
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = Fn25510(m, 82575928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 16
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b+g))) = t
	u = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	C = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = C
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = w - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = x
	i = h
c:
	j = 4
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	l = i + -1
	if l != 0 {
		e = e + j
		f = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 74326
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	z = Fn3469(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, _consts[48])) = z
		B = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, _consts[3])) = B
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn6168(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, v, w, g, d, x int32
	var e, f, h, i, j, y, k, z, A, B int32
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 74443
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn25510(m, 82575928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = w - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = x
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 74444
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	z = Fn3469(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, _consts[52])) = z
		B = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, _consts[3])) = B
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn6176(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, v, w, g, d, x int32
	var e, f, h, i, j, y, k, z, A, B int32
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 74800
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn25510(m, 82575928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = w - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = x
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 74801
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	z = Fn3469(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, _consts[57])) = z
		B = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, _consts[3])) = B
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn6197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o, p, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 698494826315779
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == f {
		goto b
	}
	d = Fn6198(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162633
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto b
	}
	j = Fn6745(m, l1, d, e)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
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
a:
	return
}
func Fn6210(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, e, k, l, n, f, d, o, p, q, g, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162654
	e = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	k = Fn12308(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162656
	n = 0
	f = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == n {
		goto c
	}
	o = Fn12308(m, d, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = q
	goto d
a:
	return 0
}
func Fn6272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, h, b, e, i, j, c, k, l, d, n, o, p, q, f, r int32
	var s int32
	_, _ = g, p
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157881
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	k = Fn6203(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157883
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	n = Fn6194(m, d, l1, l2, l3, l4, l5, l6)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return f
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157884
	p = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		f = e
		goto d
	}
a:
	return 0
}
func Fn6330(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o, e, p, f, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 678244055515137
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157917
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, j+-1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if 4294967293 < uint32(o+-6771) {
		f = d
		goto c
	}
	e = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = e
c:
	q = Fn6211(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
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
func Fn6331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, h, b, e, i, c, j, k, d, l, n, o, p, f, q, r int32
	_ = o
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn6203(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157923
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	l = Fn6194(m, d, l1, l2, l3, l4, l5, l6)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return f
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157924
	o = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = e
		goto d
	}
a:
	return 0
}
func Fn6338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, e, p, q int32
	_ = n
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 677574040616961
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = Fn6205(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157762
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	k = Fn6195(m, d, l1, l2, l3, l4, l5, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157763
	n = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = 1
		goto d
	}
a:
	return 0
}
func Fn6588(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, v, w, g, d, x int32
	var e, f, h, i, j, y, k, z, A, B int32
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 74160
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn25510(m, 82575928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = w - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = x
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 74161
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	z = Fn3469(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, _consts[62])) = z
		B = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, _consts[3])) = B
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn6633(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int64)(unsafe.Add(a, _consts[63])) = 0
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
	Fn25600(m, 82795600, 16)
	a = m.M
	return
}
func Fn6712(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n int32
	var d, e float64
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190413
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82797704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190414
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	e = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819660148703232
	Fn13485(m, c, e, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+40)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(e, float64(0.5))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = n
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn6762(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i, j float64
	_ = c
	c = 0
	d = m.G0
	b = d - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 819582839291904
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190825
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 819591429226496
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819660148703232
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	Fn13485(m, l0, i, j)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 4503599627370496
		*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l3
		*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = h
		m.G0 = b + 48
		return
	}
b:
	return
}
func Fn6839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o, p int32
	var q float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204966
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn12063(m, q)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204967
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204968
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204969
	Fn7679(m, l0, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return
}
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, d, e, n, o, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193454
	c = Fn22911(m, 82646704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193456
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 10
	if d < l3 {
		goto b
	}
	e = d
c:
	Fn3412(m, c, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		q = *(*int32)(unsafe.Add(a, _consts[5]))
		r = base.I32_div_s(l0-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = s
		m.G0 = b + 32
		return
	}
a:
	return
b:
	e = l3
	goto c
}
func Fn6901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, e, c, d, i, j, k, l, n, o, p, q, f, r int32
	_ = o
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l1 == g {
		f = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189288
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 82803792)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189289
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn6902(m, d, l1, 0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189291
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+184))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = q
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = f
	m.G0 = b + 32
	return l0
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
func Fn6902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var q, r, c, s, e, t, j, u, v, a, k, d, l, n, o, f int32
	var g, h, p, w, x, i, y, z, A, B, C int32
	_ = q
	q = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 193932
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	*(*int32)(unsafe.Add(b, _consts[3])) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	e = Fn4163(m, l1)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 193933
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	j = 0
	if e == j {
		i = j
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[19]))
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
	z = *(*int32)(unsafe.Add(b, _consts[4]))
	A = *(*int32)(unsafe.Add(b, _consts[5]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(b, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = i
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[3])) = C
	m.G0 = c + 32
	return
a:
	return
}
func Fn7016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, c, o, p, d, q int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if j&-2 == 5808 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 5810 {
		goto b
	}
	d = l1
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return d
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 187462
	c = Fn22911(m, 82801944)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn6869(m, c, l1, l2)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = c
		goto a
	}
c:
	return 0
}
func Fn7495(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, d, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208887
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82796584)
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208888
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = Fn3469(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
}
func Fn7562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, p, q, r, s, e int32
	var f, t int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 == d {
		c = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 205274
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+124))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	if l2 == 0 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+212))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
c:
	f = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	m.G0 = b + 32
	return base.B2i32(c != f) & base.B2i32(e != f) & base.B2i32(c != e)
a:
	return 0
}
func Fn7621(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var g, h, b, i, c, d, j, e, f, k, l int32
	var n, o float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 895663889973249
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	d = Fn6611(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208539
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208540
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208541
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = k
		o = *(*float64)(unsafe.Add(a, uint32(f)+16))
		m.G0 = b + 32
		return base.F64_sub(n, o)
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
	return float64(0)
}
func Fn7692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o, p int32
	var q float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205269
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	q = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	c = Fn12062(m, q)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205270
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205271
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205272
	Fn7679(m, l0, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return
}
func Fn7730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	var n, o float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204483
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn7729(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204484
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82797704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204485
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204486
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	o = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Fn6766(m, d, c, base.F64_mul(n, float64(0.5)), float64(0), o)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	m.G0 = b + 32
	return d
}
func Fn7832(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var d, t, u int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if h == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136898
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+116))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = l + 2
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	m.G0 = b + 32
	return d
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136900
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+116))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = r
		goto d
	}
b:
	return 0
}
func Fn7849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, k, l, n, e, o, f, p, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 533606736855041
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto a
	}
	c = Fn3618(m, d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 738 {
		f = c
		goto c
	}
	e = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	f = e
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.G0 = b + 32
	return s + (r + q)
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
func Fn7893(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var g, h, b, i, j, k, c, l, n, o, p, d, q, e, r, s int32
	var t, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 183251
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = Fn7892(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		f = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	c = Fn3618(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 750 {
		e = c
		goto d
	}
	d = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = d
d:
	t = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f = base.F64_add(l2, t)
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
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
	return float64(0)
}
func Fn8007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, c, e, d, k, f, l, g, n, o, p, q int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 712419110289411
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165874
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	d = Fn12457(m, e, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165876
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if d == l {
		goto b
	}
	n = Fn12499(m, d, l2, g, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return n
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
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, e, c, f, g, d, l, n, o, p, q int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 565698732490753
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k != 0 {
		goto b
	}
	e = 89437736
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131713
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = base.I32_rem_s(l1, f)
	if g|f <= -1 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+g<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto f
	}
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
b:
	e = 89437732
	goto c
f:
	o = Fn1702(m, d, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return o
e:
	Fn22930(m)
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
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, d, l, n, c, o, e, p, q, r int32
	var s int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64698
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64699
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
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+140))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = o + e
	p = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = p + e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64701
	q = Fn8460(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.G0 = b + 32
	return q
c:
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if 4294967293 < uint32(k+-1443) {
		c = l1
		goto b
	}
	d = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64699
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		c = d
		goto b
	}
	goto d
a:
	return 0
}
func Fn8533(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, j, c, k, l, n, o, p int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 143275
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = e | 1
	Fn8530(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143276
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143277
	if l0 < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k <= l0 {
		goto b
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(c+l0)+12)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	m.G0 = b + 32
	return l
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn9071(m *base.Module) {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, v, w, g, d, x int32
	var e, f, h, i, j, y, k, z, A, B int32
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 67960
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn25510(m, 82575928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = w - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if g < 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = x
	h = g
c:
	i = 4
	j = f + i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	k = h + -1
	if k != 0 {
		e = e + i
		f = j
		h = k
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 67961
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	z = Fn3469(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, _consts[89])) = z
		B = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, _consts[3])) = B
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn9373(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, o int32
	var e, p, q, r, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto b
	}
	e = float64(96)
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d == 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15937
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15939
	p = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	q = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	r = Fn5728(m, d, p, q)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = base.F64_mul(e, r)
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	m.G0 = b + 32
	return base.F64_div(f, float64(96))
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn17696(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = base.F64_convert_i32_s(j)
		goto c
	}
a:
	return float64(0)
e:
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
func Fn9734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, o, p, q, r int32
	var e, s, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135220
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83311776)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135221
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135223
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = float64(0)
	s = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_gt(s, e) != 0 {
		goto c
	}
	f = e
d:
	d = Fn12083(m, l1, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135224
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4616189618054758400
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return c
c:
	f = float64(4)
	goto d
}
func Fn9739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n int32
	var e, f int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135238
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	f = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	d = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135240
	k = Fn9684(m, l1, c, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = n
		m.G0 = b + 32
		return k
	}
a:
	return 0
}
func Fn9787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135373
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = e | 1
	Fn9788(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135375
	c = *(*int32)(unsafe.Add(a, _consts[92]))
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
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+112))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, float64, float64, int32, int32) int32)(m, c, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return o
}
func Fn9810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, o, p, q, r int32
	var e, s, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135410
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83317192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135411
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135413
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = float64(0)
	s = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_gt(s, e) != 0 {
		goto c
	}
	f = e
d:
	d = Fn12083(m, l1, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135414
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4616189618054758400
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return c
c:
	f = float64(4)
	goto d
}
func Fn9834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, o, p, q, r int32
	var e, s, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135457
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 83317992)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135458
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135460
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = float64(0)
	s = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_gt(s, e) != 0 {
		goto c
	}
	f = e
d:
	d = Fn12083(m, l1, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4616189618054758400
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return c
c:
	f = float64(4)
	goto d
}
func Fn9944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l int32
	var d int64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135678
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82922584)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	e = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135680
	j = Fn9684(m, l1, c, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = l
		m.G0 = b + 32
		return j
	}
a:
	return 0
}
func Fn10024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l int32
	var d int64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135797
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82922584)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	e = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135799
	j = Fn9684(m, l1, c, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = l
		m.G0 = b + 32
		return j
	}
a:
	return 0
}
func Fn10319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 699319460036611
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == f {
		goto b
	}
	d = Fn12854(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 162824
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162825
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return n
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
func Fn10422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, d, n, e, o, p, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 123907
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = Fn25510(m, 82583304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn22907(m, i, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123908
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn12483(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123910
	e = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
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
	p = Fn12499(m, d, l0, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return p
}
func Fn10437(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, i, b, j, d, c, k, l, n, o, p, g, q, h, r, s int32
	var e, t, u int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 766948015079425
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn3606(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178570
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-6825) {
		h = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		e = l
		goto b
	}
	h = g
d:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = *(*int32)(unsafe.Add(a, _consts[95]))
	e = base.B2i32(r == s)
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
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
func Fn10463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 767038209392643
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == f {
		goto b
	}
	d = Fn12854(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 178591
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 178592
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return n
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
func Fn10728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, i, g, j, k, l, d, n, o, e, p, q, c, r int32
	var s int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == f {
		c = f
		goto a
	}
	g = 0
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if l&-2 != 6022 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129780
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	n = Fn10726(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129782
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	p = Fn10703(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = base.B2i32(p != 0)
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return c
c:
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
func Fn10791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, e, d, i, j, k, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 419910362595329
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97769
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = Fn11777(m, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97771
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = Fn11792(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 97772
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97773
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = Fn11792(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return l - j + 1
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
func Fn11103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, e, d, n, f, o, p, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 102492
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if j&1 != 0 {
		goto c
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102494
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == l {
		goto b
	}
	d = Fn10748(m, c, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102496
	if d == f {
		goto b
	}
	o = Fn18266(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = q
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
func Fn11121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, e, d, j, c, k, l, n, o, p, q, r, s, f int32
	var g, t int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 690948568776705
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160875
	c = Fn11120(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160877
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+188))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = p
	g = r
d:
	*(*int32)(unsafe.Add(a, _consts[3])) = g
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
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = s
	g = e
	goto d
a:
	return 0
}
func Fn11208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, e, c, k, g, l, n, o, p, q, f, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 664156562784257
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154638
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = Fn3383(m, e, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154639
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	if c == g {
		f = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-2169) < 14 {
		f = c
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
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
func Fn11270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32) {
	a := m.M
	var f, g, b, h, i, j, c, k, d, l, n, o, p, e, q, r int32
	var s int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157429
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25510(m, 83029648)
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
	d = 0
	l = *(*int32)(unsafe.Add(a, _consts[98]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	q = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157430
	Fn11224(m, l0, l1, d, l3, l4, l2, l5, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32) {
	a := m.M
	var f, g, b, h, i, j, c, k, d, l, n, o, p, e, q, r int32
	var s int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157315
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25510(m, 83029648)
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
	d = 0
	l = *(*int32)(unsafe.Add(a, _consts[98]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	q = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157316
	Fn11224(m, l0, l1, d, l3, l4, l2, l5, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o, p, q int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 47755
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn11855(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47756
	c = Fn22911(m, 82572704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47757
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn1605(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 47758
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
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return
}
func Fn11923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o, p, q int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108067
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn11855(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108068
	c = Fn22911(m, 82572704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108069
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn1605(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108070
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
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return
}
func Fn11937(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, i, b, j, d, g, k, e, h, l, c, n, o, p int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 56135222558722
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	g = Fn3477(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13072
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = Fn3477(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13073
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	c = Fn22911(m, 83035512)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return c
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
func Fn11987(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _, _, _ = d, k, n, p
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121483
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121484
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121485
	k = Fn1626(m, c, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121486
	n = Fn1586(m, c, 58)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121487
	p = Fn1626(m, c, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121488
	r = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = t
		m.G0 = b + 32
		return r
	}
a:
	return 0
}
func Fn12016(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var n, o, b, p, c, q, e, r, f, g, d, h, i, j, k, l int32
	var s, t int32
	var u float64
	n = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 92716
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	c = Fn22907(m, 82492040, 6)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b+40))) = l6
	*(*float64)(unsafe.Add(a, uint32(b+32))) = l5
	*(*float64)(unsafe.Add(a, uint32(b+24))) = l4
	e = 16
	*(*float64)(unsafe.Add(a, uint32(b+e))) = l3
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*float64)(unsafe.Add(a, uint32(b))) = l1
	r = m.G0
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(r-e)+12)) = b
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 92717
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	Fn12147(m, l0, c, l)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+56))
		*(*int32)(unsafe.Add(a, _consts[3])) = t
		m.G0 = b + 80
		return
	}
a:
	return
}
func Fn12084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d, p int64
	var q, r, s float64
	_ = e
	e = 0
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 436549065900036
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn22911(m, 83042152)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	r = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	s = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return c
}
func Fn12085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o int32
	var d, p int64
	var q, r, s float64
	_ = e
	e = 0
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 436557655834628
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn22911(m, 83042152)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	r = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	s = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return c
}
func Fn12129(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o, p, q, r int32
	var s int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 88161
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = e | 1
	Fn12128(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88162
	c = Fn22911(m, 82661232)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88163
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn25522(m, 83044024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3810(m, c, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		q = *(*int32)(unsafe.Add(a, _consts[5]))
		r = base.I32_div_s(l0-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12131(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, d, l, n, o, p, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 88172
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = f | 1
	Fn12128(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88174
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto b
	}
	d = Fn5061(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[105]))
	o = Fn5020(m, d, n)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = q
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
func Fn12192(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, e, k, l, n, o int32
	var p, q float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52642
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn12193(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52643
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83102656)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52644
	p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52645
	e = Fn13563(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 52646
	l = Fn12025(m, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
}
func Fn12208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o, e, f, p, q int32
	_, _ = g, o
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27433
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = Fn22907(m, 82492552, l2*l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = base.B2i32(l3 == 1)
	if l3 == 1 {
		goto b
	}
	e = 27435
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 1 {
		goto d
	}
	f = 0
e:
	Fn3643(m, c, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = q
		m.G0 = b + 32
		return
	}
a:
	return
b:
	e = 27434
	goto c
d:
	f = -1
	goto e
}
func Fn12212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, j, b, h, d, i, k, e, f, l, n, c, o, p int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 < g {
		c = g
		goto a
	}
	d = 0
	if l2 < d {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i <= l1 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k <= l2 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27441
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27442
	f = i*l2 + l1
	if f < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l <= f {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+f<<2)))
	c = n
a:
	*(*int32)(unsafe.Add(a, _consts[3])) = h
	m.G0 = b + 32
	return c
b:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn12213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, b, c, g, j, e, f, k, l, d, n, o int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l1 < h {
		d = c
		goto a
	}
	if l2 < 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= l1 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j <= l2 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27443
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27444
	f = g*l2 + l1
	if f < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k <= f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4+f<<2))) = l3
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = l
a:
	*(*int32)(unsafe.Add(a, _consts[3])) = d
	m.G0 = b + 32
	return
b:
	Fn22930(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn12226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, d, i, e, f, j, k, l, n, o, p, q, r, s int32
	var t, u, c, v int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == l1 {
		c = d
		goto a
	}
	e = 0
	if l1 == e {
		c = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25771
	f = Fn1944(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25772
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	k = Fn1944(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f != k {
		c = 0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != o {
		c = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != q {
		c = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r != s {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = base.B2i32(t == u)
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = v
	m.G0 = b + 32
	return c
b:
	return 0
}
func Fn12228(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25781
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 82571160)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25782
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn2054(m, l0&16777215)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25783
	q = *(*int32)(unsafe.Add(a, _consts[106]))
	r = Fn2192(m, q, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = t
		m.G0 = b + 32
		return r
	}
a:
	return 0
}
func Fn12436(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) {
	a := m.M
	var f, g, b, h, c, i, j, e, k, l, n int32
	var d, o float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, _consts[107]))
	if i != j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182137
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182138
	if l3 == 0 {
		goto a
	}
	e = 8
	d = l1
d:
	o = *(*float64)(unsafe.Add(a, uint32(l3+e)))
	Fn12424(m, c, d, base.F64_add(d, o))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = l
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182140
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182141
	if l3 == 0 {
		goto a
	}
	e = 16
	d = l2
	goto d
b:
	return
}
func Fn12485(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, e, l, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41108
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, _consts[36]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = c | 1
	Fn12459(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41109
	d = Fn17627(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41110
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41111
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = Fn12457(m, d, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return l
}
func Fn12488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, d, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if h == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41222
	c = Fn22911(m, 82573472)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41224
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41225
	d = Fn22911(m, 83060024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41226
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+24)))
	Fn12479(m, d, n, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = p
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn12539(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, c, e, f, g, h, p, q int32
	_ = i
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 762777601835008
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	d = *(*int32)(unsafe.Add(a, _consts[108]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = d | 1
	Fn12538(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177599
	n = Fn1936(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		h = 89440732
		goto c
	}
	c = 89440744
	if l0&-256 == 12288 {
		goto d
	}
	e = 89440748
e:
	if uint32(l0+-19968) < 20992 {
		goto f
	}
	f = e
g:
	if uint32(l0+-65381) < 59 {
		goto h
	}
	g = f
i:
	h = g
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	m.G0 = b + 16
	return q
a:
	return 0
d:
	e = c
	goto e
f:
	f = c
	goto g
h:
	g = c
	goto i
}
func Fn12904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o, p, q int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 6775
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83077688)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6776
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn9313(m, c, l1, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6777
	d = Fn22911(m, 82646704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6778
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(c-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = q
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn12983(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l int32
	var n, o, c float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87379
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn12982(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87380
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	n = Fn13851(m, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87382
	o = Fn13850(m, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87383
	c = float64(-1)
	Fn12982(m, l0, base.F64_add(base.F64_add(l1, n), c), base.F64_add(base.F64_add(l2, o), c))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	m.G0 = b + 32
	return
}
func Fn12984(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o int32
	var c float64
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87374
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn12982(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87375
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87376
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	i = Fn13842(m, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87377
	k = Fn13843(m, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87378
	c = float64(-1)
	Fn12982(m, l0, base.F64_add(base.F64_add(l1, base.F64_convert_i32_s(i)), c), base.F64_add(base.F64_add(l2, base.F64_convert_i32_s(k)), c))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return
}
func Fn13051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	_, _ = d, h
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 175168
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83081424)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 752366601109504
	Fn12995(m, c, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[4]))
		n = *(*int32)(unsafe.Add(a, _consts[5]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn13137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l int32
	var c, d, n, e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185800
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == f {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_eq(d, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185802
	if l1 == 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn19243(m, l1, c, d, n)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = k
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185804
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto a
	}
	e = float64(0)
	Fn19243(m, l1, c, e, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
b:
	return
}
func Fn13237(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var j, k, b, c, d, g, h, i, l, n, o, p, q, e, f, r int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if base.F64_le(l1, float64(0)) != 0 {
		goto c
	}
	if base.F64_ge(l1, float64(1)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107053
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 107055
	g = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h = 2
	if h < g {
		goto f
	}
	i = h
g:
	l = Fn5757(m, l1, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = l
	f = o
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = f
	m.G0 = b + 32
	return e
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
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	e = q
	f = c
	goto b
d:
	p = *(*int32)(unsafe.Add(a, _consts[110]))
	e = p
	f = c
	goto b
f:
	i = g
	goto g
a:
	return 0
}
func Fn13346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, b, h, i, j, d, e, k, c, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56654
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if i&1 != 0 {
		goto b
	}
	Fn2562(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56655
	d = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn16361(m, l1, 1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56656
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn13345(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	return
c:
	Fn7778(m, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return
}
func Fn13412(m *base.Module, l0 int32, l1 float32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, e, f, g, h, n, o int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 28708
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83100184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.F32_lt(base.F32_abs(l1), float32(2.1474836e+09)) == 0 {
		goto b
	}
	h = base.I32_trunc_sat_f32_s(l1)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28709
	Fn13411(m, c, e, d, h)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
	if base.F32_gt(l1, float32(0)) != 0 {
		goto d
	}
	f = -2147483648
e:
	if base.F32_ne(l1, l1) != 0 {
		goto f
	}
	g = f
g:
	h = g
	goto c
d:
	f = 2147483647
	goto e
f:
	g = 0
	goto g
}
func Fn13448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, c, i, j, k, e, l, n, o, p, q int32
	_ = n
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 179588
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179589
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+152))
	e = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179591
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	n = Fn4068(m, c, l1, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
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
a:
	return
}
func Fn13563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, k int32
	var l, n, o, p, q, d, r, e float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95187
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95188
	l = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	n = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	p = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	q = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83102656)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = k
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(p, base.F64_add(base.F64_mul(d, q), base.F64_mul(e, r)))
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l, base.F64_add(base.F64_mul(n, d), base.F64_mul(o, e)))
		m.G0 = b + 32
		return c
	}
b:
	return 0
}
func Fn13613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17069
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn13013(m, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17070
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17071
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+148))
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17073
	if c == 0 {
		goto b
	}
	l = Fn13023(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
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
func Fn13657(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, e, f, n, o, p int32
	_, _ = g, l
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18172
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = *(*int32)(unsafe.Add(a, _consts[113]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = c | 1
	Fn13656(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18173
	d = Fn13437(m, 12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18174
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	n = Fn13358(m, d, l0, f, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[3])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
}
func Fn13660(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, e, f, n, o, p int32
	_, _ = g, l
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18175
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = *(*int32)(unsafe.Add(a, _consts[113]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = c | 1
	Fn13656(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18176
	d = Fn13437(m, 14)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18177
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	n = Fn13358(m, d, l0, f, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[3])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
}
func Fn13840(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, q, r int32
	var e, s int64
	_ = f
	f = 0
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 212549341544452
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = Fn22911(m, 83111256)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49490
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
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
	k = Fn5600(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return c
}
func Fn13894(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o, p int32
	var q float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 396296632401923
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == f {
		goto b
	}
	d = Fn12854(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 92271
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92272
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	q = m.T0[l].(func(*base.Module, int32, int32, int32) float64)(m, l1, d, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return q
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
func Fn13895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 396313812271107
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == f {
		goto b
	}
	d = Fn12854(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 92275
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92276
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return n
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
func Fn14035(m *base.Module) {
	a := m.M
	var e, f, b, g, h, i, j, d, c, k, l, n, o, p, q, r int32
	_ = j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101761
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if h&1 != 0 {
		goto b
	}
	Fn12398(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101763
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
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
	return
c:
	l = Fn12363(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = l
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101764
	p = Fn12394(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = p
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return
}
func Fn14081(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o, e, p, f, q, r int32
	var s float32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 902252369805313
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210073
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3624(m, c, j+-1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210075
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 744 {
		f = d
		goto c
	}
	e = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	f = e
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	s = *(*float32)(unsafe.Add(a, uint32(f)+8))
	*(*float32)(unsafe.Add(a, uint32(l0)+76)) = s
	m.G0 = b + 32
	return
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
b:
	return
}
func Fn14083(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o int32
	var c, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 902471413137408
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14085(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210124
	c = base.F64_add(l2, l4)
	Fn14086(m, l0, l1, c, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210125
	d = base.F64_add(l3, l5)
	Fn14086(m, l0, l1, c, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210126
	Fn14086(m, l0, l1, l2, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210127
	Fn14086(m, l0, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210128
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
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 16
	return
}
func Fn14116(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, b, e, c, j, k, d, l, n, f, o int32
	var p, q, r, g float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto b
	}
	f = e
	g = float64(0)
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = f
	m.G0 = b + 32
	return g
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106428
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = Fn14117(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106429
	q = Fn14118(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106431
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	r = Fn14111(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		f = n
		g = base.F64_add(base.F64_add(p, q), r)
		goto c
	}
a:
	return float64(0)
}
func Fn14304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 517998825701379
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == f {
		goto b
	}
	d = Fn12854(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120607
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120608
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return n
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
func Fn14365(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var g, h, b, i, d, j, k, c, l, n int32
	var o, p, e, q, r, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, _consts[121]))
	if d == j {
		p = *(*float64)(unsafe.Add(a, uint32(l0)+64))
		e = base.F64_sub(l2, p)
	} else {
		o = *(*float64)(unsafe.Add(a, uint32(l0)+80))
		e = base.F64_sub(o, l2)
	}
	k = *(*int32)(unsafe.Add(a, _consts[122]))
	if d == k {
		r = *(*float64)(unsafe.Add(a, uint32(l0)+72))
		f = base.F64_sub(r, l1)
	} else {
		q = *(*float64)(unsafe.Add(a, uint32(l0)+56))
		f = base.F64_sub(l1, q)
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100664
	c = Fn22911(m, 83102656)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100665
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	m.G0 = b + 32
	return c
}
func Fn14482(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k int32
	var d, l, e, n float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120582
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83102656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l1 == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120585
	l = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(e, base.F64_mul(l2, base.F64_sub(n, e)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(d, base.F64_mul(l2, base.F64_sub(l, d)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = j
	m.G0 = b + 32
	return c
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
func Fn14729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, d, o, p, e, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 != 6042 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131581
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	l = Fn14756(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131583
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	o = Fn14757(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l != o {
		e = 1
		goto d
	}
b:
	e = 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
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
a:
	return 0
}
func Fn14768(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, o, p, q, d, r, e int32
	var s, t, u, v int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 131693
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn25510(m, 83162712)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131694
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn3469(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = Fn3712(m, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = v
		m.G0 = b + 32
		return t
	}
a:
	return 0
}
func Fn14798(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, o, p, q, r, s int32
	var t, e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 564637875568641
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+116))
	t = m.T0[k].(func(*base.Module, int32, int32) float64)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 131467
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+164))
	e = m.T0[p].(func(*base.Module, int32) float64)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return base.F64_add(t, base.F64_add(e, e))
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
	return float64(0)
}
func Fn14884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, o, p, q, e, r int32
	var f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162082
	c = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162083
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = float64(0)
	Fn13485(m, c, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = c
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162084
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = p
		goto c
	}
a:
	return 0
}
func Fn14913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, c, k, l, n, e, o, p int32
	var q, r float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 123486
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = Fn22911(m, 83168800)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123487
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn14914(m, d, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123488
	c = Fn13613(m, d, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 123489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+24))
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_gt(q, r) == 0 {
		e = c
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 123490
	l = Fn13479(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return e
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
func Fn14934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 131087
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn14759(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131088
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131089
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = Fn14931(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131090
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
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 131091
	Fn13485(m, d, base.F64_convert_i32_s(j), base.F64_convert_i32_s(n))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return d
}
func Fn15041(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, o, p, q, e, r, f int32
	var s, t int32
	var u float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 233358458093569
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54335
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-3955) {
		f = d
		goto c
	}
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	f = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	u = *(*float64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = b + 32
	return u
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
	return float64(0)
}
func Fn15042(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, d, i, j, c, k, l, n, o, p, q, r, f int32
	var s, t int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 233375637962753
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto b
	}
	i = Fn15043(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54339
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+116))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54340
	q = Fn15039(m, l0, o+-2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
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
func Fn15218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n, o, p, q int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188433
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188434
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
b:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188435
	o = Fn2054(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return o
c:
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if !(uint32(j+-6525) < 4294967294) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188434
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		d = l1
		goto b
	}
	c = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188434
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		d = c
		goto b
	}
	goto d
a:
	return 0
}
func Fn15447(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, e, j, k, l, c, n, o, p, f, q int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13416
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[123]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = e | 1
	Fn15448(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13417
	k = Fn1709(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13418
	c = Fn22911(m, 83201128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13419
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn15449(m, c, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = c
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return f
a:
	return 0
b:
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	f = p
	goto d
}
func Fn15495(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, e, o, p, q int32
	var r float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 155495
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 83196896)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155497
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	return 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+112))
	e = m.T0[n].(func(*base.Module, int32, float64) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155498
	r = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn15492(m, d, e, r)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return d
}
func Fn15505(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var g, h, b, i, d, j, c, k, l, n, o, e, p, f, q, r int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188199
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d = Fn22911(m, 83197408)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188201
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+112))
	e = m.T0[o].(func(*base.Module, int32, float64) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188202
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn15503(m, d, e, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return d
}
func Fn15524(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, c, k, l, n, o, e, p, f, q, r int32
	var s int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 631175508918273
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == g {
		goto a
	}
	d = Fn3477(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146959
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	c = Fn3478(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146961
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if 4294967279 < uint32(o+-5279) {
		f = c
		goto c
	}
	e = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	f = e
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.G0 = b + 32
	return r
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
func Fn15664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 220366182023168
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 82575928)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, 0)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 51309
	o = Fn25510(m, 83202696)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn22907(m, o, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = *(*int32)(unsafe.Add(a, _consts[5]))
		v = base.I32_div_s(l0-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
		w = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = w
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn15698(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, h, i, j, d, k, f, l, e, n int32
	c = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 681942022356993
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158778
	i = Fn21045(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 92 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158779
	d = Fn21045(m, l0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = d + -36
	if uint32(f) <= 27 {
		goto e
	}
f:
	if uint32(d+-91) < 4 {
		goto c
	}
	if 2 < uint32(d+-123) {
		e = c
		goto b
	}
c:
	e = 1
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	m.G0 = b + 32
	return e
e:
	if int32(1)<<(uint(f)%32)&218104945 != 0 {
		goto c
	}
	goto f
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
	return 0
}
func Fn15701(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, d, p, q int32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 681306367197185
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158630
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158631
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158632
	k = Fn21045(m, l0, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 61 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158633
	n = Fn21045(m, l0, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 33 {
		d = c
		goto b
	}
d:
	d = 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return d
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
func Fn15832(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o, p int32
	var e, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 688113890361345
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == g {
		goto b
	}
	c = Fn15823(m, l0, l1, float64(0))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	e = float64(4)
	d = Fn13583(m, c, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160218
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	f = float64(5)
	l = Fn13583(m, d, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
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
func Fn16061(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, h, d, i, j, k, l, e, n, o, p, f, q, r int32
	c = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 122592
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l0 == c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122593
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	d = Fn5912(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = Fn12477(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122595
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = Fn5923(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[125]))
	if n == p {
		f = e
		goto d
	}
b:
	f = 1
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return f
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
func Fn16077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, d, e, f, l, c, n, g, o, p, q, r, s, t int32
	var h, i int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		h = d
		i = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 168309
	f = Fn16076(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168310
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = Fn22911(m, 83224216)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 168311
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn13613(m, c, l1, 0)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = t
	i = g
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = h
	m.G0 = b + 32
	return i
a:
	return 0
}
func Fn16082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, e, l, n, o, p int32
	_ = j
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 778359743184898
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn16081(m, l1, float64(2))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	j = Fn3413(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181229
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181230
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = Fn13546(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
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
func Fn16199(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var o, p, b, q, d, g, r, s, i, t, u, v, w int32
	var e, j, k, c, x, f, l, n, h float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	e = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	if base.F64_ne(l1, l1) != 0 {
		k = l1
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), l1), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto a
	}
	c = e
g:
	x = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	f = base.F64_add(base.F64_add(l2, x), float64(1))
	if base.F64_ne(c, c) != 0 {
		n = c
		goto d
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
	h = f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188463
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188465
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == i {
		goto e
	}
	t = Fn13603(m, g, base.F64_mul(h, base.F64_convert_i32_s(s)), base.F64_mul(h, base.F64_convert_i32_s(r)))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = v
	m.G0 = b + 32
	return t
c:
	c = k
	goto g
a:
	if base.F64_ge(l1, e) != 0 {
		goto i
	}
	j = e
j:
	k = j
	goto c
i:
	j = l1
	goto j
d:
	h = n
	goto h
b:
	if base.F64_ge(c, f) != 0 {
		goto k
	}
	l = f
l:
	n = l
	goto d
k:
	l = c
	goto l
e:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn16297(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, f, e, k, l, n, o, p int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179253
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn16299(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179254
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179255
	f = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	e = Fn16279(m, l0, f, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179257
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	l = Fn12188(m, e, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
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
func Fn16298(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, f, e, k, l, n, o, p int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179258
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn16300(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179259
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179260
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	e = Fn16279(m, l0, f, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179262
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	l = Fn12188(m, e, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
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
func Fn16332(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, e, l, n, o, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 95816425406465
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	d = Fn1718(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22311
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[126]))
	k = *(*int32)(unsafe.Add(a, _consts[127]))
	e = Fn2175(m, d, j, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	p = Fn2175(m, e, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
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
func Fn16421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, d, n, o, p, q int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[130]))
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132785
	k = Fn12279(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 16
	return
}
func Fn16423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, c, n, o, p, q int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	if l1 == d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104673
	j = *(*int32)(unsafe.Add(a, _consts[131]))
	k = Fn1952(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104674
	c = Fn22911(m, 82573472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104675
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1605(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104676
	Fn22925(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return
a:
	return
}
func Fn16440(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, e, k, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146812
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn16436(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146813
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146814
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146816
	if d != 0 {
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
a:
	return 0
d:
	n = Fn18271(m, d, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return n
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
}
func Fn16975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, d, e, c, k, f, l, n, o, p, q, r, g, h int32
	var s int32
	var t float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		g = d
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136439
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = Fn16978(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136441
	if c == 0 {
		goto c
	}
	f = Fn15501(m, c, base.F64_mul(t, float64(0.5)))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = r
	h = f
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = g
	m.G0 = b + 32
	return h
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
func Fn17317(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, f, b, g, c, h, i, j, k, l, n, o, p int32
	_ = e
	d = l2
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if -1 < l3 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203783
	c = Fn22911(m, 82573472)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203785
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
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.G0 = b + 32
	return
a:
	return
}
func Fn17365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, b, h, d, c, i, f, j, k, l, n, o, p, q, r int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 670800877191170
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == e {
		goto b
	}
	c = Fn17681(m, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156184
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn17488(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156186
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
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
func Fn17387(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, e, j, k, d, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149851
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82841664)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149852
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn17386(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149853
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn7837(m, c, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn7839(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149855
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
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
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = b + 32
	return p
}
func Fn17826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, f, g, b, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, c, v int32
	d = l2
	e = l3
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 761055319949312
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177198
	l = Fn17489(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	if l4 != 0 {
		c = l4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177199
	s = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if s&1 != 0 {
		goto c
	}
	Fn12513(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	c = u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = v
	m.G0 = b + 16
	return
a:
	return
}
func Fn17879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, i, j, k, c, d, l, n, o int32
	var e, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177272
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177273
	c = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = float64(4)
	f = float64(0)
	d = Fn17821(m, e, f, e, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn17501(m, l0, l1, l1, c, d, l3, l2, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	var k float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156100
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = Fn17505(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156101
	c = Fn22911(m, 83102656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156102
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
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156103
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(base.F64_add(k, float64(13)), float64(4))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(0)
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = j
	m.G0 = b + 32
	return c
}
func Fn18005(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, d, c, i, e, j, k, l, n, o, p int32
	var q float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 87623
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87624
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn17681(m, l1, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87626
	if c == e {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+132))
	q = m.T0[l].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return q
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
func Fn18298(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, c, f, j, k, d, l, n, o, e, p, q int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 351147936186369
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	f = c
c:
	j = Fn21045(m, f, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 32 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81760
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = Fn21045(m, d, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 9 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81761
	Fn18140(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81758
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		f = e
		goto c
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
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return
a:
	return
}
func Fn18455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 142129
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142130
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142131
	h = Fn12311(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 142132
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142133
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	j = Fn18269(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return d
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142134
	l = Fn12311(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto d
	}
b:
	return 0
}
func Fn18463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	var n, o, p, q float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169548
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn18479(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169549
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	o = *(*float64)(unsafe.Add(a, uint32(c)+16))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169550
	if l1 == d {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	q = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169551
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = Fn13583(m, l1, base.F64_add(q, o), base.F64_add(n, p))
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = k
		m.G0 = b + 32
		return i
	}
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
func Fn18633(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, d, e, f, c, l, n, o, g, p, q, r, s, t int32
	var u, h, i, v int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		h = d
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168269
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	g = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = u
	i = g
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = h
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
func Fn18844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, b, h, c, i, j, k, f, l, d, n, o, p, q, r int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 741706492280834
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+152))
	f = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn18845(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = Fn13584(m, d, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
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
func Fn18845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, d, j, k, l, n, o, p, q, e, r int32
	var f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 172696
	d = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172697
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = float64(0)
	Fn13485(m, d, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = d
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = p
		goto c
	}
a:
	return 0
}
func Fn19067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, d, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168843
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if h&1 != 0 {
		goto c
	}
	Fn19065(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168845
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == j {
		goto b
	}
	d = Fn18001(m, c, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168846
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168847
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = Fn17680(m, l1, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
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
func Fn19308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, n, e, o, f, g, p, q int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 42782169235460
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	c = Fn22911(m, 83347544)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9963
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	e = Fn1706(m, d, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9964
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn19199(m, c, e, f, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return c
}
func Fn19352(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var c, t int32
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if l0 == d {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26253
	g = *(*int32)(unsafe.Add(a, _consts[137]))
	h = Fn1952(m, l0, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26254
	j = *(*int32)(unsafe.Add(a, _consts[139]))
	k = Fn2169(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = 0
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26255
	n = *(*int32)(unsafe.Add(a, _consts[138]))
	o = Fn1952(m, l0, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26256
	q = *(*int32)(unsafe.Add(a, _consts[140]))
	r = Fn1952(m, l0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = base.B2i32(r == 0)
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn19491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, k, l, n, e, o, p, f, q, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54339926228993
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto b
	}
	c = Fn19492(m, d, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12653
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12654
	l = Fn1709(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 < l {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12656
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	o = Fn19491(m, e, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return f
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
func Fn19590(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _, _ = e, i, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13696
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, 1, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[143])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, e, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28361
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83235008)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28362
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = *(*int32)(unsafe.Add(a, _consts[144]))
	d = Fn19575(m, j, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn16322(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn16327(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28365
	if n != 0 {
		goto b
	}
	e = 89435048
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return p
a:
	return 0
b:
	e = 89435044
	goto c
}
func Fn19635(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _ = e, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13473
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13474
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, i, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[146])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19652(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _ = e, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13481
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13482
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, i, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[148])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19653(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _ = e, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13486
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13487
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, i, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[150])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19654(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _, _ = e, i, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13517
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13518
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, 1, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[152])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19655(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _ = e, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13522
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13523
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, i, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[154])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19656(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _, _ = e, i, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13550
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13551
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, 1, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[156])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19657(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _, _ = e, i, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13563
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13564
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, 1, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[158])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19658(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _, _ = e, i, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13584
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13585
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, 2, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[160])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19660(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _, _ = e, i, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13653
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13654
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, 1, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[162])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19661(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _ = e, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13661
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13662
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, i, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[164])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19662(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _ = e, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13666
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13667
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, i, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[166])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19663(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _, _ = e, i, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13682
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13683
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, 1, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[168])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19664(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _ = e, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13704
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13705
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, i, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[170])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19665(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _, _ = e, i, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13717
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13718
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, 1, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[172])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19666(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	_, _ = e, n
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13725
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83380360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 64549063491585
	Fn19698(m, c, k, i, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[174])) = c
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn19746(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, f, d, g, e, n, o, c, p, h, q, r, i, j int32
	var s int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 64609193033729
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == k {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != 0 {
		i = f
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15045
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	n = Fn1741(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15047
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = n*31 + p + 961
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = r
	j = h
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = i
	m.G0 = b + 32
	return j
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
func Fn19913(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, b, h, c, i, f, j, k, l, n, o, d, p, q, r int32
	var s, t int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15356
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn4163(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = 0
	if c == f {
		d = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-1) < 2 {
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
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	m.G0 = b + 32
	return
a:
	return
}
func Fn20187(m *base.Module) {
	a := m.M
	var j, k, b, l, e, n, o, p, f, q, r, s, c, t, u, v int32
	var w int32
	var x, d float64
	var g, h, i int64
	_ = v
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14585
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = Fn22911(m, 83380360)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14586
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = *(*int32)(unsafe.Add(a, _consts[176]))
	Fn19744(m, e, o, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14587
	f = Fn22911(m, 82678352)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14588
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	r = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 64987150155776
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	x = Fn2111(m)
	a = m.M
	d = base.F64_add(base.F64_mul(x, float64(2.81474976710656e+14)), float64(-1))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == r {
		goto b
	}
	i = base.I64_trunc_sat_f64_s(d)
c:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[3])) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = i&281474976710655 ^ 25214903917
	m.G0 = c + 16
	v = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = f
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = w
	m.G0 = b + 32
	return
a:
	return
b:
	if base.F64_gt(d, float64(0)) != 0 {
		goto d
	}
	g = int64(-9223372036854775807 - 1)
e:
	if base.F64_ne(d, d) != 0 {
		goto f
	}
	h = g
g:
	i = h
	goto c
d:
	g = 9223372036854775807
	goto e
f:
	h = 0
	goto g
}
func Fn20328(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, i, b, j, d, c, k, l, n, o, p, g, q, h, r, s int32
	var e, t, u int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 250834680020993
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn3606(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58403
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-3725) {
		h = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		e = l
		goto b
	}
	h = g
d:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = *(*int32)(unsafe.Add(a, _consts[179]))
	e = base.B2i32(r == s)
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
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
func Fn20340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	_, _ = d, i
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48382
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48383
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48384
	i = Fn1586(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48385
	k = Fn1573(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(l0-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = r
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, d, i, e, f, j, c, k, l, n, o, p int32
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
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if 999 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, _consts[3])) = f
		j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
		m.G0 = b + 32
		return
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17382
	c = Fn22911(m, 83355544)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17383
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, _consts[180]))
	Fn19355(m, c, l, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17384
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
	return
}
func Fn20556(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, e, c, i, j, k, l, d, n, o, p int32
	var q float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 692365907984385
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = Fn20553(m, l0, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+152))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161207
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	q = *(*float64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return base.F64_add(q, float64(5))
a:
	return float64(0)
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
func Fn20616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q int32
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164363
	if l4 != 0 {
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
	j = Fn17649(m, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = q
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn20885(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n int32
	var o, p, q float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 757009460756481
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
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
	o = Fn20863(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176256
	c = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = Fn20865(m, l0, l1, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 176257
	d = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = Fn20865(m, l0, l1, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = n
		m.G0 = b + 32
		return base.F64_add(q, base.F64_add(base.F64_add(o, p), base.F64_convert_i32_s(k)))
	}
a:
	return float64(0)
}
func Fn21006(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o, p int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52568
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[183]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = e | 1
	Fn21004(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52569
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52570
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn1707(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52572
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = Fn21007(m, c, 0, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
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
func Fn21020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, p, q, r, e int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192075232444417
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+100))
	d = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44722
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-1403) < 2 {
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.G0 = b + 32
	return e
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
a:
	return 0
}
func Fn21118(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k, l, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105548
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if h&1 != 0 {
		goto b
	}
	Fn4157(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105549
	c = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105550
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	d = Fn2188(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105551
	l = Fn21116(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return l
}
func Fn21167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o, p, q, r int32
	_, _ = d, p
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41832
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn9313(m, l0, l1, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41833
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41834
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41836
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
	return
b:
	p = Fn3482(m, c, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return
}
func Fn21277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	var l, n float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169368
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn21273(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169369
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83102656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169370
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
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169371
	n = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_mul(n, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = l
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = k
	m.G0 = b + 32
	return d
}
func Fn21329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, i, c, j, g, k, d, l, n, o, p, q, r, e int32
	var s, t int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182420145963009
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = j + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k <= g {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42474
	d = Fn3618(m, c, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42475
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-1) < 2 {
		e = d
		goto a
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.G0 = b + 32
	return e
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
b:
	return 0
}
func Fn21353(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, _consts[186]))
	if h != i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32211
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	j = Fn4073(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	m.G0 = b + 32
	return j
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32207
	d = Fn22911(m, 82587408)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32208
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[187]))
	Fn1605(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32209
	Fn22925(m, d)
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
func Fn21601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, b, j, e, f, g, k, h, l, n, o, p, q, r, s int32
	var t, c, u int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if l1|l2 == d {
		c = 1
		goto a
	}
	e = 0
	if l1 == e {
		c = e
		goto a
	}
	f = 0
	if l2 == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = g + k<<3
	l = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(l+-4542) < 4294967290 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94131
	n = *(*int32)(unsafe.Add(a, uint32(h)+80))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = u
	m.G0 = b + 16
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 94132
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(g+q<<3)+80))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto a
	}
c:
	return 0
}
func Fn21815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, c, p, q, r, d, f, g, h int32
	var s int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193281
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193282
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
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-7811) < 4294967294 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = o
	f = l1
	g = e
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = g
	h = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.G0 = b + 32
	return base.B2i32(h < d) - base.B2i32(d < h)
d:
	c = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193282
	if c == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = q
	f = c
	g = r
	goto e
a:
	return 0
}
func Fn21934(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e, j, k, l, n, o int32
	var p float32
	_, _ = f, j
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 211393
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 83472760)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211394
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 907921726636032
	Fn21872(m, c, e, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
		o = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		p = *(*float32)(unsafe.Add(a, uint32(l0)+32))
		*(*float32)(unsafe.Add(a, uint32(c)+32)) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn22373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 197604
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[188]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197605
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197606
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn22543(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197607
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197608
	k = Fn21890(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = n
		m.G0 = b + 32
		return k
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
func Fn22374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 197609
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[188]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197610
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn22543(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197612
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197613
	k = Fn21890(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = n
		m.G0 = b + 32
		return k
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
func Fn22375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 197614
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[188]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = e | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197615
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197616
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn22543(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197617
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197618
	k = Fn21890(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = n
		m.G0 = b + 32
		return k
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
func Fn22501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, d, l, c, n, o, p int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199233
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[188]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = f | 1
	Fn22516(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199234
	k = *(*int32)(unsafe.Add(a, _consts[189]))
	d = Fn22523(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199236
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	c = Fn21890(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return c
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
func Fn22502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, d, l, c, n, o, p int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199238
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[188]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = f | 1
	Fn22516(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199239
	k = *(*int32)(unsafe.Add(a, _consts[190]))
	d = Fn22523(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199241
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	c = Fn21890(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = o
	m.G0 = b + 32
	return c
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
func Fn22542(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 893155629072384
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	f = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(f)
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 207955
	k = *(*int32)(unsafe.Add(a, _consts[191]))
	l = Fn1714(m, k, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(o)
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 207956
	p = *(*int32)(unsafe.Add(a, _consts[192]))
	q = Fn1714(m, p, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(s)
	goto b
a:
	return
}
func Fn22551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float32, l5 int32, l6 int32, l7 int32, l8 float32, l9 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k, l, n, o int32
	_ = e
	c = l5
	d = l9
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 893894363447296
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208127
	Fn22241(m, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208128
	Fn22241(m, l7)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
		*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
		*(*float32)(unsafe.Add(a, uint32(l0)+32)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l7
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l6
		*(*uint8)(unsafe.Add(a, uint32(l0)+49)) = uint8(d)
		*(*float32)(unsafe.Add(a, uint32(l0)+36)) = l8
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = o
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn22637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v float32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 206878
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83483616)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206880
	q = *(*float32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = Fn22243(m, h, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206881
	s = *(*float32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = Fn22243(m, j, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 206882
	u = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = Fn22243(m, l, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn22110(m, c, base.F32_mul(q, r), base.F32_mul(s, t), base.F32_mul(u, v))
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn22642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, e, o, p, q int32
	var r, s float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 207041
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 83503736)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207043
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
	return 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207044
	r = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	s = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	Fn22610(m, d, e, r, s)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return d
}
func Fn22672(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	var o, p float32
	_ = k
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209070
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209071
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209072
	o = Fn21867(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209073
	d = *(*int32)(unsafe.Add(a, _consts[193]))
	if d&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = d | 1
	Fn22242(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	p = *(*float32)(unsafe.Add(a, _consts[194]))
	m.G0 = b + 32
	return base.F32_mul(o, p)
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
	return float32(0)
}
func Fn22936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120854
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[195]))
	if d&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = d | 1
	Fn22935(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120855
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120856
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i <= l1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32((l0+15)&-4+l1<<2)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = k
	m.G0 = b + 32
	return j
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn23026(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, c, l, n, e, o, p, q int32
	var r int64
	_, _ = f, o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93685
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = Fn23027(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93686
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = Fn23025(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93687
	k = *(*int32)(unsafe.Add(a, _consts[196]))
	c = Fn22908(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[196]))
	if e == n {
		goto b
	}
	base.MemoryFill(m, c, int32(0), e)
b:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(83523096-p) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(r)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn23149(m *base.Module) {
	a := m.M
	var v, i, j, k, l, n, d, b, w, o, c, x, y, p, q, r int32
	var e, f, s, g, h, z, A, t, u int32
	var B, C int64
	v = 0
	B = *(*int64)(unsafe.Add(a, _consts[197]))
	C = base.I64_div_s(B, int64(2048))
	i = base.I32_wrap_i64(C)
	j = 1
	k = i + j
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = i + -2
	if n < j {
		f = v
		s = l
		goto b
	}
	d = 0
	b = l
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	o = 16843009
	if w&o == o {
		goto d
	}
	c = 0
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	if x&1 != 0 {
		goto f
	}
	Fn23154(m, d+c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	p = c + 1
	if p != 4 {
		c = p
		goto e
	}
d:
	q = 4
	r = b + q
	e = d + q
	if e < n {
		d = e
		b = r
		goto c
	}
	f = e
	s = r
b:
	if k <= f {
		goto g
	}
	g = f
	h = s
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z&1 != 0 {
		goto i
	}
	Fn23154(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	t = 1
	u = g + t
	if k != u {
		g = u
		h = h + t
		goto h
	}
g:
	return
a:
	return
}
func Fn23172(m *base.Module) {
	a := m.M
	var g, s, h, i, j, k, l, c, d, b, n, t, u, v, o, w int32
	var e, f, p, q, r int32
	_ = u
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, _consts[198])) = g
	h = *(*int32)(unsafe.Add(a, _consts[199]))
	i = *(*int32)(unsafe.Add(a, _consts[200]))
	j = i + s<<2
	if uint32(h) < uint32(j) {
		r = g
	} else {
		k = 0
		l = h
		c = i
		d = j
		for {
			b = *(*int32)(unsafe.Add(a, uint32(d+4)))
			n = *(*int32)(unsafe.Add(a, uint32(d+8)))
			if uint32(n) <= uint32(b) {
				e = k
				f = l
				p = c
			} else {
				t = *(*int32)(unsafe.Add(a, _consts[201]))
				if uint32(b) < uint32(t) {
				} else {
					*(*int32)(unsafe.Add(a, _consts[201])) = b
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = 0
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = n - b
				*(*int32)(unsafe.Add(a, uint32(c))) = b
				u = 0
				v = *(*int32)(unsafe.Add(a, _consts[198]))
				o = v + 1
				*(*int32)(unsafe.Add(a, _consts[198])) = o
				w = *(*int32)(unsafe.Add(a, _consts[199]))
				e = o
				f = w
				p = c + 4
			}
			q = d + 12
			if uint32(q) <= uint32(f) {
				k = e
				l = f
				c = p
				d = q
				continue
			}
			break
			break
		}
		r = e
	}
	*(*int32)(unsafe.Add(a, _consts[202])) = r
	return
}
func Fn23228(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 155559420493824
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[203]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[204]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[205]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23232(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144611548856320
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[206]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[207]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[203]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23236(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 155623845003264
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[208]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[207]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[209]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23252(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 155580895330304
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[210]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[211]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[212]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23267(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 155649614807040
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[208]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[213]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[214]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23295(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 164716290768896
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[215]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[203]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[216]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23304(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144564304216064
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[217]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[218]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[219]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23338(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144521354543104
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[220]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[219]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[221]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23342(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 155636729905152
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[220]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[219]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[221]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23416(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 155662499708928
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[222]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[223]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[224]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23426(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 155563715461120
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[203]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[225]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[205]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23447(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144525649510400
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82571160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 6)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = (d + 15) & -4
		k = *(*int32)(unsafe.Add(a, _consts[220]))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		p = *(*int32)(unsafe.Add(a, _consts[5]))
		q = base.I32_div_s(d-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
		r = *(*int32)(unsafe.Add(a, _consts[219]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[221]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[3])) = u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		m.G0 = b + 16
		return d
	}
a:
	return 0
}
func Fn23474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o, p, q, r int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 144474109902850
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = int32(*(*uint8)(unsafe.Add(a, _consts[226])))
	if h&1 != 0 {
		goto b
	}
	Fn24614(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33639
	d = Fn24226(m, l2, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33641
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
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
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return p
}
func Fn23738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, c, k, l, n, o, e, p, f, q, g, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32931
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l0 == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32933
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	c = Fn4067(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		g = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 738 {
		f = c
		goto d
	}
	e = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	f = e
d:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = q
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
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
b:
	return 0
}
func Fn23753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q, r int32
	var s int32
	_ = q
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33250
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83643472)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33251
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 83643880)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33252
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33254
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
	return
b:
	q = Fn4068(m, l1, l2, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.G0 = b + 32
	return
}
func Fn23906(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, e, q, r int32
	var s int32
	_, _ = f, q
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 19676
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn23905(m, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19677
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19678
	k = Fn25510(m, 82571160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = Fn22907(m, k, n+o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19679
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = Fn23907(m, l0, c, d, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.G0 = b + 32
	return
}
func Fn23914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19763
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = Fn25510(m, 82571160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, l3+1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < j {
		goto b
	}
	Fn22930(m)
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
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765
	Fn1608(m, l1, l2, c, 1, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = r
	m.G0 = b + 32
	return c
}
func Fn24415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, e, k, f, l, n, o, p, q, r int32
	var s, t int32
	_ = r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 28272
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83643472)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28273
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn23464(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
	r = Fn3462(m, d, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	m.G0 = b + 32
	return l0
}
func Fn24449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, i, d, e, j, k, l, n, o, f, p, g, q, r int32
	c = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150405459738626
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 144177757159424
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	e = Fn24119(m, l1, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35021
	if d == k {
		goto b
	}
	n = Fn4078(m, d, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		g = c
		goto c
	}
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + f
	g = f
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	m.G0 = b + 48
	return g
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
func Fn24490(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, c, k, l, n, o, f, p, e, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97658966376449
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn3618(m, d, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-2437) < 2 {
		e = c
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
	e = f
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q == 9 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + 1
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.G0 = b + 32
	return e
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
func Fn24754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, d, e, h, i, j, k, c, l, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 469100623036418
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == h {
		*(*int32)(unsafe.Add(a, _consts[3])) = d
		i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		m.G0 = b + 32
		return j - i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109222
	c = Fn22911(m, 82573472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109223
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1610(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109224
	Fn22925(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
func Fn24981(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k int32
	var l, n, o, p, q float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112312
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[227]))
	if d&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[227])) = d | 1
	Fn24793(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112313
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112314
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 == 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112315
	n = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	p = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	q = Fn24982(m, base.F64_sub(l, n), base.F64_sub(o, p))
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[3])) = j
		m.G0 = b + 32
		return q
	}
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
func Fn24985(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, c, d, j, k, l int32
	var n, o, p, q, e, f float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112326
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[227]))
	if d&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[227])) = d | 1
	Fn24793(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112327
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112328
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 == 0 {
		goto b
	}
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[3])) = k
	o = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	q = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	m.G0 = b + 32
	e = base.F64_sub(n, q)
	f = base.F64_sub(p, o)
	return base.F64_add(base.F64_mul(e, e), base.F64_mul(f, f))
a:
	return float64(0)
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
func Fn25086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, u, c, f, j, k, l, g, n, e, h, v, b, w, x, o int32
	var p, q, i, y, z, d int32
	var r, s int64
	_ = y
	t = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[228]))
	if f == t {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	j = base.I32_wrap_i64(r)
	k = int32(1) << (uint(j) % 32)
	Fn86(m, f-k, int32(int64(k)+int64(base.I32_wrap_i64(int64(uint64(r)>>5)))), j)
	a = m.M
c:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[229])) = l
	*(*int32)(unsafe.Add(a, _consts[228])) = l
	g = -1
	if l1 < 1 {
		d = g
		goto a
	}
	if l2 < 1 {
		d = g
		goto a
	}
	n = l2 * l1
	e = n << 2
	h = Fn84(m, e+16, 4)
	a = m.M
	if h == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(e)<<5 | 4
	b = h + 16
e:
	if b == 0 {
		d = g
		goto a
	}
	if n == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, e)
b:
	w = Fn25497(m, b, l1, l2, l1<<2, l3, c+12, c+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	if b == 0 {
		goto g
	}
	s = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	o = base.I32_wrap_i64(s)
	p = int32(1) << (uint(o) % 32)
	Fn86(m, b-p, int32(int64(p)+int64(base.I32_wrap_i64(int64(uint64(s)>>5)))), o)
	a = m.M
g:
	q = -1
	if w != 0 {
		d = q
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i < 0 {
		d = q
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[228])) = z
	*(*int32)(unsafe.Add(a, _consts[229])) = i
	d = i
a:
	m.G0 = c + 16
	return d
d:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[230])) = 48
	b = v
	goto e
f:
	return 0
}
func Fn25091(m *base.Module) {
	a := m.M
	var v, d, w, x, e, l, y, z, g, h, A, b, B, C, D, E int32
	var f, F, n, i, j, o, G, c, H, p, q, I, J, r, k, s int32
	var t int32
	var u int64
	_, _ = E, G
	v = m.G0
	d = v - 16
	m.G0 = d
	w = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	if w&1 != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	if x&1 != 0 {
		goto b
	}
	e = 3
i:
	l = Fn28(m, e, d+8)
	a = m.M
	if l == 0 {
		goto j
	}
	if l != 8 {
		goto c
	}
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[231])) = uint8(y)
b:
	m.G0 = d + 16
	return
d:
	Fn36(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn36(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = Fn84(m, g+17, 4)
	a = m.M
	if h == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(g+1)<<5 | 4
	b = h + 16
l:
	if b == 0 {
		goto d
	}
	B = Fn29(m, e, b, g)
	a = m.M
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b+C))) = uint8(D)
	switch e + 2 {
	case 0, 1:
		goto f
	default:
	}
	if b == 0 {
		goto f
	}
	E = 0
	f = *(*int32)(unsafe.Add(a, _consts[232]))
	F = *(*int32)(unsafe.Add(a, _consts[233]))
	if f != F {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[234]))
	if f != 0 {
		goto m
	}
	i = 4
n:
	j = Fn90(m, 8, i)
	a = m.M
	if j != 0 {
		goto o
	}
	k = -1
h:
	if k != 0 {
		goto d
	}
	if b == 0 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	s = base.I32_wrap_i64(u)
	t = int32(1) << (uint(s) % 32)
	Fn86(m, b-t, int32(int64(t)+int64(base.I32_wrap_i64(int64(uint64(u)>>5)))), s)
	a = m.M
e:
	e = e + 1
	goto i
k:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[230])) = 48
	b = A
	goto l
f:
	Fn22901(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = b
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch H + -46 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	q = Fn55(m, c)
	a = m.M
	if q != 0 {
		goto s
	}
	k = -1
	goto h
o:
	o = f << 3
	if o == 0 {
		goto t
	}
	base.MemoryCopy(m, j, n, o)
t:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[233])) = i
	*(*int32)(unsafe.Add(a, _consts[234])) = j
	Fn88(m, n)
	a = m.M
	goto g
m:
	i = f << 1
	goto n
p:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if p == 0 {
		c = c + 1
		goto a
	}
	if p != 47 {
		goto r
	}
	c = c + 2
	goto a
q:
	c = c + 1
	goto a
s:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[232])) = f + 1
	J = *(*int32)(unsafe.Add(a, _consts[234]))
	r = J + f<<3
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	k = I
	goto h
}
func Fn25152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, f, b, n, z, d, c, A, e, o, B, C, p, D, E, q int32
	var r, F, G, s, t, g, h, u, i, j, k, v, H, I, w, x int32
	var y int32
	l = l0 ^ -1
	if uint32(l2) < 4 {
		h = l
		u = l1
		i = l2
	} else {
		f = l
		b = l1
		n = l2
		for {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			d = 255
			c = 2
			A = *(*int32)(unsafe.Add(a, uint32((z^f)&d<<(uint(c)%32))+uint32(_consts[235])))
			e = 8
			o = A ^ int32(uint32(f)>>(uint(e)%32))
			B = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
			C = *(*int32)(unsafe.Add(a, uint32((B^o)&d<<(uint(c)%32))+uint32(_consts[235])))
			p = int32(uint32(o)>>(uint(e)%32)) ^ C
			D = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
			E = *(*int32)(unsafe.Add(a, uint32((D^p)&d<<(uint(c)%32))+uint32(_consts[235])))
			q = int32(uint32(p)>>(uint(e)%32)) ^ E
			r = 3
			F = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
			G = *(*int32)(unsafe.Add(a, uint32((F^q)&d<<(uint(c)%32))+uint32(_consts[235])))
			s = int32(uint32(q)>>(uint(e)%32)) ^ G
			t = b + 4
			g = n + -4
			if uint32(r) < uint32(g) {
				f = s
				b = t
				n = g
				continue
			}
			break
			break
		}
		h = s
		u = t
		i = g
	}
	if i == 0 {
		y = h
	} else {
		j = h
		k = u
		v = i
		for {
			H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			I = *(*int32)(unsafe.Add(a, uint32((H^j)&255<<2)+uint32(_consts[235])))
			w = I ^ int32(uint32(j)>>8)
			x = v + -1
			if x != 0 {
				j = w
				k = k + 1
				v = x
				continue
			}
			break
			break
		}
		y = w
	}
	return y ^ -1
}
func Fn25188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, r, e, d, i, j, s, k, l, t, n, u, f, g, v, o int32
	var c, w, x, y, z, p, h, A, B, C, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = r
	d = l1
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == e {
		q = d
		goto b
	}
	j = i - e
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	k = s << 2
	l = b + 84 + k
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	f = t - (n + u)
	if uint32(j) < uint32(f) {
		goto c
	}
	g = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = v - d
	if uint32(g) < uint32(o) {
		goto e
	}
	c = o
f:
	if c == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	x = *(*int32)(unsafe.Add(a, uint32(b+20+k)))
	base.MemoryCopy(m, w+d, x+n, c)
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + y
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = z + c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	h = c + d
	if c != f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	B = A + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(B)
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h != C {
		e = p
		d = h
		goto a
	}
	q = h
b:
	return q - l1
c:
	g = j
	goto d
e:
	c = g
	goto f
}
func Fn25216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	r := m.M
	var c, a, g, h, i, f, j, d, k, l, b, n, e, o, p, q int32
	if l3 == 255 {
		f = l2
	} else {
		c = 8
		a = 16711935
		g = int32(uint32(l2)>>(uint(c)%32)) & a * l3
		h = 8388736
		i = l2 & a * l3
		f = (g+int32(uint32(g)>>(uint(c)%32))&a+h)&-16711936 | int32(uint32(i+int32(uint32(i)>>(uint(c)%32))&a+h)>>(uint(c)%32))&a
	}
	if l1 < 1 {
	} else {
		j = int32(uint32(f^-1) >> 24)
		d = l0
		k = l1
		for {
			l = *(*int32)(unsafe.Add(r, uint32(d)))
			b = 16711935
			n = l & b * j
			e = 8
			o = 8388736
			p = int32(uint32(l)>>(uint(e)%32)) & b * j
			*(*int32)(unsafe.Add(r, uint32(d))) = int32(uint32(n+int32(uint32(n)>>(uint(e)%32))&b+o)>>(uint(e)%32))&b + f + (p+int32(uint32(p)>>(uint(e)%32))&b+o)&-16711936
			q = k + -1
			if q != 0 {
				d = d + 4
				k = q
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var f, g, n, h, i, c, j, p, q, r, k, d, s, b, t, o int32
	var u, e, l int32
	f = l4
	g = l5
	n = l6
	h = l8
	i = l9
	if l3 == 0 {
		b = l0 + l1*14
		if l2 == 0 {
			o = 0
			*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(o)
			*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(g)
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
			u = 2
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(u)
			e = l1
			l = o
		} else {
			*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
			*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(g)
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
			t = 3
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
			e = l1
			l = i
		}
	} else {
		if l2 == 0 {
			k = l1
		} else {
			c = l0 + l1*14
			*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
			*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(h)
			j = 1
			p = int32(uint32(i+l7) >> (uint(j) % 32))
			*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(p)
			q = int32(uint32(h+n) >> (uint(j) % 32))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(q)
			r = 3
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(r)
			k = l1 + j
		}
		d = l0 + k*14
		*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(n)
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(g)
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
		s = 3
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(s)
		e = k
		l = l7
	}
	*(*uint16)(unsafe.Add(a, uint32(l0+e*14)+6)) = uint16(l)
	return e + 1
}
func Fn25409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, g, j, T, v, d, e, c, U, k, b, l, w, n, o int32
	var x, p, y, z, h, A, B, C, D, E, F, G, H, q, i, V int32
	var I, W, r, f, X, Y, Z, J, K, L, N, O, aa, ab, ac, ad int32
	var ae, af int32
	var s, P, Q, R, S int64
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == t {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g < 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < g {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = u
	K = g
	L = T
	N = 0
e:
	O = K << 4
	if O == 0 {
		goto f
	}
	base.MemoryCopy(m, L+N<<4, J, O)
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + ab
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = af
	return
d:
	if j != 0 {
		goto g
	}
	v = 8
h:
	d = v
i:
	if d < g {
		d = d << 1
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = d << 4
	if c != 0 {
		goto j
	}
	Fn88(m, e)
	a = m.M
	f = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = Z
	K = Y
	L = f
	N = X
	goto e
g:
	v = j
	goto h
j:
	if e == 0 {
		U = Fn83(m, c)
		a = m.M
		f = U
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	k = base.I32_wrap_i64(s)
	b = int32(1) << (uint(k) % 32)
	l = int32(int64(b) + int64(c))
	w = l + 4
	if uint32(w) < uint32(l) {
		goto k
	}
	n = w
l:
	if uint32(b) < uint32(n) {
		goto m
	}
	o = b
n:
	x = e - b
	p = base.I32_wrap_i64(int64(uint64(s) >> 5))
	y = int32(int64(b) + int64(p))
	z = y + 4
	if uint32(b) < uint32(z) {
		goto o
	}
	h = b
p:
	if 32768 < uint32(h) {
		goto q
	}
	A = base.I32_clz(o + -1)
	if A == 0 {
		goto b
	}
	P = 1
	B = 32
	Q = 65535
	if base.I32_wrap_i64(P<<(uint(base.I64_extend_i32_u(B-base.I32_clz(h+-1))&Q)%64)) != base.I32_wrap_i64(P<<(uint(base.I64_extend_i32_u(B-A)&Q)%64)) {
		goto b
	}
r:
	r = int32(int64(x) + int64(b))
s:
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = s&31 | base.I64_extend_i32_u(c)<<5
	f = r
	goto a
k:
	n = -1
	goto l
m:
	o = n
	goto n
b:
	G = Fn84(m, l, k)
	a = m.M
	if G == 0 {
		goto t
	}
	H = int32(int64(G) + int64(b))
	if uint32(c) < uint32(p) {
		goto u
	}
	q = p
v:
	if q == 0 {
		goto w
	}
	i = 0
x:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+i))))
	*(*uint8)(unsafe.Add(a, uint32(H+i))) = uint8(V)
	I = i + 1
	if uint32(I) < uint32(q) {
		i = I
		goto x
	}
w:
	Fn86(m, x, y, k)
	a = m.M
	r = H
	goto s
q:
	R = 1
	C = 32
	D = 65539
	E = 16
	F = -1
	S = 65535
	if base.I32_wrap_i64(R<<(uint(base.I64_extend_i32_u(C-base.I32_clz(int32(uint32(h+D)>>(uint(E)%32))+F))&S)%64)) == base.I32_wrap_i64(R<<(uint(base.I64_extend_i32_u(C-base.I32_clz(int32(uint32(o+D)>>(uint(E)%32))+F))&S)%64)) {
		goto r
	}
	goto b
o:
	h = z
	goto p
t:
	W = 0
	*(*int32)(unsafe.Add(a, _consts[230])) = 48
	f = W
	goto a
u:
	q = c
	goto v
}
func Fn25421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var d, e, h, a, i, f, b, j, k, l, g, u, v, w, n, o int32
	var p, q, r, s, t int32
	if l3 < 1 {
	} else {
		d = l0
		e = l1
		h = 0
		for {
			if l2 < 1 {
			} else {
				a = e
				i = l2
				f = d
				for {
					b = int32(*(*uint8)(unsafe.Add(c, uint32(a+3))))
					if b != 0 {
						j = int32(*(*uint8)(unsafe.Add(c, uint32(a+2))))
						k = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
						l = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
						if b == 255 {
							n = j
							o = k
							p = l
						} else {
							g = 255
							u = base.I32_div_u_s(j*b, g)
							v = base.I32_div_u_s(k*b, g)
							w = base.I32_div_u_s(l*b, g)
							n = u
							o = v
							p = w
						}
						q = p<<16 | b<<24 | o<<8 | n
					} else {
						q = 0
					}
					*(*int32)(unsafe.Add(c, uint32(f))) = q
					r = 4
					s = i + -1
					if s != 0 {
						a = a + r
						i = s
						f = f + r
						continue
					}
					break
					break
				}
			}
			t = h + 1
			if t != l3 {
				d = d + l4
				e = e + l4
				h = t
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25596(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, g, h, i, j, k, l, n int32
	_, _, _, _, _, _ = e, g, i, k, l, n
	b = *(*int32)(unsafe.Add(a, _consts[236]))
	if b < 1 {
		goto b
	}
	e = 0
	c = b + -1
	*(*int32)(unsafe.Add(a, _consts[236])) = c
	f = *(*int32)(unsafe.Add(a, _consts[237]))
	d = f<<6 | l0&63
	*(*int32)(unsafe.Add(a, _consts[237])) = d
	if c != 0 {
		goto a
	}
	g = Fn25592(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return
a:
	return
b:
	if l0&128 != 0 {
		goto d
	}
	i = Fn25592(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
c:
	return
d:
	if l0&224 == 192 {
		k = 0
		*(*int32)(unsafe.Add(a, _consts[236])) = 1
		*(*int32)(unsafe.Add(a, _consts[237])) = l0 & 31
		return
	}
	if l0&240 == 224 {
		l = 0
		*(*int32)(unsafe.Add(a, _consts[236])) = 2
		*(*int32)(unsafe.Add(a, _consts[237])) = l0 & 15
		return
	}
	if l0&248 != 240 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[236])) = 3
	*(*int32)(unsafe.Add(a, _consts[237])) = l0 & 7
	goto a
}
