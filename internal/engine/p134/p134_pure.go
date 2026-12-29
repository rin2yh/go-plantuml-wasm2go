package p134

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p133"
	"math"
	"unsafe"
)

func Fn50(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, b int32
	a = 0
a:
	if l1 == a {
		b = l1
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(d, uint32(l0+a))))
	if c != 0 {
		goto c
	}
	b = a
b:
	return b
c:
	a = a + 1
	goto a
}
func Fn128(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, t, g, n, c, h, u, v, i, o, d, j, w, x int32
	var k, p, e, l, y, z, f, A, B, q, C, D, E int32
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	g = r
	n = -2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174341
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174342
	h = n + 2
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= h {
		goto b
	}
	v = 0
	*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+g))) = uint16(v)
	if h != 570 {
		g = g + 4
		n = h
		goto d
	}
	i = 0
	o = -2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174343
	d = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174344
	j = o + 2
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w <= j {
		goto b
	}
	x = 0
	*(*uint16)(unsafe.Add(a, uint32((d+13)&-2+i))) = uint16(x)
	if j != 58 {
		i = i + 4
		o = j
		goto e
	}
	k = 0
	p = -2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174345
	e = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174346
	l = p + 2
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y <= l {
		goto b
	}
	z = 0
	*(*uint16)(unsafe.Add(a, uint32((e+13)&-2+k))) = uint16(z)
	if l != 36 {
		k = k + 4
		p = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174347
	f = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174348
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(A <= 512) {
		B = 1
		*(*uint16)(unsafe.Add(a, uint32((f+13)&-2)+1024)) = uint16(B)
		q = 0
		C = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = q
		*(*int64)(unsafe.Add(a, uint32(l0)+212)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = q
		m.G0 = b + 32
		return
	}
b:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, o, i, p, q, g, c, r, s, t, u, d, e, v int32
	var w, x, y, z, A, j, f, B, C, D, E, F, G, H, h, k int32
	var I, J, K, L, N, O int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l2 == l {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(i+p<<3)+16))
	if q&-2 != 4452 {
		goto e
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89345
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		d = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(i+r<<3)+16))
	if 4294967293 < uint32(s+-4525) {
		d = c
		goto b
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89346
	e = Fn22911(m, 82501656)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89348
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(e-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	h = e
	k = w
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = base.I32_div_s(l0-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return
c:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89350
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 89351
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	f = Fn22911(m, 82501656)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89352
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	C = Fn3704(m, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[2]))
		G = *(*int32)(unsafe.Add(a, _consts[3]))
		H = base.I32_div_s(f-G, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
		h = f
		k = C
		goto f
	}
a:
	return
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, b, o, g, h, i, d, p, q, r, s, t, c, u, v int32
	var j, w, x, y, e, z, A, B, k, C, D, l, E, F, G int32
	_ = x
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121409
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121410
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g <= 1 {
		goto c
	}
	h = (l2 + 15) & -4
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121411
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121412
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto f
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121413
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if u&1 != 0 {
		goto g
	}
	Fn25031(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	if i == 0 {
		goto h
	}
	j = 0
	if c == j {
		l = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121414
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn24794(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121415
	e = Fn22911(m, 82591976)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121416
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121417
	Fn22925(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
f:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-5515) < 2 {
		c = d
		goto d
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto d
	}
a:
	return 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121419
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if c == k {
		goto b
	}
	C = Fn25037(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = C
	goto e
}
func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, f, c, q, r, s, t, u, g, v, d, w int32
	var x, i, y, z, h, A, e, B, C, D, j, E, F, G, k, H int32
	var I, J, K int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120905
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l2 == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120906
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p <= 0 {
		goto b
	}
	f = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120907
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto g
	}
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120908
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v <= 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120909
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto h
	}
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120910
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A <= 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120912
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if D&-2 == 738 {
		k = e
		goto f
	}
	j = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto f
	}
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
f:
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120913
	I = Fn438(m, l1, g, h, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return I
b:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 5422 {
		g = c
		goto d
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = t
		goto d
	}
a:
	return 0
h:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(i+-5119) < 378)&base.B2i32(uint32(i+-5327) < 4294967220) != 0 {
		h = d
		goto e
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto e
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, f, c, q, r, s, t, u, g, v, d, w int32
	var x, i, y, z, h, A, e, B, C, D, j, E, F, G, k, H int32
	var I, J, K int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 121420
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l2 == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121421
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p <= 0 {
		goto b
	}
	f = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121422
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto g
	}
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121423
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v <= 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121424
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto h
	}
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121425
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A <= 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121427
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if D&-2 == 738 {
		k = e
		goto f
	}
	j = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto f
	}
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
f:
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 121428
	I = Fn475(m, l1, g, h, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return I
b:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 5422 {
		g = c
		goto d
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = t
		goto d
	}
a:
	return 0
h:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(i+-5119) < 378)&base.B2i32(uint32(i+-5327) < 4294967220) != 0 {
		h = d
		goto e
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto e
}
func Fn502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, g, h, p, q, r, i, j, c, s, t, u, v int32
	var w, x, d, y, z, k, A, B, C, D, E, F, G, H, e, I int32
	var J, K, f, L int32
	_, _ = l, G
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111155
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h&g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = h | 1
	Fn503(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111156
	q = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111157
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	c = Fn555(m, l0, j, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		d = i
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-5355) < 2 {
		f = c
		goto b
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
e:
	if l1 != 0 {
		goto f
	}
	f = d
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return f
a:
	return 0
f:
	if d != 0 {
		f = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111159
	y = Fn25510(m, 82571160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = Fn22907(m, y, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(k-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32((k+15)&-4))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111160
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = Fn24794(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111161
	e = Fn22911(m, 82591976)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111163
	Fn22925(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, o, b, p, h, q, d, r, s, t, u, i, v, j, c, w int32
	var k, l, e, x, y, z, A, f, B, C, D, E, F, G, g, H int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111188
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = h | 1
	Fn503(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111189
	d = Fn24990(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111190
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if u&-2 == 5426 {
		j = d
		goto d
	}
	i = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
d:
	c = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111191
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn505(m, l0, l3, k, l, w, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111193
	Fn24988(m, l0, l2, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111194
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn24991(m, l0, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111195
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 5426 {
		g = f
		goto f
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
f:
	if g != 0 {
		c = g
		goto e
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
a:
	return
}
func Fn552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, d, g, h, c, e, s, t, u, j, f int32
	var v, w, x, y, z, k, A, l, B, i, C, D int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110780
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if q&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110781
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110782
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110783
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110785
	c = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110786
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110787
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f = Fn24989(m, l0, j, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110788
	if f == 0 {
		i = e
		goto c
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if z&-2 == 5366 {
		l = f
		goto e
	}
	k = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if k == 0 {
		i = w
		goto c
	}
	l = k
e:
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	i = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return i
b:
	return 0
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
}
func Fn814(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64) int32 {
	a := m.M
	var h, u, b, v, i, j, c, k, l, d, n, o, e, p, q, f int32
	var w, x, r, s, t, g, y int32
	h = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if base.F64_lt(base.F64_abs(l0), float64(2.147483648e+09)) == h {
		goto b
	}
	c = base.I32_trunc_sat_f64_s(l0)
c:
	if base.F64_lt(base.F64_abs(l1), float64(2.147483648e+09)) == 0 {
		goto d
	}
	d = base.I32_trunc_sat_f64_s(l1)
e:
	if base.F64_lt(base.F64_abs(l2), float64(2.147483648e+09)) == 0 {
		goto f
	}
	e = base.I32_trunc_sat_f64_s(l2)
g:
	if base.F64_lt(base.F64_abs(l3), float64(2.147483648e+09)) == 0 {
		goto h
	}
	f = base.I32_trunc_sat_f64_s(l3)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148042
	w = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if w&1 != 0 {
		goto j
	}
	Fn25031(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto k
	}
j:
	if d <= e {
		g = 0
		goto a
	}
	if f <= c {
		g = 0
		goto a
	}
	if c < e {
		goto l
	}
	g = f - c
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 16
	return g
b:
	if base.F64_gt(l0, float64(0)) != 0 {
		goto m
	}
	i = -2147483648
n:
	if base.F64_ne(l0, l0) != 0 {
		goto o
	}
	j = i
p:
	c = j
	goto c
m:
	i = 2147483647
	goto n
o:
	j = 0
	goto p
d:
	if base.F64_gt(l1, float64(0)) != 0 {
		goto q
	}
	k = -2147483648
r:
	if base.F64_ne(l1, l1) != 0 {
		goto s
	}
	l = k
t:
	d = l
	goto e
q:
	k = 2147483647
	goto r
s:
	l = 0
	goto t
f:
	if base.F64_gt(l2, float64(0)) != 0 {
		goto u
	}
	n = -2147483648
v:
	if base.F64_ne(l2, l2) != 0 {
		goto w
	}
	o = n
x:
	e = o
	goto g
u:
	n = 2147483647
	goto v
w:
	o = 0
	goto x
h:
	if base.F64_gt(l3, float64(0)) != 0 {
		goto y
	}
	p = -2147483648
z:
	if base.F64_ne(l3, l3) != 0 {
		goto A
	}
	q = p
B:
	f = q
	goto i
y:
	p = 2147483647
	goto z
A:
	q = 0
	goto B
k:
	return 0
l:
	if !(f < d) {
		g = d - e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148043
	r = d - c
	s = f - e
	if r < s {
		goto C
	}
	t = s
D:
	g = t
	goto a
C:
	t = r
	goto D
}
func Fn918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, d, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, c, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, e, S, T int32
	_, _, _ = f, p, s
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146760
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if j&d != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146761
	l = Fn24961(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l1 != l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146762
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = Fn24794(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146763
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = Fn24794(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146764
	Fn24962(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146765
	v = Fn24811(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146766
	x = Fn24811(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= v {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146768
	z = Fn24811(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn24954(m, l1, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	if l1 == 0 {
		goto e
	}
	c = l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146770
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	C = Fn24942(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146771
	E = Fn24942(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn24943(m, c, C+E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146773
	H = Fn24964(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146774
	J = Fn24964(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn24965(m, c, H+J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146776
	N = Fn24968(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146777
	P = Fn24968(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn24969(m, c, N+P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146778
	e = Fn24961(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto f
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return
a:
	return
}
func Fn1088(m *base.Module, l0 int32) {
	a := m.M
	var k, l, b, n, o, d, p, q, r, s, t, u, e, v, w, x int32
	var f, y, z, g, A, h, B, C, i, D, j, E, F, G, c, H int32
	var I, J int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146745
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	p = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if p&d != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	if l0 != 0 {
		goto d
	}
	r = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if s&255 == r {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146749
	t = Fn24959(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146750
	e = Fn24959(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146751
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = Fn24961(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != l0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146752
	f = Fn24959(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn24962(m, f, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146754
	g = Fn536(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146755
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn24884(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146756
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn919(m, h, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146757
	i = Fn537(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146758
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn24883(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146759
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn919(m, j, l0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 32
		return
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146746
	c = Fn22911(m, 82582192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146747
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146748
	Fn22925(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, o, p, q, c, d, e, r, s, t, u, v int32
	var f, w, x, y, z, A, g, h, i, B, C, D, E, F, G, H int32
	var I int32
	_, _, _ = j, C, F
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 153863
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153864
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	if l1 <= p {
		goto e
	}
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if d == q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153865
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn24718(m, l1, d, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+780)) = e
	if e != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	g = 89374448
	h = 153867
	i = 153866
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = Fn24794(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	F = Fn24794(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = l1
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
a:
	return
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153868
	f = Fn24716(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+780)) = f
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = 89374452
	h = 153870
	i = 153869
	goto g
}
func Fn1282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, o, p, q, c, d, e, r, s, t, u, v int32
	var f, w, x, y, z, A, g, h, i, B, C, D, E, F, G, H int32
	var I int32
	_, _, _ = j, C, F
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 153170
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153171
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	if l1 <= p {
		goto e
	}
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if d == q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn24718(m, l1, d, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = e
	if e != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	g = 89374424
	h = 153174
	i = 153173
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = Fn24794(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	F = Fn24794(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = l1
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
a:
	return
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153175
	f = Fn24716(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = f
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = 89374428
	h = 153177
	i = 153176
	goto g
}
func Fn1359(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, c, l, n, o, e, p, q, f, r, s, t, u int32
	var v, d, w, x, y, g, z, A, h, B, C, D, E, F int32
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114630
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114631
	c = Fn22911(m, 82544760)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114632
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 518174919360512
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	f = 2048
	r = base.I32_div_s(c-q, f)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(l0-u, f)
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114633
	d = Fn22911(m, 82544760)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114634
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 518174919360512
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
		g = 0
		z = *(*int32)(unsafe.Add(a, _consts[2]))
		A = *(*int32)(unsafe.Add(a, _consts[3]))
		h = 2048
		B = base.I32_div_s(d-A, h)
		*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
		C = *(*int32)(unsafe.Add(a, _consts[2]))
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = base.I32_div_s(l0-D, h)
		*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
		F = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn1812(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, c, d int32
	a = *(*int32)(unsafe.Add(e, uint32(l1)+16))
	b = 5
	c = 10
	d = 70
	return (base.B2i32(a&8190 == 832) | (base.B2i32(uint32(a+-7789) < 4294959508) | base.B2i32(uint32(a+-3) < 314) | base.B2i32(uint32(a+-759) < 44) | base.B2i32(uint32(a+-805) < uint32(b)) | base.B2i32(uint32(a+-822) < 4)) | base.B2i32(uint32(a+-836) < uint32(b)) | base.B2i32(uint32(a+-847) < 16) | base.B2i32(uint32(a+-865) < uint32(c)) | base.B2i32(uint32(a+-877) < 6) | base.B2i32(uint32(a+-887) < 8) | base.B2i32(uint32(a+-903) < 21) | base.B2i32(uint32(a+-926) < 17) | base.B2i32(uint32(a+-945) < 266) | base.B2i32(uint32(a+-1213) < uint32(d)) | base.B2i32(uint32(a+-1285) < 232) | base.B2i32(uint32(a+-1519) < 28) | base.B2i32(uint32(a+-1559) < 166) | base.B2i32(uint32(a+-1727) < 18) | base.B2i32(uint32(a+-1751) < uint32(d)) | base.B2i32(uint32(a+-1823) < 330) | base.B2i32(uint32(a+-2155) < 2) | base.B2i32(uint32(a+-2167) < 288) | base.B2i32(uint32(a+-2457) < 54) | base.B2i32(uint32(a+-2513) < 32) | base.B2i32(uint32(a+-2547) < 336) | base.B2i32(uint32(a+-2885) < 904) | base.B2i32(uint32(a+-3797) < 3) | base.B2i32(uint32(a+-3802) < 38) | base.B2i32(uint32(a+-3842) < uint32(c)) | base.B2i32(uint32(a+-3854) < 42) | (base.B2i32(a == 3962) | base.B2i32(uint32(a+-3900) < 60)) ^ -1) & (base.B2i32(uint32(a+-3969) < 4294967294) & base.B2i32(uint32(a+-3991) < 4294967276)) & (base.B2i32(uint32(a+-4082) < 4294967207) & base.B2i32(uint32(a+-4249) < 4294967133)) & (base.B2i32(uint32(a+-4347) < 4294967200) & base.B2i32(uint32(a+-4973) < 4294966678)) & (base.B2i32(uint32(a+-5085) < 4294967186) & base.B2i32(uint32(a+-7165) < 4294965218)) & (base.B2i32(uint32(a+-7514) < 4294966949) & base.B2i32(uint32(a+-7785) < 4294967027))
}
func Fn1848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, h, o, p, q, r, s, t, c, e, f, d, u int32
	var v, w, x, y, z, i, j, A, g, B, C, D, E, F int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l4 < l3 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3123
	if l2 == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3124
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l3 < 0 {
		goto b
	}
	if r < l4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3125
	Fn1838(m, l0, l1, l1-l3+l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l4 <= l3 {
		goto e
	}
	c = l1
	e = l3
	f = l1 << 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3126
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l2, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3127
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3128
	if c < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z <= c {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32((d+13)&-2+f))) = uint16(x)
	i = 1
	j = e + i
	if l4 != j {
		c = c + i
		e = j
		f = f + 2
		goto f
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return l0
d:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3129
	g = Fn22911(m, 82571680)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3130
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1610(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3131
	Fn22925(m, g)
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
func Fn2054(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, g, k, s, t, u, e, v, l, c, d, h, w int32
	var i, x, y, z, A, B, C, j, D, f, E, F, n, G, o, H int32
	var I int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	g = l0 + 128
	if 255 < uint32(g) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	if k != 0 {
		f = k
		goto b
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1737
	t = Fn25510(m, 82587664)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = Fn22907(m, t, 256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1738
	if e == 0 {
		goto f
	}
	l = 0
	c = e
	d = l
	h = l
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= d {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1739
	i = Fn22911(m, 82587664)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d + -128
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1741
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= d {
		goto c
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+h))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1738
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j != 0 {
		c = j
		d = d + 1
		h = h + 4
		goto g
	}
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
c:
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
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1744
	n = Fn22911(m, 82587664)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l0
	o = n
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1743
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E <= g {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+g<<2)))
	o = F
	goto d
a:
	return 0
}
func Fn2224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, d, n, g, o, e, f, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _ = h, r, w
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l1 < 65536 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2899
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn1845(m, l0, k+2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2901
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2902
	if c < 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n <= c {
		goto a
	}
	g = 1
	o = int32(uint32(l1+983040)>>10)&1023 | -10240
	*(*uint16)(unsafe.Add(a, uint32((d+13)&-2+c<<(uint(g)%32)))) = uint16(o)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2904
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2905
	if e < 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p <= e {
		goto a
	}
	q = l1&1023 | -9216
	*(*uint16)(unsafe.Add(a, uint32((f+13)&-2+e<<1))) = uint16(q)
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 48
	return l0
a:
	Fn22930(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2907
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 13344463388672
	r = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(t+s<<3)+136))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, u, l1&65535)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto e
	}
b:
	return 0
}
func Fn2463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, g, k, l, f, n, o, c, p, q, r, d, s, t int32
	var u, v, e, w, x, y, z, A, h, B, C, D, E int32
	_, _, _ = t, x, z
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l1 < i {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k < l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return l0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3969
	f = Fn22911(m, 82573472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3970
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3971
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3972
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	d = Fn1572(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3973
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3974
	t = Fn1626(m, d, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3975
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	e = Fn1572(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3976
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3977
	x = Fn1626(m, e, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3978
	z = Fn1586(m, e, 93)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1605(m, f, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3981
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, f)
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
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, f, g, l, n, o, h, p, q, r, i, c, s, t int32
	var u, d, v, w, x, e, y, z, A, B int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l3 == j {
		i = f
		goto d
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3952
	if l0 == g {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if l != 0 {
		goto e
	}
	if l3|l2 < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3953
	if l1 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n < l3+l2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3954
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o-h < l3 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryCopy(m, p+h, (l1+15)&-4+l2, l3)
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + l3
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = r
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return l0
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3961
	e = Fn22911(m, 82600040)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3962
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3963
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3958
	d = Fn22911(m, 82571680)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3959
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3960
	Fn22925(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3955
	c = Fn22911(m, 82599272)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3956
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1610(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3957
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
	return 0
}
func Fn2604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var n, o, b, p, q, i, j, f, d, g, r, s, t, e, u, v int32
	var w, x, k, y, z, l, c, A, B, C, D, E, h, F int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if q == n {
		c = l2
		goto a
	}
	i = l2 + 2
	if l3 < i {
		goto g
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95532
	if l1 == j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95533
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l2 < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f <= l2 {
		goto b
	}
	d = l2 + 1
	g = l1 + 12
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g+l2))))
	switch r + -254 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		c = l2
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95539
	B = Fn2605(m, b, l1, c, l3, l4, l5, l6, l7)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	h = B
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return h
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(l)
	c = i
	goto a
b:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95536
	if l7 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95538
	e = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if w < x {
		goto k
	}
	k = v
l:
	h = k
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95535
	if uint32(f) <= uint32(d) {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
	if t != 254 {
		c = l2
		goto a
	}
	l = 1
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95534
	if uint32(f) <= uint32(d) {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
	if s != 255 {
		c = l2
		goto a
	}
	l = 0
	goto f
k:
	k = u
	goto l
c:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95540
	D = Fn2606(m, b, l1, c, l3, l4, l5, l6, l7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	h = D
	goto e
}
func Fn2957(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, r, s, c, f, g, t, u, v int32
	var h, w, i, x, y, e, z, A, B, C, D, E, d, F, G int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 == j {
		goto d
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if q&-2 != 426 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53163
	r = Fn2947(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53165
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	g = Fn2960(m, f, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = Fn2941(m, l0, c, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53171
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53171
	e = Fn2909(m, l1, l0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53172
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto g
	}
	d = 0
	goto b
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53168
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	h = Fn2905(m, c, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53169
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	x = Fn2941(m, l0, h, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if C&-2 == 3852 {
		d = e
		goto b
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto b
}
func Fn3402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, g, r, s, c, h, t, u, v, w int32
	var x, y, z, A, i, B, C, d, e, j, D, E, f, F, G int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90971
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if o&1 != 0 {
		goto d
	}
	Fn3279(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90972
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l1 == q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90973
	r = Fn2945(m, l1, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90974
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 1
	t = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if t&h != 0 {
		goto f
	}
	Fn3283(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	if c == v {
		f = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	if c != w {
		goto g
	}
	d = 89435532
	e = 90979
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	D = Fn2945(m, l1, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return f
a:
	return 0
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
g:
	x = *(*int32)(unsafe.Add(a, _consts[23]))
	if c == x {
		d = 89435592
		e = 90978
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90975
	y = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if y&1 != 0 {
		goto h
	}
	Fn3287(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	A = 0
	i = 89435540
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	if c == B {
		d = i
		e = 90977
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	if c != C {
		f = A
		goto b
	}
	d = i
	e = 90976
	goto c
}
func Fn3510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, d, k, l, n, e, o, p, q, f, r, s, t int32
	var u, c, v, w, x, y, z, A, B, C, h, D, E, F, G, H int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65794604007426
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != l {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 <= n {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15322
	e = Fn22911(m, 82571680)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15323
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15324
	Fn22925(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15320
	c = Fn22911(m, 82650640)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15321
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+148))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, w+l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C + h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15325
	f = Fn22911(m, 82650384)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15326
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15327
	Fn22925(m, f)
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
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, e, r, s, t, u, d, v, w, x int32
	var y, z, A, B, C, D, f, E, F, G, c, h, H, g, I, J int32
	var K, i, L, N, O, j, P, Q int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2781
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+104))
	e = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2783
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	d = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2784
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2785
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+108))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	j = 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return j
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = 1
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2786
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	f = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2789
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if base.B2i32(uint32(c+-1497) < 6794)&base.B2i32(uint32(c+-1509) < 4294967294)&(base.B2i32(uint32(c+-3969) < 4294964840)&base.B2i32(uint32(c+-4347) < 4294966920))&base.B2i32(uint32(c+-6365) < 4294965282)&(base.B2i32(uint32(c+-7025) < 4294966638)&base.B2i32(uint32(c+-8289) < 4294966034)) != 0 {
		g = f
		goto g
	}
	h = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	g = h
g:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+116))
	i = m.T0[K].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2790
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	N = Fn3990(m, l1, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn3617(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, q, r, s, t, u, v, w, x, c, y, e int32
	var d, i, f, g, j, z, A, B, k, C, D, E, F, G, H, h int32
	var I, J, K int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3249
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3251
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+116))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn3412(m, l0, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3252
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3253
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	d = e
	i = -1
	f = 0
c:
	g = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j <= g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3254
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3255
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	k = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3256
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D <= g {
		goto e
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(d-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4+f))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3253
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		d = h
		i = g
		f = f + 4
		goto c
	}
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
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
e:
	Fn22930(m)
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
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, b, p, q, r, s, f, g, d, c, t, h, i, j, u int32
	var v, w, x, y, k, e, z, A, B, C, D, l, E, F, G, H int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3271
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	Fn3623(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3272
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn3420(m, l0, r+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f <= l1 {
		goto d
	}
	g = f << 2
	d = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3273
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3274
	if d < 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < d {
		goto a
	}
	h = -4
	i = (c+15)&h + g
	j = *(*int32)(unsafe.Add(a, uint32(i+h)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= d {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	k = d + -1
	if l1 < k {
		g = g + -4
		d = k
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3276
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3277
	if l1 < 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z <= l1 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(e-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4+l1<<2))) = l2
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + l
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F + l
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, k, l, g, v, w, h, n, i, o, j, p, c int32
	var d, e, x, q, y, f, z, A, r, B, C, D, E int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4454
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if l1 == s {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4455
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l < k {
		goto d
	}
	g = l
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4456
	v = base.I32_div_s(g+31, int32(32))
	Fn3664(m, l0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4457
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4458
	if i == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4459
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if n < o {
		goto f
	}
	j = o
g:
	if j < 1 {
		goto h
	}
	p = 0
	c = p
	d = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4460
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4461
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x <= d {
		goto c
	}
	q = (e+15)&-4 + c
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4462
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4463
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z <= d {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+c)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A ^ y
	r = d + 1
	if j != r {
		c = c + 4
		d = r
		goto i
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4464
	Fn3667(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
c:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	g = k
	goto e
b:
	return
f:
	j = n
	goto g
}
func Fn3952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, q, b, r, s, t, u, c, v, w, d, k, g, x, l, e int32
	var h, y, z, A, n, B, i, C, D, o, E, F, G, p, H, I int32
	var J, f, K, L int32
	j = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l1 == j {
		f = j
		goto b
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if base.B2i32(uint32(c+-1497) < 6794)&base.B2i32(uint32(c+-1509) < 4294967294)&(base.B2i32(uint32(c+-3969) < 4294964840)&base.B2i32(uint32(c+-4347) < 4294966920))&base.B2i32(uint32(c+-6365) < 4294965282)&(base.B2i32(uint32(c+-7025) < 4294966638)&base.B2i32(uint32(c+-8289) < 4294966034)) == 0 {
		f = s
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40261
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if base.B2i32(uint32(d+-1497) < 6794)&base.B2i32(uint32(d+-1509) < 4294967294)&(base.B2i32(uint32(d+-3969) < 4294964840)&base.B2i32(uint32(d+-4347) < 4294966920))&base.B2i32(uint32(d+-6365) < 4294965282)&(base.B2i32(uint32(d+-7025) < 4294966638)&base.B2i32(uint32(d+-8289) < 4294966034)) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	e = l1
	h = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40263
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+116))
	n = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if h == 0 {
		goto c
	}
	i = Fn3385(m, h, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40266
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40267
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+140))
	p = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40268
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	I = Fn3990(m, o, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		f = 1
		goto b
	}
f:
	f = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return f
c:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40262
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if g == 0 {
		goto c
	}
	e = g
	h = l
	goto e
a:
	return 0
}
func Fn4042(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, k, l, b, n, h, o, c, p, q, r, e, s, f, t, i int32
	var u, d, v, w, x, y, z, A, j, B, C, D, E, F, G, H int32
	var I int32
	_, _, _ = k, w, z
	g = l1
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 20886
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	h = Fn1583(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20887
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20888
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20889
	r = *(*int32)(unsafe.Add(a, _consts[27]))
	e = Fn1572(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20891
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20893
	if f == i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	d = Fn1572(m, f, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20894
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20895
	w = Fn1586(m, d, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20896
	y = *(*int32)(unsafe.Add(a, _consts[29]))
	z = Fn1572(m, d, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 20897
	j = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20898
	Fn1605(m, l0, j)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(g)
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[2]))
		F = *(*int32)(unsafe.Add(a, _consts[3]))
		G = base.I32_div_s(l0-F, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return
	}
a:
	return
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
}
func Fn4712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, d, r, g, h, s, t, u, v, w, i, x, j int32
	var k, e, y, f, z, A, B, C, D, E, F, l, c, G, H int32
	var n int64
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 167619688660997
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if l0 == o {
		goto b
	}
	d = Fn4711(m, l0, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39028
	if l3 == 0 {
		goto b
	}
	g = -1
	if d == 0 {
		c = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39029
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	s = Fn1709(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h < s+l1 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39030
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39031
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+68))
	i = m.T0[w].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h < l1 {
		c = g
		goto c
	}
	j = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39032
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39033
	k = -1
	e = Fn2170(m, i, d, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e < 0 {
		c = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39035
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39036
	C = Fn1709(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, C+e, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= -1 {
		goto f
	}
	c = e
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 48
	return c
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
	return 0
d:
	c = k
	goto c
f:
	l = e + 1
	if l <= h {
		j = l
		goto e
	}
	goto d
	goto d
}
func Fn4886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, e, s, f, t, u, v, g, w int32
	var c, x, y, z, A, B, d, C, D, E, F, G, h, i, H, j int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14889
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l3 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14890
	if l2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14891
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+104))
	e = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14892
	if base.B2i32(e&64512 == 55296) == 0 {
		goto c
	}
	f = l1 + 1
	if o <= f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14893
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	g = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l2, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14894
	if base.B2i32(g&64512 == 56320) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14896
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14897
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, e<<10&1047552|g&1023+65536)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 2
	i = A
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	if i != 0 {
		goto e
	}
	j = h
f:
	return j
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
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14899
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+100))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 1
	i = F
	goto d
e:
	j = -1
	goto f
}
func Fn5249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, t, u, v, w, x, c, h, i int32
	var j, y, f, z, g, A, B, C, e, D, E, F, G, H, k, I int32
	var J, d, K, L int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l3 == l {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(r+-1) < 2) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39216
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(u+s<<3)+16))
	if uint32(v+-1) < 2 {
		c = l3
		goto e
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
e:
	if l2 < l1 {
		d = -1
		goto b
	}
	h = 0
	if h < l1 {
		goto f
	}
	i = h
g:
	j = l2
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39217
	if c == 0 {
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39218
	f = Fn1731(m, c, y, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = f + -1
	if i <= g {
		goto i
	}
	d = -1
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return d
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39222
	I = Fn4671(m, l0, l1, l2, l3, l4)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		d = I
		goto b
	}
a:
	return 0
f:
	i = l1
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39219
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	B = Fn1702(m, c, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39221
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+116))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, f+1, l3, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if -1 < G {
		d = g
		goto b
	}
j:
	k = f + -2
	if l1 <= k {
		j = k
		goto h
	}
	d = -1
	goto b
}
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, k, b, l, c, h, i, n, o, p, q, r, d, j, s, t int32
	var e, u, v, w, f, x, y, z, A int32
	_ = q
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169428
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto c
	}
	if l3|l2 < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < l2 {
		goto b
	}
	if h-l2 < l3 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169431
	j = c
f:
	Fn215(m, j, l1, l2, l3, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169435
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn22911(m, 82587408)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169436
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169437
	Fn22925(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169432
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 82572448)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169433
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169434
	Fn22925(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169429
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	q = Fn167(m, c, o, 15, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169431
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	j = d
	goto f
a:
	return
}
func Fn5650(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, n, b, o, e, h, p, q, i, j, f, r, k, l, d, s int32
	var t, c, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_, _, _, _ = v, x, z, B
	g = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 52480205389827
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == g {
		goto b
	}
	h = Fn2002(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12220
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	q = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == q {
		k = g
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 12230
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = r
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12221
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	d = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12222
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12223
	c = Fn1572(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12224
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12225
	v = Fn1586(m, c, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12226
	x = Fn1626(m, c, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12227
	z = Fn1586(m, c, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12228
	B = Fn1572(m, c, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 12229
	D = Fn1573(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 48
	return D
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
func Fn5658(m *base.Module) {
	a := m.M
	var b, c int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = b
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, _consts[32])) = b
	*(*int32)(unsafe.Add(a, _consts[33])) = b
	*(*int32)(unsafe.Add(a, _consts[34])) = b
	*(*int32)(unsafe.Add(a, _consts[35])) = b
	*(*int32)(unsafe.Add(a, _consts[36])) = b
	*(*int32)(unsafe.Add(a, _consts[37])) = b
	*(*int32)(unsafe.Add(a, _consts[38])) = b
	*(*int32)(unsafe.Add(a, _consts[39])) = b
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	*(*int32)(unsafe.Add(a, _consts[41])) = b
	*(*int32)(unsafe.Add(a, _consts[42])) = b
	*(*int32)(unsafe.Add(a, _consts[43])) = b
	*(*int32)(unsafe.Add(a, _consts[44])) = b
	*(*int32)(unsafe.Add(a, _consts[45])) = b
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	*(*int32)(unsafe.Add(a, _consts[47])) = b
	*(*int32)(unsafe.Add(a, _consts[48])) = b
	*(*int32)(unsafe.Add(a, _consts[49])) = 10000
	*(*int32)(unsafe.Add(a, _consts[50])) = b
	*(*int32)(unsafe.Add(a, _consts[51])) = b
	*(*int32)(unsafe.Add(a, _consts[52])) = b
	*(*int32)(unsafe.Add(a, _consts[53])) = b
	*(*int32)(unsafe.Add(a, _consts[54])) = b
	*(*int32)(unsafe.Add(a, _consts[55])) = b
	*(*int32)(unsafe.Add(a, _consts[56])) = b
	*(*int32)(unsafe.Add(a, _consts[57])) = b
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	*(*int32)(unsafe.Add(a, _consts[59])) = b
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	*(*int32)(unsafe.Add(a, _consts[61])) = b
	*(*int32)(unsafe.Add(a, _consts[62])) = b
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	*(*int32)(unsafe.Add(a, _consts[65])) = b
	*(*int32)(unsafe.Add(a, _consts[66])) = b
	c = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[68])) = c
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	Fn25600(m, 82753920, 38)
	a = m.M
	return
}
func Fn6487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, h, r, s, i, t, c, u, v, w, d, x int32
	var e, y, j, z, f, A, g, B, k, C, D, E, F, G, H, I int32
	var l int64
	_ = D
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 312385856339972
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72734
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[70]))
	h = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	i = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72736
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72738
	w = *(*int32)(unsafe.Add(a, _consts[72]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72742
	if e == j {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72744
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72746
	if g == k {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[74]))
	D = Fn1572(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 72747
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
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
a:
	return 0
}
func Fn6862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, d, n, o, p, q, f, c, r, s, t, e, u int32
	var i, v, w, g, x, y, h, z, A, B, C, D, E, F, G int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 834430541234179
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+148))
	m.T0[p].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194283
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194284
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194285
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(s < t) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194286
	e = Fn3478(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194287
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	i = 0
	if e == i {
		h = i
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(g+-8041) < 2 {
		goto d
	}
	if uint32(g+-8045) < 4294967086 {
		goto d
	}
	if 87 < uint32(g+-7951) {
		h = e
		goto c
	}
d:
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194288
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194289
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+120))
	m.T0[B].(func(*base.Module, int32, int32))(m, l1, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194285
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D < E {
		goto f
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return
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
	return
}
func Fn7440(m *base.Module, l0 int32) {
	a := m.M
	var i, k, b, l, g, d, n, o, p, q, c, r, s, t, u, v int32
	var w, x, y, z, e, A, B, C, f, j, D, h, E, F, G, H int32
	var I, J, K, L, N, O, P int32
	i = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 810176860913666
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == i {
		goto b
	}
	d = Fn4076(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	c = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188637
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188638
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188639
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	e = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188642
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if base.B2i32(uint32(f+-4029) < 3552)&base.B2i32(uint32(f+-4261) < 4294967076)&(base.B2i32(uint32(f+-4849) < 4294966740)&base.B2i32(uint32(f+-7579) < 4294964578)) != 0 {
		h = e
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
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+200))
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188638
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+108))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto d
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, f, c, q, g, d, r, s, t, u, h, v int32
	var w, x, y, z, i, l, j, k, A, B, C, D, E int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 904812170313731
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210670
	f = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn6611(m, f, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210671
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == r {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if g != s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210673
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if c == 0 {
		goto b
	}
	t = Fn6758(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = t
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210680
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == l {
		goto b
	}
	k = Fn7498(m, j, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	B = Fn12188(m, k, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210678
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if c == 0 {
		goto b
	}
	y = Fn6760(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = y
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 210674
	h = Fn22911(m, 82587408)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210675
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210676
	Fn22925(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, f, o, p, g, q, r, d, s, t, u int32
	var h, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205258
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn7257(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205259
	if c == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205260
	x = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.F64_ne(x, float64(2.2250738585072014e-308)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205261
	f = Fn22911(m, 82797704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205262
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	z = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205263
	A = *(*float64)(unsafe.Add(a, uint32(c)+24))
	B = *(*float64)(unsafe.Add(a, uint32(c)+32))
	C = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Fn6731(m, f, y, base.F64_add(e, z), A, base.F64_add(e, B), base.F64_add(e, C))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205267
	H = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	I = Fn6769(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = base.F64_sub(H, I)
	if base.F64_gt(i, float64(0)) == 0 {
		h = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205268
	t = Fn6765(m, d, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = t
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return h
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205264
	g = Fn22911(m, 82797704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	E = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205266
	F = *(*float64)(unsafe.Add(a, uint32(c)+24))
	G = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Fn6731(m, g, D, base.F64_add(e, E), F, base.F64_add(e, G), float64(2.2250738585072014e-308))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = g
	goto d
}
func Fn8350(m *base.Module) int32 {
	a := m.M
	var i, j, b, k, f, l, n, o, g, p, q, r, c, s, t, u int32
	var v, w, x, y, d, e, z, A, B, h, C, D, E, F, G, H int32
	var I, J, K, L, N, O int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64689
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[75]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = f | 1
	Fn8349(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64690
	n = Fn25522(m, 82865816)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = Fn1569(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64691
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = Fn25510(m, 83183456)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = Fn15630(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64693
	e = Fn22911(m, 83202184)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64694
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	A = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn15622(m, e, A)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	F = Fn15631(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64696
	L = Fn15228(m, g, c)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
		return L
	}
a:
	return 0
}
func Fn8446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, i, t, d, u, v, e, w, f, x, g, y, j int32
	var z, A, k, l, c, B, C, D, n, h, E, o, F, G, H, I int32
	var J int32
	var p int64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 285520835903492
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if l1 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66479
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	i = Fn15667(m, l1, l2, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66480
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	d = Fn8449(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[77]))
	if e == v {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66487
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = e
d:
	h = Fn5061(m, n, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66489
	if h == o {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[78]))
	G = Fn5020(m, h, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return G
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66481
	w = *(*int32)(unsafe.Add(a, _consts[79]))
	f = Fn5116(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66482
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn5127(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66483
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	j = Fn5133(m, f, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66484
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	A = *(*int32)(unsafe.Add(a, _consts[79]))
	k = 0
	l = -1
	c = Fn5102(m, A, k, j, k, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn5103(m, f, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66487
	if c == D {
		goto b
	}
	n = c
	goto d
}
func Fn8711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, d, s, c, e, t, u, f, v, g int32
	var w, x, h, i, j, y, z, A, B, C, D, E, F, G int32
	var k int64
	_, _ = l, x
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 360107237965828
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83845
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
c:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(r+-1429) < 50) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83846
	e = Fn5530(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83847
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83848
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	u = *(*int32)(unsafe.Add(a, _consts[80]))
	f = Fn15668(m, l3, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83849
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn12457(m, e, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83850
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn5793(m, g, i, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83851
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+372))
	m.T0[B].(func(*base.Module, int32, int32))(m, c, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 83852
	D = Fn8460(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return D
d:
	d = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83845
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	c = d
	goto e
a:
	return 0
}
func Fn8875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, h, r, s, i, t, c, u, v, w, d, x int32
	var e, y, j, z, f, A, g, B, k, C, D, E, F, G, H, I int32
	var l int64
	_ = D
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 203401061203972
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47359
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[83]))
	h = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47360
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	i = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47361
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47362
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47363
	w = *(*int32)(unsafe.Add(a, _consts[85]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47365
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47367
	if e == j {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[86]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47369
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47371
	if g == k {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[87]))
	D = Fn1572(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 47372
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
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
a:
	return 0
}
func Fn8881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, h, r, s, i, t, c, u, v, w, d, x int32
	var e, y, j, z, f, A, g, B, k, C, D, E, F, G, H, I int32
	var l int64
	_ = D
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 202473348268036
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47143
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[83]))
	h = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47144
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	i = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47145
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47146
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47147
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47151
	if e == j {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[86]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47153
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 47155
	if g == k {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[87]))
	D = Fn1572(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 47156
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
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
a:
	return 0
}
func Fn9015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, k, l, c, n, o, p, q, r, s, d, t int32
	var u, v, w, x, y, e, z, A, B, C, D, E, f, F, G, H int32
	var I, J, K, L int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4960
	c = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4961
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4962
	d = Fn22911(m, 82648584)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3962(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4964
	e = Fn22911(m, 82686584)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4965
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn4392(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(l0-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4966
	f = Fn22911(m, 82646704)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4967
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3419(m, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[2]))
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		K = base.I32_div_s(l0-J, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
		L = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, e, E, F, G, H int32
	var I, J, K int32
	_, _, _, _, _, _, _ = f, l, q, t, v, B, F
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 68484
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68485
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68486
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68487
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68488
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[90]))
	d = Fn15667(m, l1, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = Fn1723(m, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68490
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68491
	v = Fn1723(m, c, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68492
	x = *(*int32)(unsafe.Add(a, _consts[92]))
	y = Fn15667(m, l1, x, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68493
	A = *(*int32)(unsafe.Add(a, _consts[93]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68494
	D = *(*int32)(unsafe.Add(a, _consts[92]))
	e = Fn15667(m, l1, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 68495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	F = Fn1723(m, c, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 68496
	H = Fn1573(m, c)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return H
	}
a:
	return 0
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
}
func Fn9246(m *base.Module) {
	a := m.M
	var q, r, b, s, t, u, d, v, h, w, x, y, z, A, B, C int32
	var D, E, F, i, e, G, f, g, j, k, l, H, n, I, J, c int32
	var K, o, L, p, N, O, P, Q, R int32
	var S, T, U int64
	_ = Q
	q = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 61054
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = Fn25510(m, 82575928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = Fn22907(m, t, 14)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 16
	S = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b+h))) = S
	w = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = w
	x = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = x
	T = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = T
	y = 40
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b+y))) = z
	A = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = A
	U = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = U
	B = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = F - h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if i < 1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = G
	j = i
c:
	k = 4
	l = g + k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	n = j + -1
	if n != 0 {
		f = f + k
		g = l
		j = n
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 61055
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	I = Fn3469(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = I
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 61056
	c = Fn22911(m, 82755664)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 61057
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	o = Fn22911(m, 82905480)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = 61058
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
		p = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
		N = *(*int32)(unsafe.Add(a, _consts[2]))
		O = *(*int32)(unsafe.Add(a, _consts[3]))
		P = base.I32_div_s(c-O, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		Q = 0
		*(*int32)(unsafe.Add(a, _consts[106])) = c
		R = *(*int32)(unsafe.Add(a, uint32(b)+56))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 80
		return
	}
a:
	return
}
func Fn9368(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = b
	*(*int32)(unsafe.Add(a, _consts[108])) = b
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
	*(*int32)(unsafe.Add(a, _consts[144])) = b
	*(*int32)(unsafe.Add(a, _consts[145])) = b
	*(*int32)(unsafe.Add(a, _consts[146])) = b
	*(*int32)(unsafe.Add(a, _consts[147])) = b
	Fn25600(m, 82909984, 41)
	a = m.M
	return
}
func Fn9477(m *base.Module) {
	a := m.M
	var o, p, b, q, h, r, d, s, e, t, i, u, v, j, k, w int32
	var x, y, l, f, z, c, A, n, B, C, D, E, F, G int32
	var g int64
	_, _ = o, F
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 751524787519494
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = *(*int32)(unsafe.Add(a, _consts[148]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = h | 1
	Fn9477(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174979
	d = Fn5123(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn5127(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174981
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = Fn5133(m, d, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174982
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	v = *(*int32)(unsafe.Add(a, _consts[149]))
	j = 0
	k = Fn5102(m, v, j, i, 1, -1, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174983
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	y = *(*int32)(unsafe.Add(a, _consts[151]))
	l = 0
	f = Fn5117(m, x, y, 1, 2, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	c = Fn5126(m, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174985
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	n = Fn5133(m, f, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174986
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	Fn5103(m, d, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 174987
	Fn5103(m, f, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 174988
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn5103(m, c, e)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = 0
		*(*int32)(unsafe.Add(a, _consts[152])) = k
		G = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn9541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, y, f, z, i, c, A, B, C, g, D, E, F, G int32
	var l, H, n, h, I, J, K, j, L, N, O, P int32
	var o, p, q, e, d, r, s, k, Q, t, u, v float64
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177956
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	f = Fn9542(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177957
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(f)+16))
	p = *(*float64)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177959
	if i == 0 {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177960
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177961
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(B < C) == 0 {
		u = o
		v = p
		goto e
	}
	q = o
	e = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177962
	g = Fn3478(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177965
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if G&-2 == 1856 {
		n = g
		goto g
	}
	l = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
g:
	h = Fn13616(m, n, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_ne(d, d) != 0 {
		s = d
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	k = e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177961
	Q = *(*float64)(unsafe.Add(a, uint32(h)+16))
	t = base.F64_add(q, Q)
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if J < K {
		q = t
		e = k
		goto f
	}
	u = t
	v = k
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177967
	j = Fn22911(m, 83101624)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177968
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn13485(m, j, v, u)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
		return j
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = s
	goto h
c:
	if base.F64_ge(d, e) != 0 {
		goto i
	}
	r = e
j:
	s = r
	goto d
i:
	r = d
	goto j
}
func Fn9566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, v, b, i, d, j, k, e, c, f, g, w, l, x, n, y int32
	var o, p, q, r, z, A, B, C, s, D, E, t, F int32
	var u float64
	h = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 758491224473604
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l1 == h {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = base.F64_sqrt(base.F64_convert_i32_s(d))
	if base.F64_lt(base.F64_abs(u), float64(2.147483648e+09)) == 0 {
		goto c
	}
	e = base.I32_trunc_sat_f64_s(u)
d:
	if d < 2 {
		t = i
		goto e
	}
	c = 1
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	g = Fn3618(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e+base.B2i32(e*e != d)+f == c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176603
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	l = Fn3618(m, l1, c+-1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176604
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l2 == 0 {
		goto b
	}
	o = l
	p = f
	q = 100
	r = 176605
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3+q)))
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, l2, o, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = c + 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s < D {
		c = s
		f = p
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	t = E
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = t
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
	if d != 0 {
		goto i
	}
	j = -2147483648
j:
	if d < 0 {
		goto k
	}
	k = j
l:
	e = k
	goto d
i:
	j = 2147483647
	goto j
k:
	k = 0
	goto l
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	n = Fn3618(m, l1, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176607
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l2 == 0 {
		goto b
	}
	o = n
	p = c
	q = 104
	r = 176608
	goto h
}
func Fn9578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, u, f, d, v, w, x, g, j, y, h int32
	var e, z, k, A, B, C, l, D, i, E, F, G, n, H, I int32
	var o int64
	var p, J float64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 803343567945732
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	c = Fn22911(m, 83101624)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187044
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	p = float64(0)
	Fn13485(m, c, p, p)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187046
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	d = Fn11882(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187047
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187048
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	w = Fn11885(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		n = c
		goto c
	}
	g = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187049
	j = Fn11886(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187051
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	e = Fn9570(m, h, j, J)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187053
	if e == k {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+152))
	l = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187055
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if g == 0 {
		goto b
	}
	i = Fn13584(m, g, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187048
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	F = Fn11885(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		g = i
		goto d
	}
	n = i
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return n
a:
	return 0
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
}
func Fn11583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, j, b, k, e, l, h, n, o, p, f, q, r, s, t, u int32
	var c, v, w, x, y, z, d, A, B, C, D, E, F, G, H, I int32
	var i, J, K int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127916
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127917
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = Fn10774(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127918
	h = Fn11775(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127920
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == 0 {
		goto b
	}
	o = Fn2927(m, e, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if o != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127921
	f = 0
	if l2 == f {
		c = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-6021) < 8 {
		c = l2
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127922
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		d = f
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-5067) < 2 {
		d = l3
		goto d
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127924
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+152))
	m.T0[C].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127925
	E = Fn8460(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = E
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return i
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127926
	G = *(*int32)(unsafe.Add(a, _consts[153]))
	H = Fn8458(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
	goto f
}
func Fn11604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, j, b, k, e, l, h, n, o, p, f, q, r, s, t, u int32
	var c, v, w, x, y, z, d, A, B, C, D, E, F, G, H, I int32
	var i, J, K int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127363
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127364
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = Fn10774(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127365
	h = Fn11775(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127367
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == 0 {
		goto b
	}
	o = Fn2927(m, e, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if o != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127368
	f = 0
	if l2 == f {
		c = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-6021) < 8 {
		c = l2
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127369
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		d = f
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-5067) < 2 {
		d = l3
		goto d
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127371
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+192))
	m.T0[C].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127372
	E = Fn8460(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = E
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return i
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127373
	G = *(*int32)(unsafe.Add(a, _consts[153]))
	H = Fn8458(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
	goto f
}
func Fn11959(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, d, s, g, j, h, t, u, v, k, w, e, i int32
	var x, l, n, y, z, c, A, B, C, o, f, D, E, F, G, H int32
	_, _ = p, t
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != s {
		c = d
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == -1 {
		k = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44423
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	t = Fn1822(m, h, j, g, d-g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = v
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44424
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44426
	if i == 0 {
		goto a
	}
	l = 0
	n = Fn1815(m, i, e, l, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	if n != -1 {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	z = 3
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(z)
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return
d:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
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
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if A != 10 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + C
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 1
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44427
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44428
	if c < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D <= c {
		goto d
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32((f+13)&-2+c<<1))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(E)
	goto f
b:
	return
}
func Fn12078(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, h, s, i, j, t, k, l, u, c, v, w, d int32
	var x, y, e, z, f, A, n, B, g, C, D, E, F, G, H, I int32
	var o int64
	_, _ = p, D
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 436390152110084
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	h = Fn1568(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101606
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn1583(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101607
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = Fn1583(m, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101608
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101609
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101610
	d = Fn1572(m, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101612
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[154]))
	e = Fn1572(m, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101614
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101616
	if f == n {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[155]))
	g = Fn1572(m, f, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101618
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	D = Fn1572(m, g, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 101619
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return F
	}
a:
	return 0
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
}
func Fn12079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, d, h, p, i, j, q, r, s, c, t, e, f int32
	var u, v, w, x, y, g, z, A, B, k, C, D, E, F, G int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn12395(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l1 == 0 {
		goto b
	}
	i = h
	j = 101622
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+192))
	c = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101625
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn12395(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	v = Fn12321(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101629
	g = v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+192))
	k = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101633
	D = Fn12080(m, l0, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return D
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101623
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto b
	}
	i = d
	j = 101624
	goto d
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101630
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	x = Fn12321(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101632
	g = x
	goto f
}
func Fn12324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, q, r, d, s, t, c int32
	var u, v, w, x, y, z, A, B, C, D, f, E, F, G, H, I int32
	var e, J, K int32
	_ = w
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22049
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+188))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22050
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+180))
	d = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22051
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22052
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22053
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1571(m, c, 9)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22054
	w = Fn1586(m, c, 35)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22055
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12227(m, c, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22056
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn12227(m, c, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22057
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn12227(m, c, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == 255 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22058
	Fn12227(m, c, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22059
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[156]))
	e = I
	goto b
a:
	return 0
e:
	H = *(*int32)(unsafe.Add(a, _consts[156]))
	e = H
	goto b
}
func Fn12396(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, f, g, o, p, q, r, c, s, t, u, v, d int32
	var w, e, x, y, z, h, A, B, C, i, D, j, E, F int32
	_, _, _ = k, y, B
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18264
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[157]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = g | 1
	Fn12307(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18265
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18266
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+164))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18269
	e = Fn12395(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 94639604367360
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	h = Fn22911(m, 83047784)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	j = h
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 48
	return j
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18272
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 94639604367360
	i = Fn22911(m, 83047784)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	j = i
	goto e
}
func Fn12803(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, h, i, p, q, r, c, s, t, d, u int32
	var v, w, e, x, j, y, z, f, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _ = k, v, y, B, D
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184607
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = Fn1568(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184608
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn1583(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184609
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+13)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184610
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184611
	d = Fn1572(m, c, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184612
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184613
	v = Fn1586(m, d, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184614
	e = Fn1572(m, d, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184615
	if e == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184616
	y = Fn1586(m, e, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184617
	f = Fn2225(m, e, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184618
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184619
	B = Fn1586(m, f, 32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184620
	D = Fn2225(m, f, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184621
	F = Fn1573(m, c)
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
}
func Fn12884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, h, p, c, q, r, s, e, t, i, u int32
	var v, w, x, y, f, z, A, B, g, C, D, E, j, F, G, H int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182344
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = Fn22911(m, 83063152)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182345
	h = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn12570(m, d, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182347
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l0 == 0 {
		goto b
	}
	c = Fn3477(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182348
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182349
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(r < s) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182350
	e = Fn3478(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182352
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = 0
	if e == i {
		f = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-6801) {
		f = e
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
	Fn12572(m, d, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182349
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182353
	g = Fn22911(m, 83058936)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182354
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	D = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if D&1 != 0 {
		goto f
	}
	Fn12095(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182355
	j = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn12462(m, g, d, j, l1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 32
		return g
	}
a:
	return 0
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
}
func Fn12915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, k, l, n, d, o, p, q, r, c, s, t, u int32
	var v, w, x, y, z, A, B, C, D, f, e, E, F, G, h, H int32
	var I, J, K, L int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25555
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25556
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+164))
	d = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25558
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+96))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25559
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25560
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+188))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25561
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(A+y<<3)+204))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25563
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+184))
	h = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25564
	I = Fn12916(m, l0, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return I
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn13259(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64, l7 float64) {
	a := m.M
	var u, v, b, f, w, x, c, y, z, i, A, B, C, j, D, E int32
	var F, g, G, H, I, k, l, n, J, o, p, q, K, h, L int32
	var r, s, t, d, e float64
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if base.F64_le(l3, float64(0)) != 0 {
		h = f
		goto b
	}
	if base.F64_le(l4, float64(0)) != 0 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 107097
	Fn13227(m, l0, l7)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107098
	c = Fn13260(m, l0, l1, l2, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107099
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn13230(m, l0, c, l7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if base.F64_gt(l5, float64(0)) == 0 {
		goto c
	}
	if base.F64_gt(l6, float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107100
	i = Fn13210(m, l0, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	B = *(*int32)(unsafe.Add(a, _consts[161]))
	Fn13211(m, c, B, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107103
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn13210(m, l0, l6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107104
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	E = *(*int32)(unsafe.Add(a, _consts[162]))
	Fn13211(m, c, E, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 107105
	g = Fn13216(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107107
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto e
	}
	Fn13214(m, g, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	r = base.F64_add(l7, l7)
	s = base.F64_add(base.F64_add(l1, l3), r)
	t = base.F64_add(base.F64_add(l2, l4), r)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if base.F64_gt(s, base.F64_convert_i32_s(I)) == 0 {
		goto f
	}
	d = base.F64_add(s, float64(1))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto g
	}
	n = base.I32_trunc_sat_f64_s(d)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if base.F64_gt(t, base.F64_convert_i32_s(J)) == 0 {
		goto i
	}
	e = base.F64_add(t, float64(1))
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto j
	}
	q = base.I32_trunc_sat_f64_s(e)
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = K
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 32
	return
e:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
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
	goto h
l:
	k = 2147483647
	goto m
n:
	l = 0
	goto o
j:
	if base.F64_gt(e, float64(0)) != 0 {
		goto p
	}
	o = -2147483648
q:
	if base.F64_ne(e, e) != 0 {
		goto r
	}
	p = o
s:
	q = p
	goto k
p:
	o = 2147483647
	goto q
r:
	p = 0
	goto s
}
func Fn13617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, e, q, h, r, f, s, i, t, c, u, v, w int32
	var g, x, d, y, j, z, A, B, C, k, D, E, F, G int32
	var l int64
	_, _ = z, B
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 66911295504389
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	e = Fn22911(m, 82591976)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15580
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = Fn1583(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15581
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	f = Fn1944(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	i = Fn1942(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15585
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15586
	w = *(*int32)(unsafe.Add(a, _consts[163]))
	g = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15588
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	d = Fn1572(m, g, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15589
	if d == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15590
	z = Fn1586(m, d, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15591
	B = Fn1572(m, d, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15592
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	k = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15593
	Fn1605(m, e, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15594
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22925(m, e)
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
func Fn13971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, b, o, d, p, q, r, h, s, t, u, v, c, w, x int32
	var y, z, i, A, j, B, e, f, C, k, l, D, E, F, G, H int32
	var I, J int32
	var K float64
	g = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186917
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186918
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+208))
	h = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+164))
	c = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186921
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+96))
	i = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		e = j
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186923
	if d == 0 {
		goto b
	}
	f = Fn13967(m, d, h, i, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186925
	if f == k {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	l = Fn13840(m, f, K)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186926
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+120))
	m.T0[G].(func(*base.Module, int32, int32))(m, l1, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 48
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
func Fn13997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, p, b, q, j, r, s, k, c, f, l, d, t, u, g, v int32
	var w, x, e, y, z, h, A, B, C, n, o, D, E, F, G int32
	_, _ = w, B
	i = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 166397
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 166398
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = Fn13991(m, l1, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	k = 120
d:
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 166399
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 166400
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 166401
	g = Fn1572(m, d, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 166403
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	w = Fn1572(m, g, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = d
	o = 166404
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	D = Fn1573(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return D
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
c:
	k = 8
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 166405
	e = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 166406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 166407
	h = Fn1572(m, e, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 166409
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	B = Fn1572(m, h, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = e
	o = 166410
	goto f
}
func Fn14204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, t, g, u, d, v, w, h, x int32
	var y, z, A, i, e, j, B, C, D, f, E, F, k, G, H, I int32
	var J int32
	var l int64
	_, _ = n, G
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 27066883899396
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = Fn22911(m, 83132032)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6303
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	r = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if r&1 != 0 {
		goto c
	}
	Fn9366(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6304
	t = 0
	g = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn5500(m, c, l2, g, t, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6305
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 82646704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6306
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(h)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6307
	i = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	e = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	j = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(e-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6308
	f = Fn22911(m, 83133008)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn14144(m, f, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6311
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if d == k {
		goto b
	}
	G = Fn3413(m, d, f)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
}
func Fn14223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, l, b, n, f, c, o, p, q, g, e, r, j, s, t, u int32
	var v, w, d, k, x, y, h, z, A, B, C, D, E int32
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 534504385019908
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == i {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124450
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(p < q) == 0 {
		goto d
	}
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124452
	e = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124453
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = 0
	if e == j {
		d = j
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-6029) < 2 {
		d = e
		goto c
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124454
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124455
	k = Fn7812(m, l1, 0, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124456
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124457
	Fn7798(m, d, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124458
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn7797(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124459
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 124451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		g = g + A + 1
		goto e
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn14247(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var B, C, b, D, l, E, F, G, H, n, I, J, K, g, L, c int32
	var N, O, P, Q, R, S, T, h, U, V, o, W, X int32
	var p, i, d, q, j, e, r, k, f float64
	var s, t, u, v, w, x, y, z, A int64
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100931
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	l = *(*int32)(unsafe.Add(a, _consts[168]))
	if l&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = l | 1
	Fn14245(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if base.F64_eq(l1, float64(1)) != 0 {
		o = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100932
	F = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if F&1 != 0 {
		goto e
	}
	Fn12236(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100933
	H = 0
	n = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l0 == H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100934
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+180))
	g = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100935
	c = Fn22911(m, 83047504)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100937
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = base.F64_mul(l1, base.F64_convert_i32_s(O))
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	i = base.F64_floor(p)
	if base.F64_ge(base.F64_sub(p, i), float64(0.5)) != 0 {
		goto f
	}
	d = i
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	u = base.I64_trunc_sat_f64_s(d)
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100938
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = base.F64_mul(l1, base.F64_convert_i32_s(Q))
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	j = base.F64_floor(q)
	if base.F64_ge(base.F64_sub(q, j), float64(0.5)) != 0 {
		goto j
	}
	e = j
k:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	x = base.I64_trunc_sat_f64_s(e)
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100940
	r = base.F64_mul(l1, base.F64_convert_i32_s(S))
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	k = base.F64_floor(r)
	if base.F64_ge(base.F64_sub(r, k), float64(0.5)) != 0 {
		goto n
	}
	f = k
o:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	A = base.I64_trunc_sat_f64_s(f)
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	h = 255
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(A) & h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(x) & h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(u) & h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100941
	U = Fn12305(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return o
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto r
	}
	s = int64(-9223372036854775807 - 1)
s:
	if base.F64_ne(d, d) != 0 {
		goto t
	}
	t = s
u:
	u = t
	goto i
f:
	d = base.F64_add(i, float64(1))
	goto g
r:
	s = 9223372036854775807
	goto s
t:
	t = 0
	goto u
l:
	if base.F64_gt(e, float64(0)) != 0 {
		goto v
	}
	v = int64(-9223372036854775807 - 1)
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	w = v
y:
	x = w
	goto m
j:
	e = base.F64_add(j, float64(1))
	goto k
v:
	v = 9223372036854775807
	goto w
x:
	w = 0
	goto y
p:
	if base.F64_gt(f, float64(0)) != 0 {
		goto z
	}
	y = int64(-9223372036854775807 - 1)
A:
	if base.F64_ne(f, f) != 0 {
		goto B
	}
	z = y
C:
	A = z
	goto q
n:
	f = base.F64_add(k, float64(1))
	goto o
z:
	y = 9223372036854775807
	goto A
B:
	z = 0
	goto C
}
func Fn14319(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, g, c, t, d, u, v, w, x, j, y int32
	var e, k, z, A, l, B, n, C, h, D, E, i, F, G, H, I int32
	var o, J int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 474293238497283
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == p {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f
	c = s
d:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c < t {
		goto e
	}
	o = 0
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110437
	G = *(*int32)(unsafe.Add(a, _consts[171]))
	H = Fn14445(m, e, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = H
	goto f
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
g:
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110431
	d = Fn3618(m, g, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110433
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-5573) {
		e = d
		goto h
	}
	j = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	e = j
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, _consts[172]))
	if k == z {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, _consts[173]))
	if k != A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110434
	l = *(*int32)(unsafe.Add(a, _consts[174]))
	if l&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = l | 1
	Fn14316(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110436
	if h == C {
		goto b
	}
	D = Fn3475(m, h, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110430
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i != 0 {
		g = i
		c = c + 1
		goto d
	}
	goto g
a:
	return 0
}
func Fn14653(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, o, p, c, q, r, e, s, t, f, u, v, i, d int32
	var w, x, y, g, j, z, k, A, B, h, C, D, E, F int32
	_ = u
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 == l {
		goto d
	}
	if l2 != 0 {
		c = l2
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[78]))
	c = p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121766
	q = Fn1709(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121768
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = Fn3917(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121770
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	u = Fn4068(m, f, l1, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121771
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == i {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121772
	x = Fn14668(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121775
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if g == 0 {
		goto b
	}
	Fn14669(m, g, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121777
	h = Fn22911(m, 82573472)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121778
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1610(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121779
	Fn22925(m, h)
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121776
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn14669(m, d, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, d, e, k, l, n, u, f, g, o, h int32
	var v, w, x, y, i, z, A, B, j, C, D, E, F int32
	var p int64
	_, _ = q, C
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 421950472060932
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	c = Fn22911(m, 83160152)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98244
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98245
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98247
	g = d
	o = l
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98248
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98249
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn14671(m, g, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(y)
	i = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98251
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == i {
		goto a
	}
	C = Fn3413(m, j, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return c
	}
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98246
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn14671(m, d, k+-1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98247
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	g = f
	o = n
	goto d
}
func Fn14719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, b, t, f, i, u, e, v, j, w, x, k, l, y, c int32
	var z, g, A, B, C, n, D, E, F, G, H, h, o, I, J, K int32
	var d, p, L, q, N, O, P, Q, R, S, T, U int32
	_, _, _ = r, J, R
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 562447442247683
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	i = Fn2054(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130957
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if f == 0 {
		goto b
	}
	e = Fn4287(m, f, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130958
	if e == j {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(k+-809) < 3091)&base.B2i32(uint32(k+-3896) < 4294964241) != 0 {
		d = e
		goto c
	}
	l = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130959
	c = Fn22911(m, 82682920)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130960
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	g = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	n = 2048
	D = base.I32_div_s(c-C, n)
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	E = *(*int32)(unsafe.Add(a, _consts[176]))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(c-G, n)
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(g)
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130961
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	o = Fn2054(m, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if h == 0 {
		goto b
	}
	J = Fn4289(m, h, o, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130964
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	p = Fn2054(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130965
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = Fn1902(m, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+100))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, d, p, q)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = T
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn14792(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, g, h, i, r, j, k, s, c, t, u, v, f int32
	var w, d, x, l, y, z, e, A, n, B, C, D, E, F, G, H int32
	var I int32
	_, _, _ = y, B, D
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 679523955769349
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn1583(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158215
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = Fn1583(m, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158217
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158218
	v = *(*int32)(unsafe.Add(a, _consts[177]))
	f = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158220
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	d = Fn1572(m, f, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158221
	if d == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158222
	y = Fn1586(m, d, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158223
	e = Fn1572(m, d, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158224
	if e == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158225
	B = Fn1586(m, e, 32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158226
	D = Fn1572(m, e, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158227
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 48
		return F
	}
a:
	return 0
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
}
func Fn14817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, w, b, x, g, l, y, d, z, n, A, B, C, o, D, e int32
	var E, F, h, p, G, H, I, c, f, J, K, q, i, L, j, k int32
	var r, s, t, N, u, O, P, Q, R, S, T, U int32
	_, _, _ = v, H, R
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 611762256740355
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	l = Fn2054(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 142439
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if g == 0 {
		goto b
	}
	d = Fn3383(m, g, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 142440
	if d == n {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-862) < 26 {
		c = d
		goto c
	}
	o = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 142441
	e = Fn22911(m, 82646704)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 142442
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	Fn3419(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 142443
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	p = Fn2054(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 142445
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if h == 0 {
		goto b
	}
	H = Fn3462(m, h, p, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 142446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	f = Fn22907(m, 82492552, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	K = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = K - 16
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	if q < 1 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = (f + 15) & -4
	k = L
	r = q
f:
	s = 4
	t = k + s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	u = r + -1
	if u != 0 {
		j = j + s
		k = t
		r = u
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 142447
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+184))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, _consts[0])) = T
		m.G0 = b + 48
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15055(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, h, p, q, f, c, r, s, t, i, u, d, v int32
	var w, x, y, z, A, B, e, C, D, E, j, F, G int32
	var k, g float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49980
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	h = *(*int32)(unsafe.Add(a, _consts[178]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = h | 1
	Fn15053(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49982
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == q {
		goto b
	}
	c = Fn5061(m, f, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49983
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49984
	s = Fn5018(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49985
	i = Fn5012(m, c, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49986
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = Fn5012(m, c, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49987
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = float64(0)
	w = Fn2052(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		g = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49988
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn1708(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		g = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49989
	A = Fn2052(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = base.F64_convert_i32_s(A)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49990
	e = Fn22911(m, 83039216)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_s(w)
	j = e
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return j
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49992
	D = Fn12186(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = D
	goto f
}
func Fn15793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, b, r, d, s, t, j, u, v, e, c, w, k, l, n int32
	var x, y, z, f, A, B, g, C, h, D, E, F, G, o, H, I int32
	var p int64
	_ = A
	i = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 692438922428420
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161222
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		e = i
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(j+-7059) < 4294966898 {
		goto d
	}
	if 359 < uint32(j+-6697) {
		e = d
		goto c
	}
d:
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161223
	c = Fn22911(m, 83206704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	n = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161225
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == n {
		goto b
	}
	A = Fn4068(m, f, e, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g <= C {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= D {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
f:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, _consts[180]))
	if F == G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + 1
	o = E
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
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
a:
	return
g:
	o = h + 1
	goto h
}
func Fn15853(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var k, w, b, x, h, d, y, z, A, e, B, C, D, E, l, F int32
	var n, f, G, H, I, i, J, K, L, N int32
	var o, p, c, q, O, g, r, s, j, t, u, v float64
	k = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 686580587036674
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == k {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159858
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159859
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z < A {
		goto e
	}
	o = float64(0)
	u = o
	v = o
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 159865
	i = Fn22911(m, 83101624)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159866
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn13485(m, i, v, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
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
e:
	p = float64(0)
	c = p
	q = p
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159860
	e = Fn3478(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 6692 {
		n = e
		goto h
	}
	l = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
h:
	f = Fn15854(m, n, l1, c, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(f)+8))
	g = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ne(c, c) != 0 {
		s = c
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159859
	t = base.F64_add(q, base.F64_add(O, float64(10)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H < I {
		c = j
		q = t
		goto g
	}
	u = j
	v = t
	goto f
d:
	j = s
	goto i
c:
	if base.F64_ge(c, g) != 0 {
		goto j
	}
	r = g
k:
	s = r
	goto d
j:
	r = c
	goto k
}
func Fn15898(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var x, y, b, z, g, A, h, d, B, C, D, e, E, l, F, n int32
	var o, i, G, H, I, p, q, r, J, j, K, L, N, O, P int32
	var s, c, t, f, u, v, k, w float64
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176867
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	g = Fn15897(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176868
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176870
	s = *(*float64)(unsafe.Add(a, uint32(g)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176871
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176872
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(C < D) == 0 {
		w = s
		goto e
	}
	c = s
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176873
	e = Fn3478(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176876
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	n = F << 3
	o = *(*int32)(unsafe.Add(a, uint32(l+n)+16))
	if uint32(o+-7059) < 4294966898 {
		goto g
	}
	if 359 < uint32(o+-6697) {
		p = l
		q = e
		r = n
		goto h
	}
g:
	i = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	p = I
	q = i
	r = H << 3
h:
	t = float64(0)
	J = *(*int32)(unsafe.Add(a, uint32(p+r)+100))
	j = m.T0[J].(func(*base.Module, int32, int32, float64, float64) int32)(m, q, l1, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176877
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(j)+16))
	if base.F64_ne(c, c) != 0 {
		v = c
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
	k = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176872
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if L < N {
		c = k
		goto f
	}
	w = k
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return w
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = v
	goto i
c:
	if base.F64_ge(c, f) != 0 {
		goto j
	}
	u = f
k:
	v = u
	goto d
j:
	u = c
	goto k
}
func Fn15974(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, f, c, r, d, s, t, u, v, w, e int32
	var g, x, h, y, z, A, j, B, C, i, D, E, F, G int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 578321641373700
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = Fn15975(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 134653
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	c = Fn15761(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 134654
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 134655
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto e
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 134656
	g = Fn22911(m, 83207752)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 134657
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn22911(m, 83216712)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 134659
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if e == 0 {
		goto b
	}
	z = Fn1702(m, e, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(z)
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 134660
	Fn15758(m, g, h, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return g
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 134661
	i = Fn22911(m, 82587408)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 134662
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn1610(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 134663
	Fn22925(m, i)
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
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1) < 2 {
		e = d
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
func Fn16282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var k, u, b, v, w, x, y, z, A, f, B, C, D, g, E, F int32
	var G, H, l, I, i, j, J, n, K, L, N, O int32
	var c, d, P, h, o, p, e, q, r, s, t float64
	k = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179365
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if l2 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179366
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+100))
	c = m.T0[y].(func(*base.Module, int32) float64)(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if A == 0 {
		t = c
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179367
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179368
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179370
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+100))
	g = m.T0[D].(func(*base.Module, int32, int32) int32)(m, f, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179372
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-6265) < 2 {
		i = g
		goto h
	}
	l = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	i = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179373
	j = Fn13573(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179374
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	n = Fn13574(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179376
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if j == 0 {
		goto b
	}
	d = float64(0)
	P = Fn13602(m, j, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = base.F64_add(P, float64(-0.01))
	if base.F64_ne(d, d) != 0 {
		p = d
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	e = h
i:
	if base.F64_ne(c, c) != 0 {
		r = c
		goto f
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	s = e
j:
	t = s
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return t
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
	return float64(0)
e:
	e = p
	goto i
c:
	if base.F64_ge(d, h) != 0 {
		goto k
	}
	o = h
l:
	p = o
	goto e
k:
	o = d
	goto l
f:
	s = r
	goto j
d:
	if base.F64_le(c, e) != 0 {
		goto m
	}
	q = e
n:
	r = q
	goto f
m:
	q = c
	goto n
}
func Fn16712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, e, f, C, D, E, F, G, H int32
	var I, J, K, L int32
	_, _, _, _, _, _ = t, v, y, A, D, G
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62584
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62585
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62586
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62587
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[181]))
	d = Fn15667(m, l2, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62589
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = Fn1702(m, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn5747(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62590
	s = *(*int32)(unsafe.Add(a, _consts[182]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62591
	v = Fn1723(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62592
	x = *(*int32)(unsafe.Add(a, _consts[183]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62593
	A = Fn1626(m, c, q+-96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 89352116
	f = 62594
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62596
	F = *(*int32)(unsafe.Add(a, _consts[184]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62597
	I = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 32
		return I
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = 89352120
	f = 62595
	goto d
}
func Fn16954(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var g, p, b, q, d, e, h, r, s, i, t, f, u, j, v, c int32
	var w, k, x, y, z, l, A, B, n, C, D int32
	var o int64
	g = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 611916875563013
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if l0 == g {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142475
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = Fn15501(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142477
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn15496(m, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142479
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	i = Fn15501(m, d, base.F64_neg(l1))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142480
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	f = Fn15495(m, d, base.F64_sub(l2, l1))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142482
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if f == 0 {
		goto b
	}
	Fn15496(m, f, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142483
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c = Fn22911(m, 83262824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	n = c
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 48
	return n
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142485
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	A = Fn16956(m, l, l2)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		n = A
		goto d
	}
a:
	return 0
}
func Fn17090(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, d, t, u, v, w, i, x, e, y, j, f, z int32
	var g, h, A, B, k, l, n, o, p, C, D, E, F int32
	var c float64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 641174192783363
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == q {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+100))
	m.T0[v].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 149286
	i = Fn17088(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149287
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149288
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn7887(m, l1, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	j = 2
	f = Fn7860(m, e, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149292
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn16991(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149294
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	c = Fn15477(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto c
	}
	n = base.I32_trunc_sat_f64_s(c)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149295
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn7812(m, l1, n+2, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if f == 0 {
		goto b
	}
	Fn7844(m, f, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
a:
	return
c:
	if base.F64_gt(c, float64(0)) != 0 {
		goto e
	}
	k = -2147483648
f:
	if base.F64_ne(c, c) != 0 {
		goto g
	}
	l = k
h:
	n = l
	goto d
e:
	k = 2147483647
	goto f
g:
	l = 0
	goto h
}
func Fn17130(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, k, r, s, t, c, u, d, e, v, f, w, l int32
	var x, y, g, z, h, A, i, j, B, n, C, D, E, F int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148783
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	k = Fn17127(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148784
	s = Fn17107(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148785
	c = Fn17110(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148787
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn16991(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn16991(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148790
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	l = Fn15501(m, f, base.F64_convert_i32_s(k))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148792
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto b
	}
	Fn15496(m, e, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148793
	g = Fn17112(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148794
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn16991(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148796
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = Fn16991(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	n = Fn15501(m, j, base.F64_convert_i32_s(k))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148800
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if h == 0 {
		goto b
	}
	Fn15496(m, h, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, g, h, i, e, f, j, A, c, k, l, B, n, C int32
	var o, p, q, D, d, r, s, t, u, E, F, G, H, I, J, v int32
	var w, K int32
	var x int64
	_ = y
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 0 {
		v = g
		w = h
		goto c
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = x
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149744
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if e == i {
		goto a
	}
	j = Fn16546(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149745
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149748
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	B = *(*int32)(unsafe.Add(a, _consts[185]))
	if k == B {
		goto d
	}
	n = 89443304
e:
	C = *(*int32)(unsafe.Add(a, _consts[186]))
	if k == C {
		goto f
	}
	o = n
g:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = Fn16552(m, c, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149749
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149751
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if f == 0 {
		goto a
	}
	u = Fn17998(m, f, j, p, q, t, s, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = base.I32_div_s(l0-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = J
	w = u
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 48
	return w
a:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	n = 89443436
	goto e
f:
	o = 89443440
	goto g
}
func Fn17406(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var j, l, b, n, i, c, o, p, q, f, r, s, t, u, v, w int32
	var d, k, x, y, z, A, B, C, D, E int32
	var e, F, g, h float64
	j = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 644537152176132
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == j {
		goto a
	}
	c = Fn16573(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150069
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150070
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p < q {
		goto e
	}
	h = float64(0)
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return h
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
	return float64(0)
e:
	e = float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150071
	f = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150072
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if u&-2 == 4954 {
		d = f
		goto h
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = v
h:
	if d == l2 {
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150073
	if d != 0 {
		goto i
	}
	goto a
j:
	h = g
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150074
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if l2 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if k != x {
		g = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y != z {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150075
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = Fn17405(m, l0, l1, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	g = base.F64_add(e, F)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150070
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		e = g
		goto f
	}
	goto j
g:
	if l2 == 0 {
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150073
	goto a
}
func Fn17442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, d, e, p, f, g, q, h, r, s, t, c, i int32
	var u, v, j, w, x, y, z int32
	var A, B, C, D, E, F, k float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 559277756383233
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130219
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	A = Fn15477(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130220
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130222
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	B = Fn15477(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130224
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	C = Fn17433(m, h, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 130225
	D = Fn17443(m, l0, C)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130226
	E = Fn17444(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130227
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130229
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	F = Fn17356(m, i, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 130230
	j = Fn22911(m, 83101624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130231
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if u&255 != 0 {
		goto c
	}
	k = float64(1)
d:
	Fn13485(m, j, base.F64_sub(A, B), base.F64_add(base.F64_sub(D, E), base.F64_mul(F, k)))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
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
c:
	k = float64(2)
	goto d
}
func Fn17468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, f, d, o, v, w, c, p, x, y, q, g, h int32
	var i, z, j, k, l, A, e, n, B, C, D, E int32
	var F, G, H, I, r float64
	_ = v
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 667639781261313
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155449
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if o == x {
		q = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 130387
	Fn13728(m, d)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = y
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155450
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155452
	h = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	i = Fn13616(m, h, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155453
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(i)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155454
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155456
	k = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto a
	}
	l = Fn13616(m, k, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155458
	G = *(*float64)(unsafe.Add(a, uint32(l)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 155459
	H = *(*float64)(unsafe.Add(a, uint32(e)+48))
	I = *(*float64)(unsafe.Add(a, uint32(e)+40))
	n = Fn22911(m, 83101624)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155460
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	r = float64(10)
	Fn13485(m, n, base.F64_add(F, r), base.F64_add(base.F64_add(H, base.F64_add(G, I)), r))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return n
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
}
func Fn17808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64) {
	a := m.M
	var i, j, b, k, c, l, n, o, p, q, r, d, s, t, u, v int32
	var e, w, h, x, y, z, A, B, C int32
	var g, f float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 88951
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83119808)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88952
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn13868(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88953
	g = base.F64_convert_i32_s(l3 + -2)
	f = base.F64_mul(g, float64(0.5))
	Fn13873(m, c, f, float64(0))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88954
	Fn13873(m, c, g, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88955
	Fn13873(m, c, f, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88956
	Fn13873(m, c, float64(0), f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88957
	d = Fn22911(m, 83039216)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88958
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = l5
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(l4, float64(1))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88959
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88960
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+192))
	e = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88962
	if e == h {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+120))
	m.T0[z].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn17967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, b, l, n, o, p, e, q, c, r, s, t, f, u, v int32
	var g, h, w, x, y, z, i, A, d, B, C, D, E, F, G int32
	var H, I float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 186236
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186237
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+184))
	e = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186239
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186240
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	H = Fn17968(m, l0, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186241
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if f == g {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn12063(m, base.F64_mul(base.F64_sub(H, I), float64(0.5)))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+192))
	i = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186245
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+148))
	m.T0[D].(func(*base.Module, int32, int32))(m, d, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return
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
	return
}
func Fn18045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, h, r, s, i, t, c, u, v, w, d, x int32
	var e, y, j, z, f, A, g, B, k, C, D, E, F, G, H, I int32
	var l int64
	_ = D
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 307927680286724
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 71696
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[187]))
	h = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 71697
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = *(*int32)(unsafe.Add(a, _consts[188]))
	i = Fn15668(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 71698
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 71699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 71700
	w = *(*int32)(unsafe.Add(a, _consts[189]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 71702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 71704
	if e == j {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[190]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 71706
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 71708
	if g == k {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[191]))
	D = Fn1572(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 71709
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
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
a:
	return 0
}
func Fn18184(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, p, c, q, r, s, t, u, v, w int32
	var e, f, x, g, y, z, A, B, h, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 381453225426948
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d = Fn22911(m, 83201928)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88815
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	o = Fn25510(m, 83183456)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = Fn22907(m, o, 3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88816
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = Fn15626(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88817
	f = Fn22911(m, 83202440)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88818
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn22911(m, 83202184)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88819
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	z = *(*int32)(unsafe.Add(a, _consts[192]))
	Fn15624(m, g, 1, l0, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88820
	Fn15628(m, f, g)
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88821
	F = Fn15626(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88822
	Fn15239(m, d, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn18304(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, h, s, i, t, j, u, v, d, c, w, x, y int32
	var e, k, g, l, f, z, A, B, C, n, D, E int32
	var o int64
	_ = B
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 255073812742148
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	h = *(*int32)(unsafe.Add(a, _consts[193]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = h | 1
	Fn17651(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	if l0 == 0 {
		d = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59390
	i = *(*int32)(unsafe.Add(a, _consts[194]))
	if i&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = i | 1
	Fn17679(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59391
	j = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	u = Fn17680(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59392
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	c = Fn22911(m, 82646704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59393
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3419(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59394
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == y {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k < 1 {
		goto f
	}
	g = (e + 15) & -4
	l = k
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59395
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = Fn18263(m, d, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59398
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	B = Fn3413(m, c, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	n = l + -1
	if n != 0 {
		g = g + 4
		l = n
		goto g
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return c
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
func Fn18487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, c, s, f, d, t, u, v, w, x int32
	var e, g, y, h, i, z, A, B, C, D, E, F, G, H, I, j int32
	var J int32
	var k int64
	l = 0
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if l1 == l {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(r+-3847) < 2) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191046
	c = Fn22911(m, 83313064)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191047
	if l0 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191048
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-3847) < 2 {
		e = l1
		goto d
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191050
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto c
	}
	g = Fn12026(m, d, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191051
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 820532027064320
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	j = c
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 64
	return j
b:
	j = l0
	goto e
a:
	return 0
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
}
func Fn18597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, i, j, d, r, s, t, e, u, f, v, k, c int32
	var w, l, g, x, y, z, h, A, B, C, D, n, E, F int32
	var G, H, I, J, K, L float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if i != 0 {
		n = i
		goto d
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169130
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == j {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	e = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169132
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169133
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	c = Fn13613(m, k, l1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	G = *(*float64)(unsafe.Add(a, uint32(c)+8))
	H = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_ge(base.F64_sub(G, H), float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169135
	I = *(*float64)(unsafe.Add(a, uint32(c)+16))
	J = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if base.F64_ge(base.F64_sub(I, J), float64(0)) != 0 {
		h = c
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169136
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if e == l {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169137
	L = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn13479(m, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	y = Fn13481(m, g, K, L)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
e:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = h
	n = h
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
func Fn19497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, q, r, s, e, t, g, f, h, u, d, v, i int32
	var w, x, j, y, z, c, A, B, C, k, D, E, F, G, H, I int32
	var J, K int32
	var l int64
	_ = H
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 54541789691908
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12700
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+128))
	e = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12701
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12702
	h = Fn22911(m, 83365272)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12704
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if f == 0 {
		goto b
	}
	d = Fn4161(m, f, g, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12705
	i = 0
	if d == i {
		c = i
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(j+-809) < 3091)&base.B2i32(uint32(j+-3896) < 4294964241) != 0 {
		c = d
		goto c
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12706
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+128))
	k = m.T0[C].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+100))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, k, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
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
	return
}
func Fn19518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, c, r, g, s, d, t, u, v, e, w int32
	var x, y, h, z, i, j, k, A, B, C, D, E int32
	var l int64
	_, _, _ = n, x, B
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 83399674953732
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = *(*int32)(unsafe.Add(a, _consts[197]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = f | 1
	Fn19510(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19419
	c = Fn22911(m, 83347544)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19420
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	g = Fn1583(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19421
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19422
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19423
	v = *(*int32)(unsafe.Add(a, _consts[198]))
	e = Fn1572(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19425
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	x = Fn1572(m, e, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 19426
	h = Fn1573(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19427
	if l0 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19428
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn19199(m, c, h, j, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19430
	if l3 == 0 {
		goto b
	}
	B = Fn4008(m, l3, c, l2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return c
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
func Fn19704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, k, b, l, c, n, o, p, q, r, s, d, t, u, v, w int32
	var x, y, g, z, A, f, B, C, D, E, h, j, F, G, H, e int32
	var I, J int32
	i = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 11406
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11407
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn2179(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11408
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11409
	o = *(*int32)(unsafe.Add(a, _consts[199]))
	p = Fn1952(m, c, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11410
	r = Fn1709(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 2 {
		e = 0
		goto b
	}
	d = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11412
	t = Fn1702(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn1931(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11413
	x = Fn1702(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 95 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11410
	g = d + 1
	z = Fn1709(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g < z {
		d = g
		goto d
	}
	f = g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11414
	B = Fn1709(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= f {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11415
	D = Fn1702(m, c, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 40 {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11416
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	j = Fn1706(m, c, 1, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 11418
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if h == 0 {
		goto c
	}
	G = Fn19499(m, h, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return e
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
a:
	return 0
f:
	if d == 1 {
		e = 0
		goto b
	}
	f = d
	goto g
}
func Fn19780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, l, c, s, d, t, u, n, e, v, w, o, f int32
	var x, g, y, z, h, A, B, i, C, j, D, E, k, F, G, H int32
	var I int32
	_, _, _, _ = y, A, D, F
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 763134084120578
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	c = Fn19760(m, l, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177683
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = Fn3917(m, d, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177685
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == n {
		goto b
	}
	v = Fn19755(m, e, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177686
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	f = Fn19760(m, o, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177688
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	y = Fn3924(m, g, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177690
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	A = Fn19762(m, h, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
a:
	return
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177694
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	D = Fn3924(m, j, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	F = Fn19762(m, k, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177692
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	Fn19761(m, i, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, q, r, c, s, d, t, g int32
	var u, v, w, x, y, e, z, h, A, B int32
	f = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52161
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52163
	if l2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != 0 {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52165
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 83387520)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(r != q)
	h = c
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52166
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = Fn19924(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52168
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l2 == 0 {
		goto b
	}
	g = Fn19924(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52170
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == 0 {
		goto b
	}
	v = Fn2167(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52171
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(v != 0)
		h = e
		goto d
	}
a:
	return 0
}
func Fn20368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, q, r, c, s, d, t, g int32
	var u, v, w, x, y, e, z, h, A, B int32
	f = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52106
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52108
	if l2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != 0 {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52110
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 83387520)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(r < q)
	h = c
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52111
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = Fn19924(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52113
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l2 == 0 {
		goto b
	}
	g = Fn19924(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52115
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == 0 {
		goto b
	}
	v = Fn2167(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52116
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32(v) >> 31)
		h = e
		goto d
	}
a:
	return 0
}
func Fn20371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, q, r, c, s, d, t, g int32
	var u, v, w, x, y, e, z, h, A, B int32
	f = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52117
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52119
	if l2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != 0 {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52121
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 83387520)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(q < r)
	h = c
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52122
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = Fn19924(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l2 == 0 {
		goto b
	}
	g = Fn19924(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52126
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == 0 {
		goto b
	}
	v = Fn2167(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52127
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(0 < v)
		h = e
		goto d
	}
a:
	return 0
}
func Fn20374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, q, r, c, s, d, t, g int32
	var u, v, w, x, y, e, z, h, A, B int32
	f = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52128
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52130
	if l2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != 0 {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52132
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 83387520)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(r <= q)
	h = c
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52133
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = Fn19924(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52135
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l2 == 0 {
		goto b
	}
	g = Fn19924(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52137
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == 0 {
		goto b
	}
	v = Fn2167(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52138
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	e = Fn22911(m, 83387520)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(v < 1)
		h = e
		goto d
	}
a:
	return 0
}
func Fn20377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, q, r, c, s, d, t, g int32
	var u, v, w, x, y, e, z, h, A, B int32
	f = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52139
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52141
	if l2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != 0 {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52143
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 83387520)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(q <= r)
	h = c
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52144
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = Fn19924(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52146
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l2 == 0 {
		goto b
	}
	g = Fn19924(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52148
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == 0 {
		goto b
	}
	v = Fn2167(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52149
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32(v^-1) >> 31)
		h = e
		goto d
	}
a:
	return 0
}
func Fn20380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, q, r, c, s, d, t, g int32
	var u, v, w, x, y, e, z, h, A, B int32
	f = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52150
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52152
	if l2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != 0 {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52154
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	c = Fn22911(m, 83387520)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(r == q)
	h = c
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52155
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = Fn19924(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52157
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l2 == 0 {
		goto b
	}
	g = Fn19924(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52159
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d == 0 {
		goto b
	}
	v = Fn2167(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52160
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(v == 0)
		h = e
		goto d
	}
a:
	return 0
}
func Fn20591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, f, d, p, g, q, r, s, h, t int32
	var u, v, w, e, x, i, y, z, A, B, C, D, E int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 102670
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn22911(m, 83045880)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = float64(5)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(3)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102672
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102673
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = Fn17681(m, l1, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102674
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102676
	g = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	h = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 102677
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102678
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+192))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102680
	if e == i {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+192))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, h)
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
func Fn20815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, h, r, s, i, t, c, u, v, w, d, x int32
	var e, y, j, z, f, A, g, B, k, C, D, E, F, G, H, I int32
	var l int64
	_ = D
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 338473487695876
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78808
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[201]))
	h = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78809
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = *(*int32)(unsafe.Add(a, _consts[202]))
	i = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78810
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78811
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78812
	w = *(*int32)(unsafe.Add(a, _consts[203]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78816
	if e == j {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[204]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78818
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78820
	if g == k {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[87]))
	D = Fn1572(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 78821
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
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
a:
	return 0
}
func Fn21047(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, s, t, u, i, c, v, w, x, j, k, l, d, n int32
	var o, y, z, e, A, B, C, D, p, f, g, E, F, G, H, h int32
	var I, J, K, L int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == -1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95620
	c = Fn21046(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	w = Fn1709(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i < w {
		l = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	k = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	l = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95624
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = d
	o = l
f:
	y = Fn20800(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= o {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95625
	e = Fn21046(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	B = Fn1709(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95624
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		n = f
		o = p
		goto f
	}
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95630
	h = Fn22911(m, 82587408)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1610(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95632
	Fn22925(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95629
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = Fn20800(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
}
func Fn21580(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, b, i, d, e, j, f, k, l, n, o int32
	_ = g
	c = l1
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 210982
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[205]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[205])) = e | 1
	Fn21581(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210983
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210985
	if l0 == 0 {
		goto b
	}
	f = 89310820
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn21718(m, l0, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(c)
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210987
	if l0 == 0 {
		goto b
	}
	f = 89310824
	goto e
}
func Fn21581(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	_, _ = e, l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 210988
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83459728)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21580(m, c, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 210990
	d = Fn22911(m, 83459728)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn21580(m, d, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		*(*int32)(unsafe.Add(a, _consts[207])) = d
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21744(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32, l5 int32) {
	a := m.M
	var k, l, b, n, o, c, p, q, r, s, d, t, u, v, w, e int32
	var x, y, z, A, f, B, C, D, E, F int32
	var g, h, i, j, G, H, I, J float32
	_, _, _, _, _ = k, r, v, z, D
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190119
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	Fn21570(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l5 == 270 {
		goto b
	}
	if l5 == 90 {
		goto b
	}
	g = l2
	h = l3
	i = l4
	j = l1
c:
	*(*float32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*float32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190120
	c = Fn22911(m, 83466272)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190121
	G = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	Fn21719(m, c, G)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190122
	r = Fn21574(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190123
	d = Fn22911(m, 83466272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190124
	H = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	Fn21719(m, d, H)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190125
	v = Fn21574(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190126
	e = Fn22911(m, 83466272)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190127
	I = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	Fn21719(m, e, I)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190128
	z = Fn21574(m, l0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190129
	f = Fn22911(m, 83466272)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190130
	J = *(*float32)(unsafe.Add(a, uint32(l0)+32))
	Fn21719(m, f, J)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190131
	D = Fn21574(m, l0, f)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return
	}
a:
	return
b:
	g = l1
	h = l4
	i = l3
	j = l2
	goto c
}
func Fn21860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, h, n, o, e, f, p, g, i, q, d, r, c int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F float32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 199641
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	h = *(*int32)(unsafe.Add(a, _consts[208]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[208])) = h | 1
	Fn21856(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199642
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199643
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199644
	if f < 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p <= f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+f<<2)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199646
	if g == i {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	d = Fn21869(m, g, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199647
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83475960)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199648
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if d != 0 {
		goto e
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
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199650
	F = Fn21867(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn21870(m, b, d, F)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return c
c:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, b, q, d, r, s, t, e, u, i, v, w, j, x, f int32
	var y, c, z, k, A, B, C, D, E, g, F, G, l, H, I int32
	var n, J, K, o float32
	h = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 893847118807044
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == h {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	e = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 208116
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208118
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = Fn22004(m, b, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208119
	J = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	K = Fn22243(m, j, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = base.F32_mul(J, K)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208120
	c = Fn22911(m, 83480456)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208121
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn22045(m, c, e, n, o)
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
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	l = c
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return l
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
a:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 208122
	g = Fn22911(m, 83480456)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208123
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn22045(m, g, e, n, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = g
	goto d
}
func Fn22337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, c, r, d, s, t, g, h, u, i, e int32
	var v, w, j, x, k, y, z, A, B int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 847263903514628
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = *(*int32)(unsafe.Add(a, _consts[210]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = f | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197270
	c = Fn22911(m, 83471176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197271
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197273
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= 2 {
		goto b
	}
	g = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22521(m, d, l0, h, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197275
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn22911(m, 83494752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197277
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn22521(m, e, l0, j, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197278
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn21851(m, c, i, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return c
	}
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
func Fn22338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, c, r, d, s, t, g, h, u, i, e int32
	var v, w, j, x, k, y, z, A, B, C int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 847220953841668
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = *(*int32)(unsafe.Add(a, _consts[210]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = f | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197260
	c = Fn22911(m, 83471176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197261
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197263
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= 2 {
		goto b
	}
	g = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197264
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22521(m, d, l0, h, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197265
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn22911(m, 83494752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197266
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197267
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn22521(m, e, l0, j, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197268
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn21851(m, c, i, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(z)
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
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
func Fn22341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, n, o, d, p, q, r, g, s, t int32
	var u, e, v, w, x, y, z, A int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 849256768339972
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	f = *(*int32)(unsafe.Add(a, _consts[210]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = f | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197734
	c = Fn22911(m, 83473616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197735
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn21882(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197736
	d = Fn22911(m, 83499360)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197737
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197738
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto b
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197739
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197740
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22536(m, d, q, g, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197741
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22537(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197742
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21886(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197743
	e = Fn22911(m, 83488720)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197744
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	Fn22202(m, e, w, c, 5)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return e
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
func Fn22342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, n, o, d, p, q, r, g, s, t int32
	var u, e, v, w, x, y, z, A int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 849308307947524
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	f = *(*int32)(unsafe.Add(a, _consts[210]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = f | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197746
	c = Fn22911(m, 83473616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197747
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn21882(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197748
	d = Fn22911(m, 83499360)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197749
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197750
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto b
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197751
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197752
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22536(m, d, q, g, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197753
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22537(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21886(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197755
	e = Fn22911(m, 83488720)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197756
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	Fn22202(m, e, w, c, 1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return e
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
func Fn22384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, n, o, d, p, q, r, g, s, t int32
	var u, e, v, w, x, y, z, A int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 849544531148804
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	f = *(*int32)(unsafe.Add(a, _consts[210]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = f | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197801
	c = Fn22911(m, 83473616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197802
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn21882(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197803
	d = Fn22911(m, 83499360)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197804
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197805
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto b
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197806
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197807
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22536(m, d, q, g, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22537(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21886(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197810
	e = Fn22911(m, 83488720)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197811
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	Fn22202(m, e, w, c, 2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return e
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
func Fn22385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, n, o, d, p, q, r, g, s, t int32
	var u, e, v, w, x, y, z, A int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 849720624807940
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	f = *(*int32)(unsafe.Add(a, _consts[210]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = f | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197842
	c = Fn22911(m, 83473616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197843
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn21882(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197844
	d = Fn22911(m, 83499360)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197846
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto b
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197847
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197848
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22536(m, d, q, g, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197849
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22537(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197850
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21886(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197851
	e = Fn22911(m, 83488720)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197852
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	Fn22202(m, e, w, c, 6)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return e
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
func Fn22386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, n, o, d, p, q, r, g, s, t int32
	var u, e, v, w, x, y, z, A int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 849596070756356
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	f = *(*int32)(unsafe.Add(a, _consts[210]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = f | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197813
	c = Fn22911(m, 83473616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197814
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn21882(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197815
	d = Fn22911(m, 83499360)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197817
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto b
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197818
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197819
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22536(m, d, q, g, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197820
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22537(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197821
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21886(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197822
	e = Fn22911(m, 83488720)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197823
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	Fn22202(m, e, w, c, 4)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return e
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
func Fn22402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, c, r, d, s, t, g, h, u, i, e int32
	var v, w, j, x, k, y, z, A, B int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 851052064669700
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = *(*int32)(unsafe.Add(a, _consts[210]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = f | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198152
	c = Fn22911(m, 83471176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198153
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198154
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198155
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= 2 {
		goto b
	}
	g = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198156
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22521(m, d, l0, h, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198157
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn22911(m, 83494752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198159
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn22521(m, e, l0, j, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198160
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn21851(m, c, i, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return c
	}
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
func Fn22404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, h, p, c, q, r, i, s, d, e, t, f, u int32
	var g, v, j, w, x, y, z, A, B, C int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 851137964015620
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	h = *(*int32)(unsafe.Add(a, _consts[210]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = h | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198172
	c = Fn22911(m, 83494752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198173
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198174
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198175
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn22521(m, c, l0, i, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 198176
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 83499616)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198177
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn22911(m, 83471176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn22911(m, 83493728)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198179
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	j = 0
	Fn22286(m, g, d, 1, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198180
	x = *(*int32)(unsafe.Add(a, _consts[211]))
	Fn21854(m, f, g, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 198181
	Fn22552(m, e, d, f, 5, float32(0.3), 1, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return e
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
func Fn22454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, f, o, c, p, q, g, r, s, d, t, u, v int32
	var w, h, x, y, z, e, A, i, B, C int32
	var j float32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198634
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	f = *(*int32)(unsafe.Add(a, _consts[210]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = f | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198635
	c = Fn22911(m, 83495008)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	q = *(*int32)(unsafe.Add(a, _consts[212]))
	g = Fn22523(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22525(m, c, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198638
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83490080)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198639
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = float32(0)
	Fn22236(m, d, 5, j, float32(1.5), j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198640
	Fn22560(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198641
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[213]))
	h = Fn22523(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198642
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22560(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198643
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22526(m, c, 5, float32(-1))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198644
	e = Fn22911(m, 83498336)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198645
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = 3
	Fn22541(m, e, i, i, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return e
	}
a:
	return 0
}
func Fn22497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, h, o, p, e, q, d, r, c, s, t, f, u int32
	var v, w, x, y, g, z, i, A, B, C int32
	var j float32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199243
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	h = *(*int32)(unsafe.Add(a, _consts[210]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = h | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199244
	p = *(*int32)(unsafe.Add(a, _consts[214]))
	e = Fn22523(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199246
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	d = Fn21890(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199247
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199248
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199249
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn22288(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199250
	f = Fn22911(m, 83490080)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199251
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	j = float32(0)
	Fn22236(m, f, 5, float32(-6), j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199252
	Fn22522(m, c, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22522(m, c, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199254
	g = Fn22911(m, 83498336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199255
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	i = 1
	Fn22541(m, g, i, i, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return g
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
func Fn22660(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var n, o, b, p, d, q, r, s, t, u, v, w, x, y, z, A int32
	var i, B, h, e, j, C, k, D, f, g, E, F, G, c, l, H float32
	var I float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 910571721457665
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == n {
		goto b
	}
	i = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	B = *(*float32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	m.T0[s].(func(*base.Module, int32, int32, float32, float32))(m, d, l1, base.F32_add(i, base.F32_add(l2, B)), l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212010
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212011
	Fn14080(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	*(*float32)(unsafe.Add(a, uint32(l1)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212012
	e = base.F32_mul(i, float32(0.5))
	j = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*float32)(unsafe.Add(a, uint32(l0)+76))
	D = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	Fn14087(m, l1, base.F32_add(l2, e), base.F32_add(e, base.F32_sub(l3, j)), base.F32_sub(base.F32_sub(C, k), h), base.F32_sub(base.F32_sub(base.F32_add(j, D), k), h))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	f = base.F32_abs(base.F32_demote_f64(base.F64_div(float64(1), I)))
	*(*float32)(unsafe.Add(a, uint32(l1)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212013
	g = *(*float32)(unsafe.Add(a, uint32(l0)+76))
	E = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	F = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	Fn14082(m, l1, base.F32_sub(base.F32_add(l2, g), f), base.F32_sub(base.F32_sub(base.F32_add(l3, E), g), f), base.F32_sub(F, g), g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212014
	G = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*float32)(unsafe.Add(a, uint32(l0)+76))
	l = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	Fn14082(m, l1, base.F32_sub(base.F32_sub(base.F32_add(l2, G), c), f), base.F32_add(c, base.F32_add(e, base.F32_sub(l3, l))), c, base.F32_sub(base.F32_sub(base.F32_add(l, H), base.F32_add(c, c)), e))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212015
	Fn14081(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn22782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, k, s, c, f, t, g, u, v, l, n, w, h int32
	var i, x, d, y, z, A, e, B, C, D, E, j, F, G, H, o int32
	var I, J, K, L int32
	_, _ = C, G
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	k = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s < k {
		h = k
		goto c
	}
	c = p
	f = 1
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t <= c {
		h = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200177
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	u = Fn1702(m, g, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = f + base.B2i32(u == 10)
	n = c + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n < w {
		c = n
		f = l
		goto d
	}
	h = l
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200178
	i = Fn22911(m, 82573472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200179
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200180
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200181
	A = *(*int32)(unsafe.Add(a, _consts[215]))
	e = Fn1572(m, d, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200183
	C = Fn1626(m, e, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200184
	E = *(*int32)(unsafe.Add(a, _consts[216]))
	j = Fn1572(m, e, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200186
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	G = Fn1572(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200187
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn1573(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200188
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1605(m, i, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn23091(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, k, f, e, l, n, g, h, i, w, o int32
	var j, x, p, q, y, d, z, A, r, B, C, D, E, F int32
	_ = B
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14988
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	c = Fn22907(m, 82492552, 65536)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14989
	if l0 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < 1 {
		goto b
	}
	f = 0
	e = (l0 + 15) & -4
	l = k
	n = f
	g = f
	h = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14990
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14991
	if l <= g+1 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+4)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o <= i {
		goto f
	}
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14992
	Fn3642(m, c, h, j, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	p = g + 2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p < q {
		e = e + 8
		l = q
		n = w
		g = p
		h = j
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14993
	y = *(*int32)(unsafe.Add(a, _consts[217]))
	d = Fn22908(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	r = *(*int32)(unsafe.Add(a, _consts[217]))
	if r == A {
		goto h
	}
	base.MemoryFill(m, d, int32(0), r)
h:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(83524664-C) >> 3)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return d
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	if i == h {
		goto b
	}
	j = o
	goto g
}
func Fn23747(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, f, r, s, t, u, g, v, w, x int32
	var y, h, z, c, A, B, d, C, D, E, e, F, i, G, H, I int32
	var J, K, L, N, O int32
	var j int64
	_, _, _, _ = k, D, G, I
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 142081813118980
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, _consts[218]))
	p = Fn23738(m, l0, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = Fn23746(m, base.I64_extend_i32_s(p), 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33083
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	s = *(*int32)(unsafe.Add(a, _consts[219]))
	t = Fn23738(m, l0, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = Fn23746(m, base.I64_extend_i32_s(t), 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33085
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	w = *(*int32)(unsafe.Add(a, _consts[220]))
	x = Fn23738(m, l0, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = Fn23746(m, base.I64_extend_i32_s(x), 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33086
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33087
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33088
	d = Fn1572(m, c, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33089
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33090
	D = Fn1586(m, d, 45)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33091
	e = Fn1572(m, d, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33092
	if e == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33093
	G = Fn1586(m, e, 45)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33094
	I = Fn1572(m, e, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 33095
	K = Fn1573(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return K
	}
a:
	return 0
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
}
func Fn23756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, e, q, r, s, f, t, u, v, w, x, g, y int32
	var c, z, A, B, C, j, h, k, i, d, D, E, l, F int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33272
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	e = Fn22911(m, 83660144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33273
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	r = *(*int32)(unsafe.Add(a, _consts[221]))
	Fn23752(m, b, l1, r, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33274
	f = Fn22911(m, 83660400)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33275
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	u = *(*int32)(unsafe.Add(a, _consts[222]))
	Fn23752(m, b, l1, u, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33276
	w = Fn25510(m, 82575928)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = Fn22907(m, w, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = (g + 15) & -4
	z = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	B = *(*int32)(unsafe.Add(a, _consts[225]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	C = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j < 1 {
		goto b
	}
	h = c
	k = j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33277
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn22911(m, 83660656)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn23752(m, b, l1, i, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = k + -1
	if l != 0 {
		h = h + 4
		k = l
		goto c
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return
a:
	return
}
func Fn23854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, e, c, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F int64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37482
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37483
	i = *(*int32)(unsafe.Add(a, _consts[227]))
	Fn23755(m, i, l2, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37484
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37485
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37486
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn23737(m, d, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37487
	F = Fn23739(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37488
	o = *(*int32)(unsafe.Add(a, _consts[228]))
	p = Fn23738(m, c, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37489
	r = *(*int32)(unsafe.Add(a, _consts[229]))
	s = Fn23738(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37490
	u = *(*int32)(unsafe.Add(a, _consts[230]))
	v = Fn23738(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37491
	x = *(*int32)(unsafe.Add(a, _consts[231]))
	y = Fn23738(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37492
	A = Fn1980(m, base.F64_add(base.F64_div(base.F64_convert_i32_s(y), float64(1e+06)), base.F64_convert_i64_s(F*86400+base.I64_extend_i32_s(p)*3600+base.I64_extend_i32_s(s)*60+base.I64_extend_i32_s(v)+-62135683200)))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return A
c:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn23863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, e, i, u, v, w, j, x, f, y, z, A, k int32
	var B, C, l, c, D, E, F, G, H, I, J int32
	var d, g, n, h, o, p, q int64
	_ = B
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37504
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37505
	if l2 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1 < i {
		goto d
	}
	if i != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37506
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	u = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	v = *(*int32)(unsafe.Add(a, _consts[232]))
	if u == v {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37507
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	j = *(*int32)(unsafe.Add(a, _consts[233]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	x = *(*int32)(unsafe.Add(a, _consts[234]))
	f = Fn24163(m, j, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37509
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto a
	}
	Fn22925(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37510
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37511
	A = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 83975200571393
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if k == A {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 19553
	B = 0
	C = m.G0
	l = 16
	c = C - l
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	d = Fn25633(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = c + l
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37513
	g = 1000
	n = base.I64_div_s(d, g)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37514
	h = 1000
	o = 0
	p = base.I64_rem_s(d, h)
	if p != o {
		goto e
	}
	q = o
f:
	G = Fn23761(m, e, n-base.I64_extend_i32_u(base.B2i32(g^d < 0)&base.B2i32(n*g != d)), ((h^d)>>63&q+p)*1000)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 48
		return G
	}
b:
	return 0
e:
	q = h
	goto f
}
func Fn23875(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, u, v, d, w, i, x, y, j, z, A int32
	var B, e, f, g, k, C, D, l, E, F, n, h, G, o, H, I int32
	var p, J, K int32
	_, _, _ = q, z, C
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 35294
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	c = Fn22911(m, 82593744)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35295
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn2314(m, c, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l1 <= v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35296
	d = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35297
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = Fn2376(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35298
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1721(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < j {
		e = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35299
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = Fn1586(m, d, 46)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = B
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 35300
	if e < f {
		goto d
	}
	g = e
e:
	if l1 <= g {
		goto f
	}
	k = l1 - g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35301
	C = Fn1586(m, d, 48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = k + -1
	if l != 0 {
		k = l
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35302
	E = Fn1573(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = E
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return p
a:
	return 0
i:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35303
	n = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	h = Fn2370(m, c, l1, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 35305
	if h == o {
		goto i
	}
	H = Fn2376(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = H
	goto h
d:
	g = f
	goto e
}
func Fn23921(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, g, h, d, i, j, s, t, u, v int32
	var e, w, x, y, z, A, B, f, C, D, E, F, k, l, G, H int32
	var I, J int32
	_, _, _, _, _ = n, s, u, C, E
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 20001
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20002
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20003
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g < 1 {
		goto d
	}
	h = g
	d = 0
e:
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20004
	if d == h+-1 {
		goto g
	}
	i = 164
h:
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	s = Fn1723(m, c, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20005
	u = Fn1586(m, c, 39)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20006
	e = Fn3618(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20008
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto i
	}
	f = 0
b:
	C = Fn1723(m, c, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20009
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	E = Fn1586(m, c, 39)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20003
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	k = d + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k < l {
		h = l
		d = k
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20010
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	G = Fn1573(m, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return G
	}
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
g:
	i = 27528
	goto h
i:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1) < 2 {
		f = e
		goto b
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto b
}
func Fn24116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, e, c, d, s, t, u, v, w int32
	var x, f, h, i, j, y, z, A, B, C, D, g, E, F int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39787
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = int32(*(*uint8)(unsafe.Add(a, _consts[236])))
	if o&1 != 0 {
		goto e
	}
	Fn24110(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39788
	q = *(*int32)(unsafe.Add(a, _consts[237]))
	Fn24093(m, l2, 1, 2, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39789
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39790
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e <= 0 {
		goto c
	}
	c = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39791
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-2531) {
		f = d
		h = e
		goto g
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = v
	h = x
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39792
	if h <= 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39794
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if f == 0 {
		goto b
	}
	j = Fn24117(m, f, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z < 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39795
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = A
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return g
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = *(*int32)(unsafe.Add(a, _consts[232]))
	g = D
	goto d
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39792
	if e == 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39794
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	goto b
}
func Fn24219(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, g, h, c, r, i, s, t, u, d, v, w, x, e int32
	var f, j, y, z, k, A, B, C, D, l, E, F, G, H, I, J int32
	var K, n, o, L, N int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		n = g
		o = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30183
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	i = *(*int32)(unsafe.Add(a, _consts[238]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[238])) = i | 1
	Fn24220(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30185
	t = Fn24217(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = Fn22907(m, 82492552, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30186
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30187
	w = Fn1709(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 1 {
		goto e
	}
	e = (d + 15) & -4
	f = 0
	j = -1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30188
	y = Fn24221(m, c, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30189
	k = j + 1
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A <= k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30190
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = Fn24222(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30187
	l = C + f
	E = Fn1709(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l < E {
		e = e + 4
		f = l
		j = k
		goto f
	}
e:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(l0-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = K
	o = d
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return o
g:
	Fn22930(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
a:
	return 0
}
func Fn24238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, g, p, q, f, r, c, d, s, t, u int32
	var v, e, h, w, x, y, z, A, B, C, i, D, E, F, G, H int32
	var I int32
	_, _ = j, x
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39240
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[236])))
	if n&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39241
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[239]))
	Fn24093(m, l2, g, g, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39242
	f = Fn24092(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39243
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39244
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39245
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39246
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39247
	u = Fn1709(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 1 {
		goto d
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39248
	h = Fn24105(m, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39249
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	x = Fn1723(m, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39251
	z = Fn24221(m, c, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn24222(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39247
	i = B + e
	D = Fn1709(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i < D {
		e = i
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39252
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = Fn1573(m, d)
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
}
func Fn24360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, b, d, e, z, l, n, o, c, f, g, p, A, h, q int32
	var B, C, r, s, t, u, D, i, j, E, v, F, k, G, H, I int32
	var w int64
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 132881993170948
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l0 == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30940
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == z {
		goto e
	}
	i = d
	j = 0
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return j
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30944
	v = *(*int32)(unsafe.Add(a, _consts[240]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	F = *(*int32)(unsafe.Add(a, _consts[241]))
	k = Fn24163(m, v, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30946
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto b
	}
	Fn22925(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 200 < l2 {
		goto f
	}
	l = 1
	if e < l {
		i = d
		j = l
		goto c
	}
	n = 15
	o = -4
	c = (l0 + n) & o
	f = 0
	g = (l1 + n) & o
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30941
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30942
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A <= f {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == h {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30943
	B = Fn24188(m, q, h, l2+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	u = 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	i = D
	j = u
	goto c
d:
	r = 4
	s = 1
	t = f + s
	if e != t {
		c = c + r
		f = t
		g = g + r
		goto h
	}
	u = s
	goto i
a:
	return 0
}
func Fn24598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, t, g, c, u, v, w, h, x, i, j, y, d int32
	var z, A, B, C, D, E, e, k, f, l, n, F, o, G, H, I int32
	var p int64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 171897476087812
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if l2 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40024
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t <= 0 {
		goto d
	}
	g = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40027
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-2657) {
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
		goto b
	}
	i = h
e:
	j = Fn24446(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 40028
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40029
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = Fn23828(m, l1, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40030
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto f
	}
	e = 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k < 2 {
		goto g
	}
	f = g + 4
	l = k + -1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40031
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn24546(m, l1, e, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = l + -1
	if o != 0 {
		f = f + 4
		l = o
		goto h
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return e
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
	return 0
f:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-2657) {
		e = d
		goto c
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto c
}
func Fn25649(m *base.Module, l0 float32) float32 {
	b := m.M
	var af, v, h, d, e, ag, f, G, w, C, H, I, J, g int32
	var x, i, K, D, L, j, N, E, O, y, k, P, Q, l, R, S float64
	var n, T, U, z, o, V, W, p, X, A, q, F, Y, Z, aa, c float64
	var r, ab, s, ac, B, t, ad, u, ae float64
	var a float32
	af = m.G0
	v = af - 16
	m.G0 = v
	h = base.I32_reinterpret_f32(l0)
	d = h & 2147483647
	if 1061752794 < uint32(d) {
		if uint32(d) < 1081824210 {
			E = base.F64_promote_f32(l0)
			if uint32(d) < 1075235812 {
				if -1 < h {
					S = base.F64_add(E, float64(-1.5707963267948966))
					n = base.F64_mul(S, S)
					T = base.F64_mul(n, n)
					a = base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(n, float64(-0.499999997251031)), float64(1)), base.F64_mul(T, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(n, T), base.F64_add(base.F64_mul(n, float64(2.439044879627741e-05)), float64(-0.001388676377460993)))))
				} else {
					Q = base.F64_add(E, float64(1.5707963267948966))
					l = base.F64_mul(Q, Q)
					R = base.F64_mul(l, l)
					a = base.F32_neg(base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l, float64(-0.499999997251031)), float64(1)), base.F64_mul(R, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(l, R), base.F64_add(base.F64_mul(l, float64(2.439044879627741e-05)), float64(-0.001388676377460993))))))
				}
			} else {
				if -1 < h {
					O = float64(-3.141592653589793)
				} else {
					O = float64(3.141592653589793)
				}
				y = base.F64_neg(base.F64_add(O, E))
				k = base.F64_mul(y, y)
				P = base.F64_mul(y, k)
				a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(P, base.F64_mul(k, k)), base.F64_add(base.F64_mul(k, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(y, base.F64_mul(P, base.F64_add(base.F64_mul(k, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
			}
		} else {
			if 1088565718 <= uint32(d) {
				if 2139095039 < uint32(d) {
					a = base.F32_sub(l0, l0)
				} else {
					e = v + 8
					ag = m.G0
					f = ag - 16
					m.G0 = f
					G = base.I32_reinterpret_f32(l0)
					w = G & 2147483647
					if 1305022426 < uint32(w) {
						if 2139095039 < uint32(w) {
							*(*float64)(unsafe.Add(b, uint32(e))) = base.F64_promote_f32(base.F32_sub(l0, l0))
							g = 0
						} else {
							H = 23
							I = int32(uint32(w)>>(uint(H)%32)) + -150
							*(*float64)(unsafe.Add(b, uint32(f))) = base.F64_promote_f32(base.F32_reinterpret_i32(w - I<<(uint(H)%32)))
							J = Fn25639(m, f, f+8, I, 1, 0)
							b = m.M
							aa = *(*float64)(unsafe.Add(b, uint32(f)+8))
							if -1 < G {
								*(*float64)(unsafe.Add(b, uint32(e))) = aa
								g = J
							} else {
								*(*float64)(unsafe.Add(b, uint32(e))) = base.F64_neg(aa)
								g = 0 - J
							}
						}
					} else {
						A = base.F64_promote_f32(l0)
						q = base.F64_add(base.F64_add(base.F64_mul(A, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
						F = base.F64_add(base.F64_add(A, base.F64_mul(q, float64(-1.5707963109016418))), base.F64_mul(q, float64(-1.5893254773528196e-08)))
						*(*float64)(unsafe.Add(b, uint32(e))) = F
						C = base.I32_trunc_sat_f64_s(q)
						if base.F64_lt(F, float64(-0.7853981852531433)) == 0 {
							if base.F64_gt(F, float64(0.7853981852531433)) == 0 {
								g = C
							} else {
								Z = base.F64_add(q, float64(1))
								*(*float64)(unsafe.Add(b, uint32(e))) = base.F64_add(base.F64_add(A, base.F64_mul(Z, float64(-1.5707963109016418))), base.F64_mul(Z, float64(-1.5893254773528196e-08)))
								g = C + 1
							}
						} else {
							Y = base.F64_add(q, float64(-1))
							*(*float64)(unsafe.Add(b, uint32(e))) = base.F64_add(base.F64_add(A, base.F64_mul(Y, float64(-1.5707963109016418))), base.F64_mul(Y, float64(-1.5893254773528196e-08)))
							g = C + -1
						}
					}
					m.G0 = f + 16
					c = *(*float64)(unsafe.Add(b, uint32(v)+8))
					switch g & 3 {
					default:
						r = base.F64_mul(c, c)
						ab = base.F64_mul(c, r)
						a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(ab, base.F64_mul(r, r)), base.F64_add(base.F64_mul(r, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(c, base.F64_mul(ab, base.F64_add(base.F64_mul(r, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
					case 1:
						s = base.F64_mul(c, c)
						ac = base.F64_mul(s, s)
						a = base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(s, float64(-0.499999997251031)), float64(1)), base.F64_mul(ac, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(s, ac), base.F64_add(base.F64_mul(s, float64(2.439044879627741e-05)), float64(-0.001388676377460993)))))
					case 2:
						B = base.F64_neg(c)
						t = base.F64_mul(B, B)
						ad = base.F64_mul(B, t)
						a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(ad, base.F64_mul(t, t)), base.F64_add(base.F64_mul(t, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(B, base.F64_mul(ad, base.F64_add(base.F64_mul(t, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
					case 3:
						u = base.F64_mul(c, c)
						ae = base.F64_mul(u, u)
						a = base.F32_neg(base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(u, float64(-0.499999997251031)), float64(1)), base.F64_mul(ae, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(u, ae), base.F64_add(base.F64_mul(u, float64(2.439044879627741e-05)), float64(-0.001388676377460993))))))
					}
				}
			} else {
				D = base.F64_promote_f32(l0)
				if 1085271520 <= uint32(d) {
					if -1 < h {
						U = float64(-6.283185307179586)
					} else {
						U = float64(6.283185307179586)
					}
					z = base.F64_add(U, D)
					o = base.F64_mul(z, z)
					V = base.F64_mul(z, o)
					a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(V, base.F64_mul(o, o)), base.F64_add(base.F64_mul(o, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(z, base.F64_mul(V, base.F64_add(base.F64_mul(o, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
				} else {
					if -1 < h {
						W = base.F64_add(D, float64(-4.71238898038469))
						p = base.F64_mul(W, W)
						X = base.F64_mul(p, p)
						a = base.F32_neg(base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(p, float64(-0.499999997251031)), float64(1)), base.F64_mul(X, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(p, X), base.F64_add(base.F64_mul(p, float64(2.439044879627741e-05)), float64(-0.001388676377460993))))))
					} else {
						L = base.F64_add(D, float64(4.71238898038469))
						j = base.F64_mul(L, L)
						N = base.F64_mul(j, j)
						a = base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(j, float64(-0.499999997251031)), float64(1)), base.F64_mul(N, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(j, N), base.F64_add(base.F64_mul(j, float64(2.439044879627741e-05)), float64(-0.001388676377460993)))))
					}
				}
			}
		}
	} else {
		if uint32(d) < 964689920 {
			a = l0
		} else {
			x = base.F64_promote_f32(l0)
			i = base.F64_mul(x, x)
			K = base.F64_mul(x, i)
			a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(K, base.F64_mul(i, i)), base.F64_add(base.F64_mul(i, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(x, base.F64_mul(K, base.F64_add(base.F64_mul(i, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
		}
	}
	m.G0 = v + 16
	return a
}
func Fn25662(m *base.Module, l0 float32) float32 {
	b := m.M
	var ae, v, h, d, e, af, f, G, w, D, H, I, J, g int32
	var K, i, L, N, O, j, P, E, x, k, Q, y, l, R, z, n float64
	var S, A, o, T, B, p, F, U, V, W, c, q, X, C, r, Y float64
	var s, Z, t, aa, ab, ac, u, ad float64
	var a float32
	ae = m.G0
	v = ae - 16
	m.G0 = v
	h = base.I32_reinterpret_f32(l0)
	d = h & 2147483647
	if 1061752794 < uint32(d) {
		if uint32(d) < 1081824210 {
			E = base.F64_promote_f32(l0)
			if 1075235811 < uint32(d) {
				if -1 < h {
					ab = float64(-3.141592653589793)
				} else {
					ab = float64(3.141592653589793)
				}
				ac = base.F64_add(ab, E)
				u = base.F64_mul(ac, ac)
				ad = base.F64_mul(u, u)
				a = base.F32_neg(base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(u, float64(-0.499999997251031)), float64(1)), base.F64_mul(ad, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(u, ad), base.F64_add(base.F64_mul(u, float64(2.439044879627741e-05)), float64(-0.001388676377460993))))))
			} else {
				if -1 < h {
					y = base.F64_sub(float64(1.5707963267948966), E)
					l = base.F64_mul(y, y)
					R = base.F64_mul(y, l)
					a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(R, base.F64_mul(l, l)), base.F64_add(base.F64_mul(l, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(y, base.F64_mul(R, base.F64_add(base.F64_mul(l, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
				} else {
					x = base.F64_add(E, float64(1.5707963267948966))
					k = base.F64_mul(x, x)
					Q = base.F64_mul(x, k)
					a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(Q, base.F64_mul(k, k)), base.F64_add(base.F64_mul(k, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(x, base.F64_mul(Q, base.F64_add(base.F64_mul(k, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
				}
			}
		} else {
			if 1088565718 <= uint32(d) {
				if 2139095039 < uint32(d) {
					a = base.F32_sub(l0, l0)
				} else {
					e = v + 8
					af = m.G0
					f = af - 16
					m.G0 = f
					G = base.I32_reinterpret_f32(l0)
					w = G & 2147483647
					if 1305022426 < uint32(w) {
						if 2139095039 < uint32(w) {
							*(*float64)(unsafe.Add(b, uint32(e))) = base.F64_promote_f32(base.F32_sub(l0, l0))
							g = 0
						} else {
							H = 23
							I = int32(uint32(w)>>(uint(H)%32)) + -150
							*(*float64)(unsafe.Add(b, uint32(f))) = base.F64_promote_f32(base.F32_reinterpret_i32(w - I<<(uint(H)%32)))
							J = Fn25639(m, f, f+8, I, 1, 0)
							b = m.M
							W = *(*float64)(unsafe.Add(b, uint32(f)+8))
							if -1 < G {
								*(*float64)(unsafe.Add(b, uint32(e))) = W
								g = J
							} else {
								*(*float64)(unsafe.Add(b, uint32(e))) = base.F64_neg(W)
								g = 0 - J
							}
						}
					} else {
						B = base.F64_promote_f32(l0)
						p = base.F64_add(base.F64_add(base.F64_mul(B, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
						F = base.F64_add(base.F64_add(B, base.F64_mul(p, float64(-1.5707963109016418))), base.F64_mul(p, float64(-1.5893254773528196e-08)))
						*(*float64)(unsafe.Add(b, uint32(e))) = F
						D = base.I32_trunc_sat_f64_s(p)
						if base.F64_lt(F, float64(-0.7853981852531433)) == 0 {
							if base.F64_gt(F, float64(0.7853981852531433)) == 0 {
								g = D
							} else {
								V = base.F64_add(p, float64(1))
								*(*float64)(unsafe.Add(b, uint32(e))) = base.F64_add(base.F64_add(B, base.F64_mul(V, float64(-1.5707963109016418))), base.F64_mul(V, float64(-1.5893254773528196e-08)))
								g = D + 1
							}
						} else {
							U = base.F64_add(p, float64(-1))
							*(*float64)(unsafe.Add(b, uint32(e))) = base.F64_add(base.F64_add(B, base.F64_mul(U, float64(-1.5707963109016418))), base.F64_mul(U, float64(-1.5893254773528196e-08)))
							g = D + -1
						}
					}
					m.G0 = f + 16
					c = *(*float64)(unsafe.Add(b, uint32(v)+8))
					switch g & 3 {
					default:
						q = base.F64_mul(c, c)
						X = base.F64_mul(q, q)
						a = base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(q, float64(-0.499999997251031)), float64(1)), base.F64_mul(X, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(q, X), base.F64_add(base.F64_mul(q, float64(2.439044879627741e-05)), float64(-0.001388676377460993)))))
					case 1:
						C = base.F64_neg(c)
						r = base.F64_mul(C, C)
						Y = base.F64_mul(C, r)
						a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(Y, base.F64_mul(r, r)), base.F64_add(base.F64_mul(r, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(C, base.F64_mul(Y, base.F64_add(base.F64_mul(r, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
					case 2:
						s = base.F64_mul(c, c)
						Z = base.F64_mul(s, s)
						a = base.F32_neg(base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(s, float64(-0.499999997251031)), float64(1)), base.F64_mul(Z, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(s, Z), base.F64_add(base.F64_mul(s, float64(2.439044879627741e-05)), float64(-0.001388676377460993))))))
					case 3:
						t = base.F64_mul(c, c)
						aa = base.F64_mul(c, t)
						a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(aa, base.F64_mul(t, t)), base.F64_add(base.F64_mul(t, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(c, base.F64_mul(aa, base.F64_add(base.F64_mul(t, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
					}
				}
			} else {
				if uint32(d) <= 1085271519 {
					if -1 < h {
						A = base.F64_add(base.F64_promote_f32(l0), float64(-4.71238898038469))
						o = base.F64_mul(A, A)
						T = base.F64_mul(A, o)
						a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(T, base.F64_mul(o, o)), base.F64_add(base.F64_mul(o, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(A, base.F64_mul(T, base.F64_add(base.F64_mul(o, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
					} else {
						z = base.F64_sub(float64(-4.71238898038469), base.F64_promote_f32(l0))
						n = base.F64_mul(z, z)
						S = base.F64_mul(z, n)
						a = base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(S, base.F64_mul(n, n)), base.F64_add(base.F64_mul(n, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(z, base.F64_mul(S, base.F64_add(base.F64_mul(n, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
					}
				} else {
					if -1 < h {
						N = float64(-6.283185307179586)
					} else {
						N = float64(6.283185307179586)
					}
					O = base.F64_add(N, base.F64_promote_f32(l0))
					j = base.F64_mul(O, O)
					P = base.F64_mul(j, j)
					a = base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(j, float64(-0.499999997251031)), float64(1)), base.F64_mul(P, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(j, P), base.F64_add(base.F64_mul(j, float64(2.439044879627741e-05)), float64(-0.001388676377460993)))))
				}
			}
		}
	} else {
		if uint32(d) < 964689920 {
			a = float32(1)
		} else {
			K = base.F64_promote_f32(l0)
			i = base.F64_mul(K, K)
			L = base.F64_mul(i, i)
			a = base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(i, float64(-0.499999997251031)), float64(1)), base.F64_mul(L, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(i, L), base.F64_add(base.F64_mul(i, float64(2.439044879627741e-05)), float64(-0.001388676377460993)))))
		}
	}
	m.G0 = v + 16
	return a
}
