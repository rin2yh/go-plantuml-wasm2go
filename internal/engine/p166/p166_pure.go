package p166

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p165"
	"math"
	"unsafe"
)

func Fn56(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, n, v, o, w, k, e, h, b, p, x, d, f, y, g int32
	var q, z, A, B, C, l, i, D, E, r int32
	var s, t, j int64
	u = m.G0
	c = u - 32
	m.G0 = c
	n = c + 16
	v = Fn49(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	o = c + 8
	w = Fn49(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = 0
	s = 0
	x = m.G0
	d = x - 1024
	m.G0 = d
	if uint32(e) < uint32(b) {
		i = p
		j = s
		goto a
	}
	if 1 < uint32(b) {
		goto d
	}
	if b != 0 {
		goto e
	}
	l = p
b:
	i = l
	j = 4294967296
a:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = j | base.I64_extend_i32_u(i)
	m.G0 = d + 1024
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 32
	if D&1 != 0 {
		goto f
	}
	r = 0
g:
	return r
c:
	i = 0
	j = s
	goto a
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Fn48(m, d, k, e, C)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(d)))
	i = base.I32_wrap_i64(t)
	j = t & -4294967296
	goto a
d:
	if uint32(e) < 52 {
		goto h
	}
	if 5 <= uint32(b) {
		goto i
	}
h:
	f = 0
j:
	if uint32(e-b) < uint32(f) {
		goto c
	}
	y = Fn42(m, k+f, b, h, b)
	a = m.M
	if y&1 != 0 {
		l = f
		goto b
	}
	f = f + 1
	goto j
i:
	Fn43(m, h, b, d)
	a = m.M
	g = 0
k:
	if uint32(e-b) < uint32(g) {
		goto c
	}
	q = k + g
	z = Fn42(m, q, b, h, b)
	a = m.M
	if z&1 != 0 {
		l = g
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q+b+-1))))
	B = *(*int32)(unsafe.Add(a, uint32(d+A<<2)))
	g = B + g
	goto k
f:
	r = l0 + E
	goto g
}
func Fn68(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e int32
	c = l1 + -48
	if uint32(c&255) <= 9 {
		a = c
		goto a
	}
	if uint32((l1+-65)&255) < 26 {
		goto b
	}
	if 26 <= uint32((l1+-97)&255) {
		goto c
	}
	a = l1 + -87
a:
	d = 255
	if uint32(a&d) < uint32(l2&d) {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	return
b:
	a = l1 + -55
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	return
d:
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(a)
	e = 0
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(e)
	return
}
func Fn135(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 749029411520512
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn137(m, l0, base.I32_extend8_s(l1))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174398
	Fn137(m, l0, l1<<16>>24)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, b, f, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 749038001455104
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn137(m, l0, l1<<(uint(c)%32)>>24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174400
	Fn137(m, l0, base.I32_extend8_s(l1))
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 519321675628546
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = Fn438(m, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return f
}
func Fn668(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521202871304193
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+96))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn695(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, _consts[5])) = b
	*(*int32)(unsafe.Add(a, _consts[6])) = b
	*(*int32)(unsafe.Add(a, _consts[7])) = b
	*(*int32)(unsafe.Add(a, _consts[8])) = b
	*(*int32)(unsafe.Add(a, _consts[9])) = b
	Fn25600(m, 82528208, 9)
	a = m.M
	return
}
func Fn778(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 629560601214976
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83716808)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, b, d, h, i, j, e, f int32
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l1 == c {
		e = d
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129053
	h = Fn24955(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	e = j
	f = base.B2i32(h != 0)
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return f
b:
	return 0
}
func Fn884(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 619012161536000
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn24889(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_mul(h, float64(0.5))
}
func Fn963(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 626579893911552
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83716808)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn1268(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 661047006461952
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83716808)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn1288(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 657894500466688
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83716808)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn1386(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521361785094145
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+24))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1390(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521336015290369
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+28))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1394(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521348900192257
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+32))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1398(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521323130388481
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+36))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k int32
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn25522(m, 82563144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l1 == g {
		c = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113219
	i = Fn25017(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn1643(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 118279104364544
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82738944)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn1663(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10960756539393
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = Fn3638(m, c, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return h
}
func Fn1708(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 270582939649
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		i = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return base.B2i32(i == h)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1709(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 266287972353
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1722(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46110768889857
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn1719(m, b, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn1756(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 219116346540032
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22907(m, 82491528, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn1806(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 747100971204608
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22907(m, 82491528, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn1841(m *base.Module, l0 int32) int32 {
	var l, e, a, b, f, g, c, d, h, i, j, k, n int32
	l = base.I32_rem_s(l0, int32(1000000000))
	if l != 0 {
		e = base.I32_rem_s(l0, int32(100000000))
		if e != 0 {
			a = 0
		} else {
			a = 8
		}
		if e != 0 {
			b = 1
		} else {
			b = 100000000
		}
		f = b * 10000
		g = base.I32_rem_s(l0, f)
		if g != 0 {
			c = a
		} else {
			c = a | 4
		}
		if g != 0 {
			d = b
		} else {
			d = f
		}
		h = d * 100
		i = base.I32_rem_s(l0, h)
		if i != 0 {
			j = c
		} else {
			j = c | 2
		}
		if i != 0 {
			k = d
		} else {
			k = h
		}
		n = base.I32_rem_s(l0, k*10)
		return j | base.B2i32(n == 0)
	}
	return 9
}
func Fn1922(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 56856777064448
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	*(*int32)(unsafe.Add(b, _consts[0])) = a + 16
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = 56861072031744
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a
	f = Fn1923(m, l0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.G0 = a + 32
	return base.B2i32(f == 9)
}
func Fn1941(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2134598746112
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82583664)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn1944(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2074469203968
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn25522(m, f+g<<3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return h
}
func Fn1970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174335
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82575416)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174336
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174337
	Fn22925(m, c)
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
}
func Fn1971(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174338
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82575416)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174339
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174340
	Fn22925(m, c)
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
}
func Fn1980(m *base.Module, l0 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 91985314578432
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82585616)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn1982(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12433930321921
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Fn1842(m, l0, f, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn2002(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 6820408066049
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		m.G0 = b + 32
		return c
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2022(m *base.Module, l0 float32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17997
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82586896)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*float32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return c
}
func Fn2024(m *base.Module, l0 int32, l1 float32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12425340387329
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Fn1840(m, l0, f, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn2053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 7451768258560
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn2050(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn2054(m, f)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return h
	}
a:
	return 0
}
func Fn2066(m *base.Module, l0 int32) int32 {
	var k, a, b, c, d, e, f, g, h, i, j, l, n int32
	if l0 != 0 {
		k = 16
		a = l0 << (uint(k) % 32)
		if a != 0 {
			b = k
		} else {
			b = 0
		}
		if a != 0 {
			c = a
		} else {
			c = l0
		}
		d = c << 8
		if d != 0 {
			e = b | 8
		} else {
			e = b
		}
		if d != 0 {
			f = d
		} else {
			f = c
		}
		g = f << 4
		if g != 0 {
			h = e | 4
		} else {
			h = e
		}
		if g != 0 {
			i = g
		} else {
			i = f
		}
		j = i << 2
		if j != 0 {
			l = h | 2
		} else {
			l = h
		}
		if j != 0 {
			n = j
		} else {
			n = i
		}
		return 31 - (l | base.B2i32(n&2147483644 != 0))
	}
	return 32
}
func Fn2076(m *base.Module, l0 int64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 89253715378176
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82588000)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn2205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18339510353920
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1850(m, l0, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return f
}
func Fn2207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18348100288512
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1848(m, l0, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return f
}
func Fn2218(m *base.Module, l0 int32) {
	b := m.M
	var d, e, a, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 12382390714368
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	c = 16
	*(*int32)(unsafe.Add(b, _consts[0])) = a + c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = 12618613915648
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a
	Fn1571(m, l0, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.G0 = a + 32
	return
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12575664242688
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1850(m, l0, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return f
}
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12584254177280
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1848(m, l0, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return f
}
func Fn2267(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 212540751609856
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82571160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn2412(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = b
	*(*int32)(unsafe.Add(a, _consts[19])) = b
	*(*int32)(unsafe.Add(a, _consts[20])) = b
	*(*int32)(unsafe.Add(a, _consts[21])) = b
	*(*int32)(unsafe.Add(a, _consts[22])) = b
	*(*int32)(unsafe.Add(a, _consts[23])) = b
	*(*int32)(unsafe.Add(a, _consts[24])) = b
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	*(*int32)(unsafe.Add(a, _consts[26])) = b
	Fn25600(m, 82596528, 9)
	a = m.M
	return
}
func Fn2494(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34733400522753
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+28)))
		m.G0 = b + 32
		return g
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
func Fn2659(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 689183337218049
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3430(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn2676(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 689033013362689
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3430(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 688809675063296
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if l3 < l2 {
		c = l2
	} else {
		c = l3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return
}
func Fn2844(m *base.Module, l0 int64) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	var j int64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 240591183020032
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	j = Fn2109(m, l0, 86400)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn2845(m, j, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 16
		return g
	}
a:
	return 0
}
func Fn2846(m *base.Module, l0 int64) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	var j int64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 240599772954624
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	j = Fn2109(m, l0, 3600)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn2845(m, j, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 16
		return g
	}
a:
	return 0
}
func Fn2895(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o int32
	var p, d, e, c, f, g int64
	_ = h
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 235007725535232
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	p = Fn2897(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = p + 3
	e = 0
	c = base.I64_extend_i32_s(int32(7))
	f = base.I64_rem_s(d, c)
	if f != e {
		goto b
	}
	g = e
c:
	l = Fn2837(m, base.I32_wrap_i64((d^c)>>63&g+f)+1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 16
		return l
	}
a:
	return 0
b:
	g = c
	goto c
}
func Fn2902(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	var j int64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 235561776316416
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	j = Fn2109(m, l1, 7)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn2906(m, l0, j)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 16
		return g
	}
a:
	return 0
}
func Fn2919(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 235789409583105
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn2920(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn2953(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 227577432113153
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2954(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 227581727080449
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = int32(*(*int8)(unsafe.Add(a, uint32(c)+9)))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2955(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 227586022047745
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = int32(*(*int8)(unsafe.Add(a, uint32(c)+10)))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 216230128517120
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		m.G0 = b + 16
		return h - g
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
func Fn3058(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 218566590726145
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3097(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 225670466633729
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		g = *(*int32)(unsafe.Add(a, _consts[28]))
		m.G0 = b + 32
		return g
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
func Fn3233(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 239788024135680
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82637704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn3263(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 239298397863936
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82639112)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn3309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 240986320011264
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	*(*int32)(unsafe.Add(b, _consts[0])) = a + 16
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = 240964845174784
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a
	f = Fn3372(m, 1, 4)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.G0 = a + 32
	return f
}
func Fn3383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 11652246274048
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn3385(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c == 0 {
		d = e
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)+12))
		d = i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return d
}
func Fn3393(m *base.Module, l0 int32) {
	b := m.M
	var d, e, a, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 11583526797312
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	c = 16
	*(*int32)(unsafe.Add(b, _consts[0])) = a + c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = 11587821764608
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a
	Fn3392(m, l0, c, float32(0.75))
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.G0 = a + 32
	return
}
func Fn3488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3367
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3368
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3369
	Fn22925(m, c)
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
}
func Fn3489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3370
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3371
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3372
	Fn22925(m, c)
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
func Fn3490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3373
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3374
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3375
	Fn22925(m, c)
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
}
func Fn3540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2802
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2803
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2804
	Fn22925(m, c)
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
}
func Fn3585(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 57466662420481
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 != 0 {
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
	g = Fn4121(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 32
		return g
	}
b:
	return 0
}
func Fn3595(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39487929319425
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 != 0 {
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
	g = Fn1948(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 32
		return g
	}
b:
	return 0
}
func Fn3654(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 65511136165889
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3704(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17656610553856
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82681104)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn3705(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17660905521152
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82681616)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn3707(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17699560226817
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3706(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
}
func Fn3731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7970
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82571680)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7971
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7972
	Fn22925(m, c)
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
}
func Fn3739(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7985
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82670264)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7986
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7987
	Fn22925(m, c)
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
}
func Fn3743(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7988
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82670264)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7990
	Fn22925(m, c)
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
}
func Fn3744(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7991
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82587408)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7992
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7993
	Fn22925(m, c)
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
func Fn3745(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7994
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82670264)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7995
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7996
	Fn22925(m, c)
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
}
func Fn3759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 16003048144896
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82657728)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn3760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 16007343112192
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82657984)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn3761(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 16011638079488
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82658240)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn3763(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 16020228014080
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82658752)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn3766(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 165120017694720
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82659080)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn3832(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 411277478330369
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+28))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3841(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 540959720865793
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+28))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 11579231830016
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 82664856)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return h
	}
a:
	return 0
}
func Fn3918(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 11647951306752
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82665112)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn3924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 11875584573440
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn3925(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c == 0 {
		d = e
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)+12))
		d = i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return d
}
func Fn3931(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 251444565377025
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3936(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183210419945473
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3951(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 172915383336961
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3966(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34437047779329
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		i = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return base.B2i32(i == h)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3969(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34467112550401
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 55675661058048
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn4004(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c == 0 {
		d = e
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)+12))
		d = i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return d
}
func Fn4016(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 692035195502593
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4021(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181019986624513
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4057(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, c, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15655155793920
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn3393(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c)
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 float32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h int32
	_ = d
	c = l3
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15659450761216
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn3392(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c)
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn4064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15753940041728
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 82672392)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return h
	}
a:
	return 0
}
func Fn4071(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15882789060608
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82672648)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return c
}
func Fn4084(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73353746448385
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4106(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 255245611433985
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4111(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 251667903676417
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4163(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15972983373824
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	g = Fn4162(m, l0, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn4226(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 437085936812033
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 != 0 {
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
	g = Fn4227(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 32
		return g
	}
b:
	return 0
}
func Fn4230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 437176131125249
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 != 0 {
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
	Fn4231(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 32
		return l1
	}
b:
	return 0
}
func Fn4239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 349730596978688
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4240(m, l0, l1, f, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn4248(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7976
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7978
	Fn22925(m, c)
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
func Fn4249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7979
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7981
	Fn22925(m, c)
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
}
func Fn4250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7982
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7983
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7984
	Fn22925(m, c)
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
func Fn4253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7967
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7968
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7969
	Fn22925(m, c)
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
}
func Fn4265(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 69763153788928
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82681360)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return c
}
func Fn4267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 69767448756225
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3990(m, l1, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn4272(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17278
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17280
	Fn22925(m, c)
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
func Fn4282(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, i, j, k int32
	b = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, _consts[34]))
	f = *(*int32)(unsafe.Add(a, _consts[35]))
	c = 2048
	g = base.I32_div_s(l0-f, c)
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	h = *(*int32)(unsafe.Add(a, _consts[31]))
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	j = *(*int32)(unsafe.Add(a, _consts[35]))
	k = base.I32_div_s(l0-j, c)
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	return
}
func Fn4305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, c, h, i int32
	d = 0
	j = m.G0
	b = j - 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == d {
		i = d
	} else {
		if l1 != 0 {
			g = 20
		} else {
			g = 16
		}
		c = f
		for {
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33803
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
			h = *(*int32)(unsafe.Add(a, uint32(c+g)))
			if h != 0 {
				c = h
				continue
			}
			break
			break
		}
		i = c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	return i
}
func Fn4326(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 428964153655297
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		i = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return base.B2i32(i == h)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4341(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 213322435657729
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		i = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return base.B2i32(i == h)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4348(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 213395450101760
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82571160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn4482(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18635863097344
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82690192)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn4709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 167727062843392
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4668(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return
}
func Fn4734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, b, h, i, d, e, j int32
	_ = f
	c = l1
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 166563126706176
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn4814(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 38782
	if 25 < uint32(c+-97) {
		if uint32(c+-65) < 26 {
			d = c | 32
		} else {
			d = c
		}
		e = d
	} else {
		e = (c + 96) & 95
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(e)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return
}
func Fn4960(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17549236371457
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4983(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148008867987457
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4973(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return c
}
func Fn5105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3768
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82720912)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return c
}
func Fn5215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17995912970240
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn5216(m, l0, l2, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		c = i
	} else {
		c = -1
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return c
}
func Fn5296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251770982891520
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = Fn1923(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return f ^ base.B2i32(g == h)
}
func Fn5299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251775277858816
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = Fn1923(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return f ^ int32(uint32(g)>>(uint(h)%32))&1
}
func Fn5395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 183171765239808
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82739456)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn5396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 183176060207104
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82740240)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn5511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, b, d, h, i, j, e, f int32
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l1 == c {
		e = d
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96135
	h = Fn5512(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	e = j
	f = h
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return f
b:
	return 0
}
func Fn5530(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73018738999297
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 413549516029952
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn5532(m, l0, l1, l2, l3, l4, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return f
}
func Fn5534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 413596760670208
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn5525(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c == 0 {
		d = e
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)+20))
		d = i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return d
}
func Fn5546(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 415688409743361
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+20))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 212639535857664
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn5599(m, l0, l1, l2, float64(1))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return
}
func Fn5659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15650860826625
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.G0 = b + 32
		return base.B2i32(10000 < g)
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
func Fn5662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15960098471937
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.G0 = b + 32
		return base.B2i32(10000 < g)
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
func Fn5771(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 178120883699713
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn12477(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn5826(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 451023105687553
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5827(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 451027400654849
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+64))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5834(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 571320844681216
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82760912)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn5835(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 571325139648512
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82761168)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn5836(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 571329434615808
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82761424)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn5837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 571333729583104
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82761680)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn5841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 591610270187520
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		m.G0 = b + 16
		return base.B2i32(h == g)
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
func Fn5842(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 591614565154817
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5846(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 591700464500737
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+28))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5890(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = b
	*(*int32)(unsafe.Add(a, _consts[39])) = b
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	*(*int32)(unsafe.Add(a, _consts[41])) = b
	*(*int32)(unsafe.Add(a, _consts[42])) = b
	*(*int32)(unsafe.Add(a, _consts[43])) = b
	*(*int32)(unsafe.Add(a, _consts[44])) = b
	*(*int32)(unsafe.Add(a, _consts[45])) = b
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	Fn25600(m, 82764480, 9)
	a = m.M
	return
}
func Fn5908(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452367430451201
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+28))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5909(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452371725418497
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+32))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5912(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452491984502785
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5913(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452496279470081
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+48))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, d, c, g int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452500574437377
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
		m.G0 = b + 32
		return
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5915(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452504869404673
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5916(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452509164371969
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5917(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452513459339265
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+20))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5918(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452517754306561
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+24))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6005(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 383832637308928
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	g = Fn15447(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn6045(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 416435734052865
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+36))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6046(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 416440029020161
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+40))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6206(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 698567840759809
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678725091852288
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return 1
}
func Fn6240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678746566688768
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return 1
}
func Fn6256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678798106296320
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return 1
}
func Fn6279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678772336492544
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return 1
}
func Fn6295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 677797378916352
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return 1
}
func Fn6310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678703617015808
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return 1
}
func Fn6316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678652077408256
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return 1
}
func Fn6323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678673552244736
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6196(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return 1
}
func Fn6351(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 528852208058369
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6726(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) {
	a := m.M
	var b, d, e, f, c, g, h, i, j int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, _consts[34]))
	f = *(*int32)(unsafe.Add(a, _consts[35]))
	c = 2048
	g = base.I32_div_s(l0-f, c)
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[34]))
	i = *(*int32)(unsafe.Add(a, _consts[35]))
	j = base.I32_div_s(l0-i, c)
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	return
}
func Fn6727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, c, h, i, j, k int32
	var d int64
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, _consts[34]))
	g = *(*int32)(unsafe.Add(a, _consts[35]))
	c = 2048
	h = base.I32_div_s(l0-g, c)
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(b)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	j = *(*int32)(unsafe.Add(a, _consts[35]))
	k = base.I32_div_s(l0-j, c)
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	return
}
func Fn6728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, g, c, h, i, j, k int32
	var d int64
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, _consts[34]))
	g = *(*int32)(unsafe.Add(a, _consts[35]))
	c = 2048
	h = base.I32_div_s(l0-g, c)
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(b)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	j = *(*int32)(unsafe.Add(a, _consts[35]))
	k = base.I32_div_s(l0-j, c)
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	return
}
func Fn6731(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 819660148703232
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn13485(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l5
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return
}
func Fn6779(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 900710476546049
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3705(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn6790(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 900843620532225
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3705(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn6812(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 835242290053121
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3705(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn6830(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 833769116270593
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3705(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn6898(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 831552913145857
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, d, e int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 782311113097216
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if l1 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		m.G0 = b + 16
		return base.B2i32(e < d) - base.B2i32(d < e)
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7009(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var e, f, b, c, d, g int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 782757789696001
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		m.G0 = b + 32
		return float64(-6)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return float64(0)
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7086(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 895728314482689
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+28))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7225(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var e, f, b, c, d, g int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 834018224373761
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		m.G0 = b + 32
		return float64(-6)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return float64(0)
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7310(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 870366532599809
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+28))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7360(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 825226426318849
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3705(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn7369(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var e, f, b, c, d, g int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 825797656969217
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		m.G0 = b + 32
		return float64(-6)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return float64(0)
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188652
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188653
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188654
	Fn22925(m, c)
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
func Fn7604(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 901161448112129
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3705(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn7614(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d != 0 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201540
	i = Fn6603(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k
	f = i
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return f
b:
	return 0
}
func Fn7633(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var g, h, c, i, j, k int32
	var b, d, e, f float64
	_ = g
	g = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	b = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	if base.F64_ne(b, b) != 0 {
		e = b
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), b), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto a
	}
	f = l1
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = f
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = c + 32
	return
b:
	f = e
	goto c
a:
	if base.F64_ge(b, l1) != 0 {
		goto d
	}
	d = l1
e:
	e = d
	goto b
d:
	d = b
	goto e
}
func Fn7739(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 903665414045697
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3705(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn7755(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15770
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82838352)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return c
}
func Fn7824(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 533447823065088
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn7813(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	if g != 0 {
		c = 9492
	} else {
		c = 96
	}
	return c
}
func Fn7881(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 533323269013504
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn7813(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	if g != 0 {
		c = 9474
	} else {
		c = 124
	}
	return c
}
func Fn7983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 426790900203520
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82848032)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn8545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184359
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184360
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184361
	Fn22925(m, c)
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
}
func Fn8554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184356
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184358
	Fn22925(m, c)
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
}
func Fn8638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 212265873702912
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82878160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return c
}
func Fn8679(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 257440339722241
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn15562(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn8742(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 316667938734081
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn15562(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn9052(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193694435115009
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn15562(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn9330(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 45079976738817
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3852(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn9352(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 378571302371329
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9428(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110213
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110214
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110215
	Fn22925(m, c)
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
func Fn9430(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110216
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110217
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110218
	Fn22925(m, c)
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
}
func Fn9431(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110219
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110220
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110221
	Fn22925(m, c)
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
}
func Fn9433(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110228
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110229
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110230
	Fn22925(m, c)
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
}
func Fn9434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110231
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110233
	Fn22925(m, c)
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
}
func Fn9435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110234
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110236
	Fn22925(m, c)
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
}
func Fn9461(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110073
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110074
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110075
	Fn22925(m, c)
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
func Fn9465(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110100
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110101
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110102
	Fn22925(m, c)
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
}
func Fn9466(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110103
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110104
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110105
	Fn22925(m, c)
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
}
func Fn9471(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114376
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114377
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114378
	Fn22925(m, c)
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
func Fn9474(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114386
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114388
	Fn22925(m, c)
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
}
func Fn9475(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114389
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114390
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114391
	Fn22925(m, c)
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
}
func Fn9635(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 446655123947520
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn9636(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103996
	i = Fn9628(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn9669(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 470638221328385
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135154
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135156
	Fn22925(m, c)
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
}
func Fn9716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 580516369661952
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = Fn9711(m, l0, a, l2, l3, l4, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.G0 = a + 16
	return f
}
func Fn9863(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 754591394168832
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82932728)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn9871(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 827154866634752
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82933000)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn9906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 582479169716224
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = Fn9711(m, l0, a, l2, l3, l4, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.G0 = a + 16
	return f
}
func Fn9946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135682
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135683
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135684
	Fn22925(m, c)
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
}
func Fn10038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135810
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135811
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135812
	Fn22925(m, c)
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
}
func Fn10197(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 299161652035584
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	g = Fn10196(m, l0, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn10204(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 452019538100225
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162940
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162941
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162942
	Fn22925(m, c)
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
func Fn10351(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163170
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163171
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163172
	Fn22925(m, c)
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
func Fn10358(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163217
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163218
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163219
	Fn22925(m, c)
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
func Fn10365(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186440
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186441
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186442
	Fn22925(m, c)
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
func Fn10369(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4624633867356078080
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, _consts[34]))
	e = *(*int32)(unsafe.Add(a, _consts[35]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	return
}
func Fn10374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163603
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163605
	Fn22925(m, c)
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
func Fn10377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4626322717216342016
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4627448617123184640
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, _consts[34]))
	e = *(*int32)(unsafe.Add(a, _consts[35]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	return
}
func Fn10385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163458
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163459
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163460
	Fn22925(m, c)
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
func Fn10396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163034
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163035
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163036
	Fn22925(m, c)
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
func Fn10406(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163125
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163126
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163127
	Fn22925(m, c)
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
func Fn10682(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 758873476562944
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82973928)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return c
}
func Fn10764(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 419201692991489
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10774(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 419064254038017
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158179
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158180
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158181
	Fn22925(m, c)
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
func Fn11032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158182
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158183
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158184
	Fn22925(m, c)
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
func Fn11033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158185
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158186
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158187
	Fn22925(m, c)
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
func Fn11034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158188
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158189
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158190
	Fn22925(m, c)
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
func Fn11035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158191
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158193
	Fn22925(m, c)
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
func Fn11036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158194
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158195
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158196
	Fn22925(m, c)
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
func Fn11037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158197
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158198
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158199
	Fn22925(m, c)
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
func Fn11038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158200
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158201
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158202
	Fn22925(m, c)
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
func Fn11039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158203
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158204
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158205
	Fn22925(m, c)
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
func Fn11040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158206
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158207
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158208
	Fn22925(m, c)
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
func Fn11041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158209
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158210
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158211
	Fn22925(m, c)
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
func Fn11063(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158112
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158114
	Fn22925(m, c)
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
}
func Fn11064(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158115
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158117
	Fn22925(m, c)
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
}
func Fn11065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158118
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158120
	Fn22925(m, c)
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
func Fn11066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158121
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158123
	Fn22925(m, c)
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
func Fn11067(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158124
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158126
	Fn22925(m, c)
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
func Fn11068(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158127
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158129
	Fn22925(m, c)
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
func Fn11069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158130
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158131
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158132
	Fn22925(m, c)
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
func Fn11070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158133
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158135
	Fn22925(m, c)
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
func Fn11071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158136
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158137
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158138
	Fn22925(m, c)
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
func Fn11072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158139
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158141
	Fn22925(m, c)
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
func Fn11073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158142
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158144
	Fn22925(m, c)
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
func Fn11074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158145
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158147
	Fn22925(m, c)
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
func Fn11075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158148
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158150
	Fn22925(m, c)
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
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160677
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160678
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160679
	Fn22925(m, c)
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
}
func Fn11201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 160681
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160682
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 160683
	Fn22925(m, c)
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
}
func Fn11210(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 664186627555329
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11211(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 664190922522625
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11285(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var c, d, a, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 672965540708352
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	h = Fn11286(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[0])) = g
	m.G0 = a + 16
	return base.F64_add(h, float64(0))
}
func Fn11295(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 673502411620352
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn11296(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(0))
}
func Fn11343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l1
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 547981992394753
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = a + 12
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn11327(m, a, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.G0 = a + 32
	return f
}
func Fn11364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l1
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 385043818086401
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = a + 12
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn11362(m, a, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.G0 = a + 32
	return f
}
func Fn11455(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 371768074174464
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83007904)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn11470(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 371394412019712
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83008944)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn11487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 371287037837313
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = Fn11483(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return f
}
func Fn11488(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 371291332804608
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83010240)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn11505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 368744417198081
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = Fn10689(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return f
}
func Fn11506(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 368748712165376
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83010768)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn11517(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 370307785293824
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83013080)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn11546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 371858268487681
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = Fn10689(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return f
}
func Fn11547(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 371862563454976
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83014136)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn11566(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 369951303008256
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83020808)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn11649(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 368821726609408
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83021928)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn11661(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 372004297375744
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83022448)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn11679(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 798812377448448
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83023320)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn11745(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 801260508807168
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25522(m, 82620832)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn3850(m, f)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, _consts[59])) = h
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn11792(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j int32
	var c, d, e int64
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 455842058993664
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = Fn11793(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	d = 86400000
	e = base.I64_div_s(c, d)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return base.I32_wrap_i64(e - base.I64_extend_i32_u(base.B2i32(d^c < 0)&base.B2i32(e*d != c)))
}
func Fn11798(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 456134116769793
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11880(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191048735260673
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11942(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56126632624129
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11990(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97607426768897
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12062(m *base.Module, l0 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52624
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83039216)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return c
}
func Fn12063(m *base.Module, l0 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52622
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83039216)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return c
}
func Fn12149(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 398023209254913
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		i = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return base.B2i32(i == h)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12150(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 398027504222209
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12186(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, c, h, i int32
	var d int64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52620
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83039216)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return c
}
func Fn12282(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 381887017123840
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	g = Fn12283(m, l0, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12321(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 94639604367360
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83047784)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn12334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22068
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22069
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22070
	Fn22925(m, c)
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
}
func Fn12335(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 22071
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22072
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 22073
	Fn22925(m, c)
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
}
func Fn12371(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 110187385978880
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83054976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn12375(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110565343100929
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		i = *(*int32)(unsafe.Add(a, uint32(c)+20))
		m.G0 = b + 32
		return base.B2i32(i == h)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12386(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110561048133633
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn12263(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return base.B2i32(g < 128)
}
func Fn12420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 528624574791680
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83057224)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn12462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h int32
	var c float64
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 486435111043072
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = float64(0)
	Fn12458(m, l0, l1, l2, l3, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn12588(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113454
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113456
	Fn22925(m, c)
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
}
func Fn12598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 698168408801281
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12599(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162556
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162557
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162558
	Fn22925(m, c)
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
}
func Fn12708(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 793525272707072
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[62]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12716(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 793400718655488
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12733(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 793697071398912
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[64]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12739(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 795092935770112
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[62]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12747(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 793890344927232
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[65]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12753(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 794676323942400
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[66]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12759(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 794568949760000
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[67]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12765(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 795208899887104
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[68]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12776(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 794040668782592
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[69]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12782(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 793271869636608
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[64]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12790(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 794976971653120
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[64]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12811(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 795604036878336
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12818(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 795316274069504
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[71]))
	g = Fn3705(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn12898(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = b
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int32)(unsafe.Add(a, _consts[77])) = b
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	*(*int32)(unsafe.Add(a, _consts[79])) = b
	*(*int32)(unsafe.Add(a, _consts[80])) = b
	Fn25600(m, 83077648, 9)
	a = m.M
	return
}
func Fn12928(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 182572
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182574
	Fn22925(m, c)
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
}
func Fn12936(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109749299314689
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn12883(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn12937(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109745004347393
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn12883(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn12941(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 783157221654529
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3704(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn12947(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 783676912697345
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3704(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn12957(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 243511760781312
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83078664)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn12969(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 672115137183745
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12970(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 672119432151041
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12971(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 672123727118337
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+24))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12972(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 672128022085633
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+20))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12979(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 374753076445185
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn12978(m, l0, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
}
func Fn12988(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 375332897030144
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83079280)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn13026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101582
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101584
	Fn22925(m, c)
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
func Fn13035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, e, f, c, g, h, i, j int32
	b = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, _consts[34]))
	f = *(*int32)(unsafe.Add(a, _consts[35]))
	c = 2048
	g = base.I32_div_s(l0-f, c)
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[34]))
	i = *(*int32)(unsafe.Add(a, _consts[35]))
	j = base.I32_div_s(l0-i, c)
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	return
}
func Fn13291(m *base.Module, l0 int64) int32 {
	a := m.M
	var d, e, b, f, g, h, i int32
	var c int64
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 458801291460608
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = l0 >> 63
	g = Fn2084(m, l0^c-c, 36)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn13349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[34]))
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l9
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l11
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l10
	return
}
func Fn13363(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109753594281985
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn12883(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn13385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 155731219185665
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.G0 = b + 32
		return base.B2i32(200 < g)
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
func Fn13407(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var d, e, b, c, f, g int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48565
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		m.G0 = b + 32
		return base.F64_div(base.F64_convert_i32_s(g), float64(4.5))
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13425(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 117926917046273
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13446(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = b
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	*(*int32)(unsafe.Add(a, _consts[87])) = b
	*(*int32)(unsafe.Add(a, _consts[88])) = b
	*(*int32)(unsafe.Add(a, _consts[89])) = b
	*(*int32)(unsafe.Add(a, _consts[90])) = b
	*(*int32)(unsafe.Add(a, _consts[91])) = b
	*(*int32)(unsafe.Add(a, _consts[92])) = b
	*(*int32)(unsafe.Add(a, _consts[93])) = b
	Fn25600(m, 83101584, 9)
	a = m.M
	return
}
func Fn13572(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137465
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83104688)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	base.MemoryFill(m, c+8, h, int32(64))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return c
}
func Fn13748(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73242077298688
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83114224)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn13749(m *base.Module, l0 float64, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73246372265984
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83114752)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn13753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73345156513792
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83115264)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn13777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 821640128626689
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13779(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 821653013528577
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13825(m *base.Module, l0 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92308
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83119296)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return c
}
func Fn13861(m *base.Module, l0 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92310
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83119296)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return c
}
func Fn13910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 428818124767232
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83121112)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn13925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 615258360119296
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83122168)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn13932(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 592138551164928
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83120600)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn13944(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50931
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50932
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50933
	Fn22925(m, c)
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
}
func Fn13945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50934
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50936
	Fn22925(m, c)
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
}
func Fn14111(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i, j float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 685377996193792
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = Fn14119(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159578
	j = Fn14120(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 16
		return base.F64_add(i, j)
	}
a:
	return float64(0)
}
func Fn14191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 420069276385280
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83135976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn14251(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var e, f, b, g, c, h, i int32
	var j, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 453703165280256
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn14250(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return float64(0)
	}
	if c == 0 {
		d = l1
	} else {
		j = *(*float64)(unsafe.Add(a, uint32(c)+8))
		d = j
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return d
}
func Fn14291(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = b
	*(*int32)(unsafe.Add(a, _consts[96])) = b
	*(*int32)(unsafe.Add(a, _consts[97])) = b
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	*(*int32)(unsafe.Add(a, _consts[100])) = b
	*(*int32)(unsafe.Add(a, _consts[101])) = b
	*(*int32)(unsafe.Add(a, _consts[102])) = b
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	Fn25600(m, 83140432, 9)
	a = m.M
	return
}
func Fn14526(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 209396835549185
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3712(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn14546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 175548198289408
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return
}
func Fn15004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 274482769952768
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn15005(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	if g != 0 {
		c = 89438004
	} else {
		c = 89438012
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = b + 16
	return j
}
func Fn15037(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 233281148682241
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15060(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 214778429571072
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83173592)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn15124(m *base.Module, l0 float64) float32 {
	a := m.M
	var e, f, b, c, g, h, i, d int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 388312288198656
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	g = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if g&1 != 0 {
		d = c
		goto a
	}
	Fn15127(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	d = i
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 16
	return base.F32_neg(base.F32_demote_f64(l0))
b:
	return float32(0)
}
func Fn15180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 426795195170816
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83179624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn15303(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 449906414190593
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15319(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 587173568970752
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82571160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn15343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 95077691031552
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83195264)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return c
}
func Fn15351(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113365661777921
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
	Fn15338(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn15386(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94948842012673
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
	Fn1638(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn15500(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 471145027469313
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn15488(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
}
func Fn15526(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 631351602577409
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn15488(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
}
func Fn15528(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146992
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146993
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146994
	Fn22925(m, c)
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
}
func Fn15529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146995
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146996
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146997
	Fn22925(m, c)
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
func Fn15530(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 631355897544704
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83198448)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn15537(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169201
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169202
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169203
	Fn22925(m, c)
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
}
func Fn15546(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146938
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146939
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146940
	Fn22925(m, c)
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
}
func Fn15639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25846
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25848
	Fn22925(m, c)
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
}
func Fn15640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25849
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25850
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25851
	Fn22925(m, c)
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
}
func Fn15645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26115
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26117
	Fn22925(m, c)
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
}
func Fn15652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 26100
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26101
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 26102
	Fn22925(m, c)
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
}
func Fn15661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93632
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93633
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93634
	Fn22925(m, c)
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
}
func Fn15802(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106072
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106073
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106074
	Fn22925(m, c)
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
}
func Fn15803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106075
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106076
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106077
	Fn22925(m, c)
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
}
func Fn16073(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 528598804987904
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82571160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn16486(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, j, k, d, e int32
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if h != 0 {
		d = c
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150151
	i = Fn16478(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	d = k
	e = base.B2i32(i != 0)
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 16
	return e
b:
	return 0
}
func Fn16592(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = b
	*(*int32)(unsafe.Add(a, _consts[109])) = b
	*(*int32)(unsafe.Add(a, _consts[110])) = b
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	*(*int32)(unsafe.Add(a, _consts[112])) = b
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	*(*int32)(unsafe.Add(a, _consts[114])) = b
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*int32)(unsafe.Add(a, _consts[116])) = b
	Fn25600(m, 83247712, 9)
	a = m.M
	return
}
func Fn16618(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 248455268139009
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		i = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return base.B2i32(i == h)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16981(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 642428323233793
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn16968(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn16982(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 642432618201089
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn16967(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn17071(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 640199235207169
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn17062(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn17147(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 639451910897665
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn17144(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn17291(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 650515746652161
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return base.F64_convert_i32_s(h)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return float64(0)
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17343(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 832948777517057
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+96))
		m.G0 = b + 32
		return base.F64_convert_i32_s(h)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return float64(0)
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17367(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 670818057060353
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn17365(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn17370(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 651056912531457
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17371(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 651061207498753
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17391(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, d, k int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 643691043618816
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn17390(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != c {
		d = c
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		d = j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 16
	return d
}
func Fn17399(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 644193554792448
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17400(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_mul(h, float64(0.5))
}
func Fn17415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 649132767182848
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83272096)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn17491(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 670822352027649
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn17365(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn17685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 187080185479168
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[119]))
	g = Fn17684(m, l0, l1, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn17695(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 187793150050304
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	g = Fn17694(m, l0, f, 10)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn17696(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, d int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 187797445017600
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = *(*int32)(unsafe.Add(a, _consts[121]))
	c = Fn17694(m, l0, h, 96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	if c < 1 {
		d = 96
	} else {
		d = c
	}
	return d
}
func Fn17703(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188523294490624
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[122]))
	g = *(*int32)(unsafe.Add(a, _consts[123]))
	h = Fn17684(m, l0, f, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return h
}
func Fn17707(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188080912859136
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[124]))
	g = *(*int32)(unsafe.Add(a, _consts[125]))
	h = Fn17684(m, l0, f, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 16
	return base.B2i32(h == j)
}
func Fn17709(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188098092728320
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[126]))
	g = Fn17694(m, l0, f, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return float64(0)
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return base.F64_convert_i32_s(g)
}
func Fn17710(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188102387695616
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[127]))
	g = Fn17694(m, l0, f, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return float64(0)
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return base.F64_convert_i32_s(g)
}
func Fn17715(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188527589457920
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[128]))
	g = *(*int32)(unsafe.Add(a, _consts[129]))
	h = Fn17684(m, l0, f, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return h
}
func Fn17722(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188669323378688
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[130]))
	g = Fn17694(m, l0, f, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn17723(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188673618345984
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[131]))
	g = Fn17694(m, l0, f, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn17724(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188677913313280
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[132]))
	g = Fn17725(m, l0, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn17732(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188772402593792
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[133]))
	g = *(*int32)(unsafe.Add(a, _consts[134]))
	h = Fn17684(m, l0, f, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 16
	return base.B2i32(h == j)
}
func Fn17747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208443352809473
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.G0 = b + 32
		return base.B2i32(2000 < g)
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
func Fn17850(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 671917568688128
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17503(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(10))
}
func Fn17881(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 761446161973248
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17505(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(20))
}
func Fn17895(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 761875658702848
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17505(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(20))
}
func Fn17896(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 761879953670144
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17503(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(30))
}
func Fn17902(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 762382464843776
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17505(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(3))
}
func Fn17915(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 761046730014720
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17505(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(4))
}
func Fn17942(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 760243571130368
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17503(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(10))
}
func Fn17943(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 760247866097664
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17505(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(10))
}
func Fn17949(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 760067477471232
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17503(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(10))
}
func Fn17950(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 760071772438528
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17505(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return base.F64_add(h, float64(10))
}
func Fn17960(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, c, j, k, l int32
	var b, d, e, f, g float64
	_ = h
	h = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 799108730191872
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	b = Fn17122(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	if base.F64_ne(b, b) != 0 {
		f = b
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), b), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto a
	}
	g = d
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = c + 16
	return g
c:
	return float64(0)
b:
	g = f
	goto d
a:
	if base.F64_ge(b, d) != 0 {
		goto e
	}
	e = d
f:
	f = e
	goto b
e:
	e = b
	goto f
}
func Fn17985(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var h, i, c, j, k, l int32
	var a, d, e, f, g float64
	_ = h
	h = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 670474459676672
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	a = Fn17503(m, l0, l1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = float64(50)
	if base.F64_ne(a, a) != 0 {
		f = a
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), a), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(a, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto a
	}
	g = d
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[0])) = l
	m.G0 = c + 16
	return g
c:
	return float64(0)
b:
	g = f
	goto d
a:
	if base.F64_ge(a, d) != 0 {
		goto e
	}
	e = d
f:
	f = e
	goto b
e:
	e = a
	goto f
}
func Fn17993(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156108
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156109
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156110
	Fn22925(m, c)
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
}
func Fn17997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 375410206441472
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = Fn17998(m, a, l1, l2, l3, l4, l5, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.G0 = a + 16
	return f
}
func Fn18168(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193892003610625
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18169(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193896298577921
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18183(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 381440340525056
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	g = Fn18056(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return g
}
func Fn18192(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198839805935617
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3641(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn18303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 176355652141056
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 176359947108352
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
}
func Fn18380(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 393827026206721
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18387(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var e, f, b, g, h, i int32
	var c, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 394003119865856
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn18386(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return float64(0)
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	if base.F64_ne(c, c) != 0 {
		d = l1
	} else {
		d = c
	}
	return d
}
func Fn18390(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 394140558819329
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18401(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 732815909978112
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83310216)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn18409(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 697549933510657
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+44))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18444(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 609490219040769
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18639(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 722864470753280
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83322240)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn18659(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1852) < 5223) & base.B2i32(uint32(a+-1959) < 4294967191) & (base.B2i32(uint32(a+-1981) < 4294967276) & base.B2i32(uint32(a+-2032) < 4294967251)) & (base.B2i32(uint32(a+-3705) < 4294965627) & base.B2i32(uint32(a+-6763) < 4294964240)) & (base.B2i32(uint32(a+-6876) < 4294967185) & base.B2i32(uint32(a+-6903) < 4294967271)) & (base.B2i32(uint32(a+-6919) < 4294967282) & base.B2i32(uint32(a+-7073) < 4294967144))
}
func Fn18940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 742926262992896
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn18941(m, l0, l1, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn19057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 742466701492224
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[138]))
	Fn18941(m, l0, l1, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn19319(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i, j int64
	_, _ = c, g
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 43074227011584
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = Fn19314(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	j = *(*int64)(unsafe.Add(a, _consts[139]))
	m.G0 = b + 16
	return base.B2i32(j&i != 0)
}
func Fn19320(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i int32
	var j, c int64
	_, _ = d, h
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 43078521978880
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	j = Fn19314(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	c = *(*int64)(unsafe.Add(a, _consts[140]))
	m.G0 = b + 16
	return base.B2i32(c == c&j)
}
func Fn19328(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 189270618800128
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83354024)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn19344(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112266150150145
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
	Fn15396(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn19365(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80556406603777
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19466(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h, i, j int32
	_ = e
	d = l0
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 380529807458304
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn22911(m, 83363904)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
	if d == 0 {
	} else {
		i = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(i)
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return c
}
func Fn19501(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54674933678081
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn19495(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return
}
func Fn19741(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h, i int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67714454388737
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		i = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return base.B2i32(h < i)
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19744(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 64549063491585
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn19698(m, l0, l1, l2, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
}
func Fn19811(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 42679090020353
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13475
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13476
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13477
	Fn22925(m, c)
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
func Fn19926(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15360
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83387520)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(l0 != h)
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return c
}
func Fn19934(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 65979287601152
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83387520)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn19986(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15358
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83387520)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return c
}
func Fn20009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13981
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13982
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13983
	Fn22925(m, c)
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
}
func Fn20426(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 74646531604480
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83408016)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 16
	return c
}
func Fn20464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105450
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105452
	Fn22925(m, c)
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
func Fn20477(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 692095325044737
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3469(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn20516(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125920
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125922
	Fn22925(m, c)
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
func Fn20525(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125907
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125908
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125909
	Fn22925(m, c)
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
func Fn20526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125910
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125912
	Fn22925(m, c)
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
func Fn20527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125913
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125914
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125915
	Fn22925(m, c)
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
func Fn20594(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i, j int64
	var k float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 441423853780992
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = Fn20602(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = Fn20604(m, l0, l1, i)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		j = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		m.G0 = b + 16
		return base.F64_mul(k, base.F64_convert_i64_s(j))
	}
a:
	return float64(0)
}
func Fn20606(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i, j float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 442991516844032
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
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
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	j = Fn20594(m, l0, i)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 16
		return j
	}
b:
	return float64(0)
}
func Fn20608(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i, j float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 443000106778624
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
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
	i = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	j = Fn20594(m, l0, i)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 16
		return j
	}
b:
	return float64(0)
}
func Fn20906(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var h, i, c, j, k, l int32
	var a, d, e, f, g float64
	_ = h
	h = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 775099863007232
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	a = float64(5)
	d = Fn20863(m, l0, l1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if base.F64_ne(a, a) != 0 {
		f = a
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), a), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(a, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto a
	}
	g = d
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[0])) = l
	m.G0 = c + 16
	return g
c:
	return float64(0)
b:
	g = f
	goto d
a:
	if base.F64_ge(a, d) != 0 {
		goto e
	}
	e = d
f:
	f = e
	goto b
e:
	e = a
	goto f
}
func Fn20934(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var h, i, c, j, k, l int32
	var a, d, e, f, g float64
	_ = h
	h = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 773437710663680
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	a = float64(10)
	d = Fn20863(m, l0, l1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if base.F64_ne(a, a) != 0 {
		f = a
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), a), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(a, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto a
	}
	g = d
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[0])) = l
	m.G0 = c + 16
	return g
c:
	return float64(0)
b:
	g = f
	goto d
a:
	if base.F64_ge(a, d) != 0 {
		goto e
	}
	e = d
f:
	f = e
	goto b
e:
	e = a
	goto f
}
func Fn20982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 193263
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82591976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193264
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193265
	Fn22925(m, c)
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
}
func Fn20986(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 545890343321600
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83433016)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn21083(m *base.Module) {
	a := m.M
	var e, f, d, b, g, h, c, i, j, k, l, n int32
	var o int64
	_, _ = e, k
	e = 0
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73504070303744
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G0
	c = h - d
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	o = Fn25633(m)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = c + d
	k = 0
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(l)
	*(*int64)(unsafe.Add(a, _consts[145])) = o
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 16
	return
}
func Fn21109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) float64 {
	a := m.M
	var c, g, b, d, h, i, e int32
	var j, f float64
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l0 == c {
		f = l3
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29149
	j = Fn21106(m, l0, l1, l2, l3, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	f = j
	e = i
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return f
b:
	return float64(0)
}
func Fn21471(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var b, c int64
	var d int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1082130432
	c = -4647714812233515008
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*float32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*float32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn21624(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 406282431365121
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+92))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 908003331014656
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21873(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211412
	Fn21874(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn21871(m *base.Module, l0 int32) float32 {
	a := m.M
	var e, f, b, d, c, g int32
	var h float32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 910795059757057
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*float32)(unsafe.Add(a, uint32(c)+20))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return float32(0)
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21924(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var c, f, b, d, g, h, i, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if g == c {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209269
	Fn21923(m, l0, l1, l2, l3, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	e = i
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	m.G0 = b + 16
	return
b:
	return
}
func Fn21931(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 908011920949248
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21873(m, l0, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211414
	Fn21920(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn21969(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 909622533685249
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22021(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = b
	*(*int32)(unsafe.Add(a, _consts[148])) = b
	*(*int32)(unsafe.Add(a, _consts[149])) = b
	*(*int32)(unsafe.Add(a, _consts[150])) = b
	*(*int32)(unsafe.Add(a, _consts[151])) = b
	*(*int32)(unsafe.Add(a, _consts[152])) = b
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[154])) = b
	*(*int32)(unsafe.Add(a, _consts[155])) = b
	Fn25600(m, 83478544, 8)
	a = m.M
	return
}
func Fn22105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 888598668771328
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn22106(m, l0, l1, l2, base.B2i32(l3 == c), 2, float32(0))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return
}
func Fn22245(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 898807806033920
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21921(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*float32)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = l3
	*(*float32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return
}
func Fn22249(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 908690525782016
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21921(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = -36028799174836225
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return
}
func Fn22576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 838807112908800
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn1930(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g != 0 {
		c = 1
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		c = base.B2i32(l1 == 64) & base.B2i32(i != 0)
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return c
}
func Fn22784(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 874854773424129
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22850(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 908845144604673
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+20))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, d, c, i, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if f&240 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(e)+8))
		b = g
	} else {
		b = 4
	}
	h = base.I32_rem_u_s(b+11, b)
	d = (b - h + b*l1 + 18) & -8
	c = Fn22908(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	if d == 0 {
	} else {
		base.MemoryFill(m, c, int32(0), d)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(l0-j) >> 3)
	return c
}
func Fn22931(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, e int32
	_ = f
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 65047279697920
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = Fn22929(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 16
	d = base.I32_div_s(c, int32(2))
	if c&1 != 0 {
		e = j - d
	} else {
		e = d
	}
	return e
}
func Fn23014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 65554085838848
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn22992(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 16
	return
}
func Fn23040(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 402597349425153
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23107(m *base.Module, l0 int64) {
	a := m.M
	var e, f, d, b, g, h, c, i, j, k int32
	var l int64
	_ = e
	e = 0
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 3027951943680
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G0
	c = h - d
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	l = Fn25633(m)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = c + d
	if l0-l < 1 {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 16
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 706
	Fn22901(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23108(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 3036541878272
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 83526200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, 16)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, _consts[156])) = h
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn23116(m *base.Module) int32 {
	a := m.M
	var e, f, b, d, g, h, i, j, k, l, c, n, o int32
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == e {
		o = e
	} else {
		b = 0
		d = f
		for {
			g = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if g < 0 {
				c = b
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[157])))
				if h == 0 {
					c = b + 1
				} else {
					i = b
					j = h
					for {
						k = i + 1
						l = *(*int32)(unsafe.Add(a, uint32(j)+8))
						if l != 0 {
							i = k
							j = l
							continue
						}
						break
						break
					}
					c = k
				}
			}
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			if n != 0 {
				b = c
				d = n
				continue
			}
			break
			break
		}
		o = c
	}
	return o
}
func Fn23150(m *base.Module) {
	a := m.M
	var c, d, D, e, f, k, E, l, n, o, F, p, q, r, G, b int32
	var g, H, s, t, I, J, u, v, K, w, L, x, h, y, i, z int32
	var N, j, A, B, O, C int32
	_ = E
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[159])) = d
	*(*int32)(unsafe.Add(a, _consts[160])) = c
	*(*int32)(unsafe.Add(a, _consts[161])) = c
	if d < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[162]))
	e = c
	f = D
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto e
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = k
	*(*int32)(unsafe.Add(a, _consts[159])) = e
f:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[161]))
	if o == n {
		p = n
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	p = F
g:
	if p == 0 {
		goto h
	}
i:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[161]))
	if r == q {
		b = q
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	b = G
j:
	g = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(b) < uint32(g) {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(b) < uint32(g+H) {
		goto a
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 < s {
		goto a
	}
	t = s<<2 + g
	if t == 0 {
		goto a
	}
	Fn23151(m, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto l
	}
a:
	J = 0
	u = *(*int32)(unsafe.Add(a, _consts[161]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v == J {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = u
	j = v
c:
	*(*int32)(unsafe.Add(a, _consts[161])) = j
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[161]))
	if B == A {
		C = A
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	C = O
n:
	if C != 0 {
		goto i
	}
h:
	return
b:
	goto f
e:
	l = e + 1
	if d != l {
		e = l
		f = f + 4
		goto d
	}
	goto b
l:
	return
m:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[160])) = K
	w = *(*int32)(unsafe.Add(a, _consts[159]))
	L = *(*int32)(unsafe.Add(a, _consts[162]))
	x = *(*int32)(unsafe.Add(a, _consts[158]))
	h = w<<2 + L + 4
	y = w
o:
	i = y + 1
	if x <= i {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z == 0 {
		h = h + 4
		y = i
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = i
	j = z
	goto c
p:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = x
	j = N
	goto c
}
func Fn23151(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g, h, i, j int32
	_ = h
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 0 {
		goto a
	}
	if uint32(b) < 1073741824 {
		goto c
	}
	d = 0
	e = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if e&255 == d {
		goto a
	}
c:
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[165]))
	g = base.I32_div_s(f, int32(4))
	*(*int32)(unsafe.Add(a, _consts[166])) = g
	*(*int32)(unsafe.Add(a, _consts[167])) = c
	*(*int32)(unsafe.Add(a, _consts[168])) = c
	h = Fn23152(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	Fn23153(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn23155(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, h, f, i, j, b, k, l, n, c, o, p, q, r, s int32
	var g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if -1 < d {
		b = 0
		goto b
	}
	e = 0
	h = *(*int32)(unsafe.Add(a, _consts[35]))
	f = d<<2 + h
	if f == e {
		b = e
		goto b
	}
	i = Fn23152(m, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = i
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l + n<<3
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == k {
		goto c
	}
	p = Fn23158(m, c, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
d:
	return g | b
a:
	return 0
c:
	r = Fn23159(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto d
}
func Fn23156(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, g, e, c, h, i, b, j, k, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		return n
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	e = g + d<<3
	c = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if c == f {
		l = *(*int32)(unsafe.Add(a, uint32(e)+8))
		return l
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if h&240 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(c)+8))
		b = i
	} else {
		b = 4
	}
	j = base.I32_rem_u_s(b+11, b)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return (b - j + k*b + 18) & -8
}
func Fn23157(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, c, h, b, i, j, k int32
	var l, n int64
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[169]))
	f = *(*int32)(unsafe.Add(a, _consts[167]))
	l = int64(*(*int32)(unsafe.Add(a, _consts[35])))
	n = int64(uint64(base.I64_extend_i32_s(l0)-l) >> 2)
	*(*uint32)(unsafe.Add(a, uint32(e+f<<2))) = uint32(n)
	g = *(*int32)(unsafe.Add(a, _consts[167]))
	c = g + 1
	h = *(*int32)(unsafe.Add(a, _consts[166]))
	if c < h {
		goto b
	}
	b = d
c:
	*(*int32)(unsafe.Add(a, _consts[167])) = b
	i = *(*int32)(unsafe.Add(a, _consts[168]))
	if b != i {
		goto d
	}
	Fn22926(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn25570(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	return
b:
	b = c
	goto c
a:
	return
}
func Fn23159(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, g, h, i, e, j, k, l, n, b, f int32
	if l0 == 0 {
		return 0
	}
	d = l0
	a = 0
c:
	g = *(*int32)(unsafe.Add(c, uint32(d)+12))
	switch int32(uint32(g)>>1)&7 + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		b = a
		goto a
	default:
	}
	l = Fn23161(m, d, l1)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = l | a
a:
	f = *(*int32)(unsafe.Add(c, uint32(d)+52))
	if f != 0 {
		d = f
		a = b
		goto c
	}
	return b
e:
	e = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	if e == 0 {
		b = a
		goto a
	}
	j = Fn23152(m, e)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = j | a
	goto a
d:
	h = Fn23160(m, l1)
	c = m.M
	i = m.ExcPending
	if i == 0 {
		b = h | a
		goto a
	}
b:
	return 0
}
func Fn23164(m *base.Module) {
	a := m.M
	var p, q, d, r, s, e, b, t, u, v, h, w, x, i, j, f int32
	var c, g, y, k, z, l, n int32
	var A, o int64
	_, _ = p, u
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[170]))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	A = int64(*(*int32)(unsafe.Add(a, _consts[35])))
	o = base.I64_extend_i32_s(d) - A
	if o < 1 {
	} else {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[34]))
		e = s
		b = r
		for {
			t = int32(*(*uint8)(unsafe.Add(a, uint32(e+b))))
			if t&2 == 0 {
				l = e
			} else {
				u = 0
				v = *(*int32)(unsafe.Add(a, _consts[35]))
				h = v + b<<11
				w = *(*int32)(unsafe.Add(a, _consts[171]))
				x = int32(*(*int16)(unsafe.Add(a, uint32(w+b<<1))))
				i = h + x + -1
				j = h + 2048
				if uint32(d) < uint32(j) {
					f = d
				} else {
					f = j
				}
				if uint32(f) <= uint32(i) {
				} else {
					c = i
					for {
						g = *(*int32)(unsafe.Add(a, uint32(c)))
						if g == 0 {
						} else {
							if g&1073741824 != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(c))) = g | 1073741824
							}
						}
						y = Fn23156(m, c)
						a = m.M
						k = c + y
						if uint32(k) < uint32(f) {
							c = k
							continue
						}
						break
						break
					}
				}
				z = *(*int32)(unsafe.Add(a, _consts[34]))
				l = z
			}
			n = b + 1
			if base.I64_extend_i32_s(n)<<11 < o {
				e = l
				b = n
				continue
			}
			break
			break
		}
	}
	return
}
func Fn23167(m *base.Module) {
	b := m.M
	var i, e, d, a, f, j, k, l, g, n, c, h int32
	i = 0
	e = *(*int32)(unsafe.Add(b, _consts[172]))
	if e == i {
	} else {
		d = e
		for {
			a = *(*int32)(unsafe.Add(b, uint32(d)))
			if a == 0 {
			} else {
				f = *(*int32)(unsafe.Add(b, _consts[35]))
				if uint32(a) < uint32(f) {
					c = a
				} else {
					j = *(*int32)(unsafe.Add(b, _consts[163]))
					if uint32(f+j) <= uint32(a) {
						c = a
					} else {
						k = *(*int32)(unsafe.Add(b, uint32(a)))
						if -1 < k {
							c = a
						} else {
							l = *(*int32)(unsafe.Add(b, uint32(a)+4))
							g = l << 1
							if g == 0 {
								c = a
							} else {
								n = *(*int32)(unsafe.Add(b, uint32(g)+8))
								c = n
							}
						}
					}
				}
				*(*int32)(unsafe.Add(b, uint32(d))) = c
			}
			h = *(*int32)(unsafe.Add(b, uint32(d)+4))
			if h != 0 {
				d = h
				continue
			}
			break
			break
		}
	}
	return
}
func Fn23248(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144671678398464
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 82571160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, 0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return h
	}
a:
	return 0
}
func Fn23280(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144675973365760
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 82571160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, 0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return h
	}
a:
	return 0
}
func Fn23394(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144667383431168
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 82571160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, 0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		m.G0 = b + 16
		return h
	}
a:
	return 0
}
func Fn23464(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 130030134886400
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83643208)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn23465(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130034429853697
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn24163(m, c, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn23466(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130038724820993
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn24163(m, c, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn23467(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130043019788289
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn24163(m, c, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn23772(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144164872257536
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82571160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn24086(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 156409824018432
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn24161(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36418
	Fn23942(m, l0*48+l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn24128(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 144383915589633
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24342(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113833813213185
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn24343(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn24356(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	if l0 != 0 {
		c = 1
		d = *(*int32)(unsafe.Add(a, _consts[16]))
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = *(*int32)(unsafe.Add(a, uint32(d+e<<3)+16))
		if f&-2 == 738 {
			b = c
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[16]))
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+16))
			if i&-2 == 750 {
				b = c
			} else {
				j = *(*int32)(unsafe.Add(a, _consts[16]))
				k = *(*int32)(unsafe.Add(a, uint32(l0)))
				l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
				b = base.B2i32(base.B2i32(uint32(l+-2153) < 2) != 0)
			}
		}
		return b
	}
	return 0
}
func Fn24423(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 123214021787648
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83701504)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn24427(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 138809048039424
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83701760)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = f
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return
}
func Fn24432(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150379689934849
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return h
	}
	Fn22909(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j int32
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 133002252255232
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn24462(m, l0, l1, l2, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g != 0 {
		c = 89435044
	} else {
		c = 89435048
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return i
}
func Fn24619(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 144504174673921
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn3430(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return g
}
func Fn24742(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 521207166271488
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 83713496)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn24760(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, d, c, h, i, j int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	d = -1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 109247
	c = d + 1
	h = Fn24758(m, l0, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn24769(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[179])) = b
	*(*int32)(unsafe.Add(a, _consts[180])) = b
	*(*int32)(unsafe.Add(a, _consts[181])) = b
	*(*int32)(unsafe.Add(a, _consts[182])) = b
	*(*int32)(unsafe.Add(a, _consts[183])) = b
	*(*int32)(unsafe.Add(a, _consts[184])) = b
	*(*int32)(unsafe.Add(a, _consts[185])) = b
	*(*int32)(unsafe.Add(a, _consts[186])) = b
	*(*int32)(unsafe.Add(a, _consts[187])) = b
	Fn25600(m, 83714320, 9)
	a = m.M
	return
}
func Fn24788(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 485838110588928
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if l0 != 0 {
		g = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = c
		h = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(h)
		m.G0 = b + 16
		return g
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
func Fn25110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, d int32
	if l1 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		b = Fn25513(m, e, f, l0)
		a = m.M
		if b != 0 {
			c = b
		} else {
			c = l0
		}
		d = c
	} else {
		d = l0
	}
	return d
}
func Fn25113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, d, e, g, c int32
	f = m.G0
	a = f - 16
	m.G0 = a
	d = -1
	if d < l2 {
		e = Fn33(m, l0, l1, l2, a+12)
		b = m.M
		if e == 0 {
			g = *(*int32)(unsafe.Add(b, uint32(a)+12))
			c = g
		} else {
			*(*int32)(unsafe.Add(b, _consts[188])) = e
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[188])) = 28
		c = d
	}
	m.G0 = a + 16
	return c
}
func Fn25139(m *base.Module, l0 int32, l1 int32) int32 {
	var b, d, e, c, f, a int32
	b = 0
	if uint32(l1+-8288) < 5 {
		a = b
		goto a
	}
	if uint32(l1+-8234) < 5 {
		a = b
		goto a
	}
	if uint32(l1+-8203) < 5 {
		a = b
		goto a
	}
	if uint32(l1) < 32 {
		a = b
		goto a
	}
	if uint32(l1+-127) < 33 {
		a = b
		goto a
	}
	if 4294967055 < uint32(l1+-918000) {
		a = b
		goto a
	}
	if l1 == 65279 {
		a = b
		goto a
	}
	if l1&-16 == 65024 {
		a = b
		goto a
	}
	d = 0
	e = Fn25303(m, l0, l1)
	if d < e {
		goto b
	}
	if e != 0 {
		c = d
		goto c
	}
	if l1 == 32 {
		goto b
	}
	if l1 == 160 {
		goto b
	}
	if l1 == 5760 {
		goto b
	}
	if uint32(l1+-8192) < 11 {
		goto b
	}
	if l1 == 8239 {
		goto b
	}
	if l1 == 8287 {
		c = 1
		goto c
	}
	c = base.B2i32(l1 == 12288)
c:
	f = c
d:
	a = f ^ 1
a:
	return a
b:
	f = 1
	goto d
}
func Fn25212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, b, d, h, i, j, k, l, n, o, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[189])))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = g
	d = c
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	m.T0[f].(func(*base.Module, int32, int32, int32, int32))(m, h+i*j+k<<2, l, l2, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	e = d + -1
	if e != 0 {
		b = b + 16
		d = e
		goto b
	}
a:
	return
c:
	return
}
func Fn25237(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, n, c, o, d, k, b, p, q, f, g int32
	var h, e, i, l int64
	j = Fn84(m, 112, 4)
	a = m.M
	if j == 0 {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[188])) = 48
		c = n
	} else {
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(96))<<5 | 4
		c = j + 16
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	if l0 == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	d = Fn83(m, 36)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	k = 0
	b = Fn83(m, 132)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1092616192
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4575657221408423936
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1065353216
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4575657222473777152
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn25406(m, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 4575657222503137280
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 12884901888
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*float32)(unsafe.Add(a, uint32(c)+36)) = base.F32_convert_i32_s(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*float32)(unsafe.Add(a, uint32(c)+32)) = base.F32_convert_i32_s(q)
	f = c + 40
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -4294967296
	g = c + 68
	l = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -4294967296
	return c
}
func Fn25278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, d, e, g, c int32
	f = m.G0
	a = f - 16
	m.G0 = a
	d = -1
	if d < l2 {
		e = Fn30(m, l0, l1, l2, a+12)
		b = m.M
		if e == 0 {
			g = *(*int32)(unsafe.Add(b, uint32(a)+12))
			c = g
		} else {
			*(*int32)(unsafe.Add(b, _consts[188])) = e
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[188])) = 28
		c = d
	}
	m.G0 = a + 16
	return c
}
func Fn25279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, d, g, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	c = Fn30(m, l0, a+8, 1, a+4)
	b = m.M
	if c == 0 {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		e = g
	} else {
		if c == 76 {
			d = 8
		} else {
			d = c
		}
		*(*int32)(unsafe.Add(b, _consts[188])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn25314(m *base.Module, l0 int32) {
	a := m.M
	var o, c, p, q, b, e, r, s, f, g, h, t, d, i, j int32
	var k, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o < 1 {
		goto a
	}
	c = 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p+c<<2)))
	b = q
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25302(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if b == 0 {
		goto e
	}
	k = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	f = base.I32_wrap_i64(k)
	g = int32(1) << (uint(f) % 32)
	Fn86(m, b-g, int32(int64(g)+int64(base.I32_wrap_i64(int64(uint64(k)>>5)))), f)
	a = m.M
e:
	if e != 0 {
		b = e
		goto c
	}
	h = c + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h < t {
		c = h
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto f
	}
	l = *(*int64)(unsafe.Add(a, uint32(d+-8)))
	i = base.I32_wrap_i64(l)
	j = int32(1) << (uint(i) % 32)
	Fn86(m, d-j, int32(int64(j)+int64(base.I32_wrap_i64(int64(uint64(l)>>5)))), i)
	a = m.M
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	return
d:
	return
}
func Fn25358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, G, H, p, b, I, f, e, at, q, c, r, J, s, t, K int32
	var u, L, N, j, O, P, Q, R, S, T, U, V, v, k, au, W int32
	var av, w, g, h, aw, x, d, y, X, z, A, Y, B, Z, aa, l int32
	var ab, ac, ad, ae, af, ag, ah, ai, C, n, ax, aj, ay, D, i, o int32
	var E, ak, al, am, an, F, ao, ap, aq, ar int64
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = as + l1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) <= uint32(H) {
		o = 0
		goto a
	}
	p = H
f:
	b = p + int32(uint32(p)>>1) + 16
	if uint32(b) < uint32(G) {
		p = b
		goto f
	}
	I = -3
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = b << 3
	if e != 0 {
		goto g
	}
	Fn88(m, f)
	a = m.M
	g = 0
b:
	if g == 0 {
		o = I
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto h
	}
	Fn88(m, h)
	a = m.M
	i = 0
c:
	if i == 0 {
		o = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	o = 0
a:
	return o
g:
	if f == 0 {
		at = Fn83(m, e)
		a = m.M
		g = at
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	q = base.I32_wrap_i64(E)
	c = int32(1) << (uint(q) % 32)
	r = int32(int64(c) + int64(e))
	J = r + 4
	if uint32(J) < uint32(r) {
		goto i
	}
	s = J
j:
	if uint32(c) < uint32(s) {
		goto k
	}
	t = c
l:
	K = f - c
	u = base.I32_wrap_i64(int64(uint64(E) >> 5))
	L = int32(int64(c) + int64(u))
	N = L + 4
	if uint32(c) < uint32(N) {
		goto m
	}
	j = c
n:
	if 32768 < uint32(j) {
		goto o
	}
	O = base.I32_clz(t + -1)
	if O == 0 {
		goto d
	}
	ak = 1
	P = 32
	al = 65535
	if base.I32_wrap_i64(ak<<(uint(base.I64_extend_i32_u(P-base.I32_clz(j+-1))&al)%64)) != base.I32_wrap_i64(ak<<(uint(base.I64_extend_i32_u(P-O)&al)%64)) {
		goto d
	}
p:
	w = int32(int64(K) + int64(c))
q:
	*(*int64)(unsafe.Add(a, uint32(w+-8))) = E&31 | base.I64_extend_i32_u(e)<<5
	g = w
	goto b
i:
	s = -1
	goto j
k:
	t = s
	goto l
d:
	U = Fn84(m, r, q)
	a = m.M
	if U == 0 {
		goto r
	}
	V = int32(int64(U) + int64(c))
	if uint32(e) < uint32(u) {
		goto s
	}
	v = u
t:
	if v == 0 {
		goto u
	}
	k = 0
v:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f+k))))
	*(*uint8)(unsafe.Add(a, uint32(V+k))) = uint8(au)
	W = k + 1
	if uint32(W) < uint32(v) {
		k = W
		goto v
	}
u:
	Fn86(m, K, L, q)
	a = m.M
	w = V
	goto q
o:
	am = 1
	Q = 32
	R = 65539
	S = 16
	T = -1
	an = 65535
	if base.I32_wrap_i64(am<<(uint(base.I64_extend_i32_u(Q-base.I32_clz(int32(uint32(j+R)>>(uint(S)%32))+T))&an)%64)) == base.I32_wrap_i64(am<<(uint(base.I64_extend_i32_u(Q-base.I32_clz(int32(uint32(t+R)>>(uint(S)%32))+T))&an)%64)) {
		goto p
	}
	goto d
m:
	j = N
	goto n
r:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = 48
	g = av
	goto b
s:
	v = e
	goto t
h:
	if h == 0 {
		aw = Fn83(m, b)
		a = m.M
		i = aw
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(h+-8)))
	x = base.I32_wrap_i64(F)
	d = int32(1) << (uint(x) % 32)
	y = int32(int64(d) + int64(b))
	X = y + 4
	if uint32(X) < uint32(y) {
		goto w
	}
	z = X
x:
	if uint32(d) < uint32(z) {
		goto y
	}
	A = d
z:
	Y = h - d
	B = base.I32_wrap_i64(int64(uint64(F) >> 5))
	Z = int32(int64(d) + int64(B))
	aa = Z + 4
	if uint32(d) < uint32(aa) {
		goto A
	}
	l = d
B:
	if 32768 < uint32(l) {
		goto C
	}
	ab = base.I32_clz(A + -1)
	if ab == 0 {
		goto e
	}
	ao = 1
	ac = 32
	ap = 65535
	if base.I32_wrap_i64(ao<<(uint(base.I64_extend_i32_u(ac-base.I32_clz(l+-1))&ap)%64)) != base.I32_wrap_i64(ao<<(uint(base.I64_extend_i32_u(ac-ab)&ap)%64)) {
		goto e
	}
D:
	D = int32(int64(Y) + int64(d))
E:
	*(*int64)(unsafe.Add(a, uint32(D+-8))) = F&31 | base.I64_extend_i32_u(b)<<5
	i = D
	goto c
w:
	z = -1
	goto x
y:
	A = z
	goto z
e:
	ah = Fn84(m, y, x)
	a = m.M
	if ah == 0 {
		goto F
	}
	ai = int32(int64(ah) + int64(d))
	if uint32(b) < uint32(B) {
		goto G
	}
	C = B
H:
	if C == 0 {
		goto I
	}
	n = 0
J:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h+n))))
	*(*uint8)(unsafe.Add(a, uint32(ai+n))) = uint8(ax)
	aj = n + 1
	if uint32(aj) < uint32(C) {
		n = aj
		goto J
	}
I:
	Fn86(m, Y, Z, x)
	a = m.M
	D = ai
	goto E
C:
	aq = 1
	ad = 32
	ae = 65539
	af = 16
	ag = -1
	ar = 65535
	if base.I32_wrap_i64(aq<<(uint(base.I64_extend_i32_u(ad-base.I32_clz(int32(uint32(l+ae)>>(uint(af)%32))+ag))&ar)%64)) == base.I32_wrap_i64(aq<<(uint(base.I64_extend_i32_u(ad-base.I32_clz(int32(uint32(A+ae)>>(uint(af)%32))+ag))&ar)%64)) {
		goto D
	}
	goto e
A:
	l = aa
	goto B
F:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = 48
	i = ay
	goto c
G:
	C = b
	goto H
}
func Fn25362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, f, g, d, b, h, p, i, q, j, c, r, s, k, l, e int32
	var n, t, u, v, w int32
	var x, y, z int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = o + 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) <= uint32(g) {
		c = 0
	} else {
		d = g
		for {
			b = d + int32(uint32(d)>>1) + 16
			if uint32(b) < uint32(f) {
				d = b
				continue
			}
			break
			break
		}
		h = -3
		p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		i = Fn89(m, p, b<<3)
		a = m.M
		if i == 0 {
			c = h
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			j = Fn89(m, q, b)
			a = m.M
			if j == 0 {
				c = h
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
				c = 0
			}
		}
	}
	if c != 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = 3
		e = s + k<<(uint(l)%32)
		x = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(e))) = x
		y = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
		z = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
		n = r + k
		t = 1
		*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(t)
		u = 514
		*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(u)
		v = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = v + l
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(w)
	return c
}
func Fn25378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	var j, h, k, i, l, n, o, p float32
	if l3 < 1 {
	} else {
		b = l1
		c = l2
		d = l3
		for {
			j = *(*float32)(unsafe.Add(a, uint32(l0)+16))
			h = *(*float32)(unsafe.Add(a, uint32(b)))
			k = *(*float32)(unsafe.Add(a, uint32(l0)))
			e = 4
			i = *(*float32)(unsafe.Add(a, uint32(b+e)))
			l = *(*float32)(unsafe.Add(a, uint32(l0)+8))
			*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_add(j, base.F32_add(base.F32_mul(h, k), base.F32_mul(i, l)))
			n = *(*float32)(unsafe.Add(a, uint32(l0)+20))
			o = *(*float32)(unsafe.Add(a, uint32(l0)+4))
			p = *(*float32)(unsafe.Add(a, uint32(l0)+12))
			*(*float32)(unsafe.Add(a, uint32(c+e))) = base.F32_add(n, base.F32_add(base.F32_mul(h, o), base.F32_mul(i, p)))
			f = 8
			g = d + -1
			if g != 0 {
				b = b + f
				c = c + f
				d = g
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25393(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32, l5 float32, l6 float32) {
	a := m.M
	var y, k, e, l, f, z, n, c, A, o, B, p, q, g, C, D int32
	var E, r, h, s, i, F, t, d, G, u, H, v, w, j, I, J int32
	var b, K int32
	var x int64
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		e = 2
		l = k + e
		f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if f < l {
			if f != 0 {
				n = f
			} else {
				n = 8
			}
			c = n
			for {
				if c < l {
					c = c << 1
					continue
				}
				break
				break
			}
			A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			o = Fn89(m, A, c<<3)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
			B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			p = B
			q = o
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			p = k
			q = z
		}
		g = q + p<<3
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C + e
		D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D + 1
		x = 0
		*(*int64)(unsafe.Add(a, uint32(g+8))) = x
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E + 1
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = 4
	s = r + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i < s {
		if i != 0 {
			t = i
		} else {
			t = 8
		}
		d = t
		for {
			if d < s {
				d = d << 1
				continue
			}
			break
			break
		}
		G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		u = Fn89(m, G, d<<3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
		H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		v = H
		w = u
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		v = r
		w = F
	}
	j = w + v<<3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I + h
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J + 3
	b = j + 8
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = l6
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*float32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*float32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(b))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K + 1
	return
}
func Fn25414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, c, d, h, i, j, e, o, a, k, l, n int32
	f = l1 + l0
	g = f << 3
	c = 7
	d = -8
	h = (f + c) & d
	i = (l1<<2 + c) & d
	j = g + (l1+c)&d + h + i
	e = Fn84(m, j+44, 4)
	b = m.M
	if e == 0 {
		o = 0
		*(*int32)(unsafe.Add(b, _consts[188])) = 48
		a = o
	} else {
		*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(j+28)<<5 | 4
		a = e + 16
	}
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(a))) = 0
	k = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = k
	l = k + g
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l
	n = l + h
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = n
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = n + i
	return a
}
func Fn25418(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, j, k, l, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = l0 + 40
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, b, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = j - k + l
	if c != 0 {
		e = b + c
	} else {
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
		e = l0 + 41
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = b
	return
}
func Fn25444(m *base.Module, l0 int32) int32 {
	var i, d, a, j, e, b, k, f, c, l, g, h int32
	_, _, _, _ = i, j, k, l
	if l0 != 0 {
		i = base.B2i32(65535 < uint32(l0))
		if 65535 < uint32(l0) {
			d = 16
		} else {
			d = 0
		}
		if 65535 < uint32(l0) {
			a = int32(uint32(l0) >> 16)
		} else {
			a = l0
		}
		j = base.B2i32(255 < uint32(a))
		if 255 < uint32(a) {
			e = d | 8
		} else {
			e = d
		}
		if 255 < uint32(a) {
			b = int32(uint32(a) >> 8)
		} else {
			b = a
		}
		k = base.B2i32(15 < uint32(b))
		if 15 < uint32(b) {
			f = e | 4
		} else {
			f = e
		}
		if 15 < uint32(b) {
			c = int32(uint32(b) >> 4)
		} else {
			c = b
		}
		l = base.B2i32(3 < uint32(c))
		if 3 < uint32(c) {
			g = f | 2
		} else {
			g = f
		}
		if 3 < uint32(c) {
			h = int32(uint32(c) >> 2)
		} else {
			h = c
		}
		return g + base.B2i32(1 < uint32(h))
	}
	return -1
}
func Fn25477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, b, i, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[190])))
	if l1 <= c {
		b = c
		goto a
	}
	Fn25470(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[190])))
	b = h
a:
	if b < l1 {
		f = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[190]))) = b - l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[191])))
	d = base.I32_rotl(i, l1)
	e = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[191]))) = d & (e ^ -1)
	f = d & e
c:
	return f
b:
	return 0
}
func Fn25486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g int32
	var h float64
	var b, d float32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if c == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		d = float32(0)
	} else {
		h = Fn39(m, float64(1), c+-136)
		a = m.M
		b = base.F32_demote_f64(h)
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		*(*float32)(unsafe.Add(a, uint32(l0))) = base.F32_mul(b, base.F32_convert_i32_u(e))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		*(*float32)(unsafe.Add(a, uint32(l0)+4)) = base.F32_mul(b, base.F32_convert_i32_u(f))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		d = base.F32_mul(b, base.F32_convert_i32_u(g))
	}
	*(*float32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1065353216
	return
}
func Fn25488(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, c, j, d, k, l, f, e, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = h
	c = i
b:
	if int32(uint32(c)>>(uint(b)%32)) == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	return
a:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) <= uint32(d) {
		f = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = l
d:
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	g = int32(int64(f<<(uint(b)%32)) | int64(c))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	if e < 25 {
		b = e
		c = g
		goto b
	}
	goto a
	goto a
}
func Fn25504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, d, g, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	c = Fn33(m, l0, a+8, 1, a+4)
	b = m.M
	if c == 0 {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		e = g
	} else {
		if c == 76 {
			d = 8
		} else {
			d = c
		}
		*(*int32)(unsafe.Add(b, _consts[188])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn25529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, b, k, c, e, f, g, h, i int32
	var l float64
	j = m.G0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = j - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if d < 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = (l0 + 15) & -4
		e = k
		f = d
		for {
			g = (e + 7) & -8
			h = g + 8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
			l = *(*float64)(unsafe.Add(a, uint32(g)))
			*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_demote_f64(l)
			i = f + -1
			if i != 0 {
				c = c + 4
				e = h
				f = i
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, c, d, e, l, f, g, h, b, i int32
	if l1 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if k != 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, _consts[193]))
			if c != 0 {
				e = c
			} else {
				d = 89449904
				*(*int32)(unsafe.Add(a, _consts[193])) = d
				e = d
			}
			l = *(*int32)(unsafe.Add(a, uint32(e)))
			if l != 0 {
				f = 82483216
			} else {
				f = 82483192
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
		}
		g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		if g != 0 {
			i = g
		} else {
			h = 1
			if l1 < h {
				b = -1
			} else {
				b = h
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b
			i = b
		}
		return i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	return j
}
func Fn25605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, D, k, l, n, o, p, c, E, q, r, s int32
	var t, d, u, F, v, w, e, f, x, G, H, y, z, A, B, C int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= h {
		goto e
	}
	n = 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o < 1 {
		goto a
	}
	p = o
	c = 0
g:
	E = base.I32_rem_u_s(n+c, p)
	q = l0 + 4 + E<<3
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == l1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if d != F {
		goto c
	}
	if d < 1 {
		goto b
	}
	v = 13
	w = -2
	e = (t + v) & w
	f = (u + v) & w
	x = d
h:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if G != H {
		goto c
	}
	y = 2
	z = x + -1
	if z == 0 {
		goto b
	}
	e = e + y
	f = f + y
	x = z
	goto h
e:
	b = (g + 13) & -2
	i = h
	j = 0
i:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	k = j*31 + D
	l = i + -1
	if l != 0 {
		b = b + 2
		i = l
		j = k
		goto i
	}
	n = k
	goto f
a:
	return 0
j:
	return q
d:
	if A != 0 {
		goto j
	}
	B = c + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C <= B {
		goto a
	}
	p = C
	c = B
	goto g
b:
	A = 1
	goto d
c:
	A = 0
	goto d
}
func Fn25615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, l, g, h, c, d, i, n, o, j, k int32
	if l0 == l1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b != l {
		goto b
	}
	if b < 1 {
		goto a
	}
	g = 13
	h = -2
	c = (e + g) & h
	d = (f + g) & h
	i = b
c:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if n != o {
		goto b
	}
	j = 2
	k = i + -1
	if k != 0 {
		c = c + j
		d = d + j
		i = k
		goto c
	}
a:
	return 1
b:
	return 0
}
func Fn25617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var s, e, f, h, i, l, t, d, c, n, g, o, j, p, a, q int32
	var r, k int32
	s = m.G0
	e = s - 16
	m.G0 = e
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 0
	if l1 != 0 {
		goto d
	}
	k = 0
b:
	m.G0 = e + 16
	return k
d:
	f = l0
	h = l1
	i = 0
c:
	l = e + 8
	t = m.G0
	d = t - 16
	m.G0 = d
	if l != 0 {
		goto e
	}
	c = 98526576
f:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto g
	}
	if n < 1 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	a = -3
a:
	m.G0 = d + 16
	if a == -1 {
		k = i
		goto b
	}
	if a <= -1 {
		goto c
	}
	q = i + 1
	r = h - a
	if r != 0 {
		f = f + a
		h = r
		i = q
		goto c
	}
	k = q
	goto b
e:
	c = l
	goto f
g:
	if n < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	a = -3
	goto a
h:
	g = Fn25612(m, d+12, 68806271, 1, c)
	b = m.M
	if 4 < uint32(g) {
		a = g
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o < 65536 {
		a = g
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = o&1023 | 56320
	a = g
	goto a
i:
	j = Fn25612(m, d+8, f, h, c)
	b = m.M
	if 4 < uint32(j) {
		a = j
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if p < 65536 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = p&1023 | 56320
j:
	a = j
	goto a
}
func Fn25665(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, h, c int32
	var d, e, i, j, f, g, l, n int64
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		i = base.I64_clz(e)
	} else {
		i = base.I64_clz(d) + 64
	}
	h = base.I32_wrap_i64(i) + -15
	c = h & 127
	if c <= 63 {
		if c == 0 {
			f = d
			g = e
		} else {
			j = base.I64_extend_i32_u(c)
			f = d << (uint(j) % 64)
			g = int64(uint64(d)>>(uint(base.I64_extend_i32_u(0-c))%64)) | e<<(uint(j)%64)
		}
	} else {
		f = 0
		g = d << (uint(base.I64_extend_i32_u(c)) % 64)
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	m.G0 = b + 16
	return 1 - h&255
}
