package p135

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p134"
	"math"
	"unsafe"
)

func Fn245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, i, c, j, o, p, f, d, g, q, e, r, s, t int32
	var h, u, v, w, k, x, y, z, A int32
	var B, C int64
	_ = v
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 447582836883459
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto b
	}
	if uint32(l1+-65) < 26 {
		goto c
	}
	j = l1
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if o == p {
		goto e
	}
	f = l1
f:
	d = f + -32
	if 96 < uint32(d) {
		goto g
	}
	if uint32(d) < 64 {
		goto h
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B | int64(1)<<(uint(base.I64_extend_i32_u(d))%64)
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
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
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104214
	g = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104215
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	e = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104216
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104217
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	h = Fn1572(m, e, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104219
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	v = Fn1586(m, h, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104220
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn1573(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104221
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1605(m, g, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104222
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = l1 | 32
	goto d
e:
	f = j
	goto f
h:
	C = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C | int64(1)<<(uint(base.I64_extend_i32_u(d))%64)
	goto i
a:
	return
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, f, c, p, q, r, s, t, g, u, d, v int32
	var w, x, y, z, h, A, e, j, B, C, D, E, F, i, G, H int32
	var I, J, K int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 120753
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l2 == k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120754
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o <= 0 {
		goto b
	}
	f = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120755
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto g
	}
	g = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120756
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u <= 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120757
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto h
	}
	h = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120758
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A <= 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 120760
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = 0
	if e == j {
		i = j
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if D&-2 == 5426 {
		i = e
		goto e
	}
	E = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = E
e:
	Fn511(m, l1, g, h, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return H
b:
	Fn22930(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
g:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-5331) < 2 {
		g = c
		goto c
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = s
		goto c
	}
a:
	return 0
h:
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-5330) < 8 {
		h = d
		goto d
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto d
}
func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, f, t, c, u, g, h, v, w, i, d int32
	var x, j, y, z, A, B, C, e, k, D, E, F, G, H, I, l int32
	var J, K int32
	var n int64
	_ = v
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 476445017112580
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if r&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110932
	f = Fn24804(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110933
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = Fn527(m, l0, l1, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		l = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 110934
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110935
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	v = Fn445(m, h, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110936
	i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn24991(m, l0, i, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110937
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	if d == j {
		e = j
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-5335) < 2 {
		e = d
		goto b
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110938
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	D = Fn452(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	l = e
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return l
a:
	return 0
e:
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
func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, f, t, c, u, g, h, v, w, i, d int32
	var x, j, y, z, A, B, C, e, k, D, E, F, G, H, I, l int32
	var J, K int32
	var n int64
	_ = v
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 476509441622020
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if r&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110947
	f = Fn24807(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110948
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = Fn527(m, l0, l1, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		l = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 110949
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110950
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	v = Fn445(m, h, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110951
	i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn24991(m, l0, i, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110952
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	if d == j {
		e = j
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-5335) < 2 {
		e = d
		goto b
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110953
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	D = Fn452(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	l = e
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return l
a:
	return 0
e:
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
func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, b, l, n, o, e, p, g, q, r, c, s, t, u, v int32
	var w, x, y, d, z, A, h, B, C, D, f, i, E, F, G, H int32
	var I, J, K int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 115154
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115155
	e = Fn25006(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115157
	g = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	q = Fn25510(m, 82571160)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = Fn25005(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115159
	z = Fn2054(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115160
	if g == h {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 115162
	if f == i {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if G&-2 == 738 {
		goto d
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
a:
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
}
func Fn555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, e, c, i, s, t, j, f, u, g, v int32
	var w, k, h, x, y, z, A, d, B int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 478931803176964
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111511
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = e
e:
	if c == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111512
	s = Fn24778(m, l1, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j != e {
		c = j
		goto e
	}
f:
	d = 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111513
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if u != 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	if c == e {
		d = c
		goto b
	}
i:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111514
	Fn656(m, l0, c, base.B2i32(l2 != g))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = c
	goto b
h:
	if l2 == 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == c {
		d = c
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 111515
	h = Fn1696(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111517
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn1794(m, h, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var o, p, b, q, c, r, d, s, e, t, u, v, f, w, x int32
	var y, i, j, z, g, A, h, B, k, l, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151830
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if l0 == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151831
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = Fn1247(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151832
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151833
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = Fn1247(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151834
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151835
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn1247(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151836
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if u&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151837
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151838
	if c == 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151839
	i = *(*float64)(unsafe.Add(a, uint32(c)+16))
	j = *(*float64)(unsafe.Add(a, uint32(c)+24))
	z = *(*float64)(unsafe.Add(a, uint32(d)+24))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if e == f {
		goto a
	}
	g = base.F64_sub(y, i)
	A = *(*float64)(unsafe.Add(a, uint32(e)+24))
	h = base.F64_sub(z, j)
	B = *(*float64)(unsafe.Add(a, uint32(e)+16))
	k = base.F64_sub(base.F64_mul(g, base.F64_sub(A, j)), base.F64_mul(h, base.F64_sub(B, i)))
	l = base.F64_mul(k, k)
	if base.F64_lt(l, float64(1e-10)) != 0 {
		n = float64(0)
		goto d
	}
	n = base.F64_div(l, base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h)))
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return n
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
	return float64(0)
}
func Fn757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, d, n, e, o, f, p, g, q, r, s int32
	var t, u, c, v, w, x, y, z, A, B, C, D int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146134
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146135
	d = Fn536(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146136
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn24896(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146137
	f = Fn537(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146138
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn24896(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if g <= e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146139
	r = Fn536(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146141
	if l0 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146142
	v = Fn24897(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146143
	x = Fn24896(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = x
	if e < g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146144
	Fn755(m, l0, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	m.G0 = b + 32
	return C
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146140
	t = Fn537(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto e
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146145
	Fn756(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, f, q, r, s, t, u, v, w, x, c, y int32
	var z, A, B, C, D, g, E, F, G, H, I, h, J, K, L, N int32
	var d, O, P, Q, R, i, S, T, e, j, k int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146500
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	q = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if q&f != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146501
	s = Fn536(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146502
	u = Fn537(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = Fn24897(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146505
	A = Fn24896(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146507
	C = Fn24896(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = Fn24812(m, y, A, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146508
	F = Fn24813(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146510
	J = Fn24968(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = h - J
h:
	if l2 < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146512
	O = Fn537(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = O
j:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	if i == l1 {
		goto k
	}
	e = -1
l:
	if g != 0 {
		goto m
	}
	j = 0 - e
n:
	if j < 0 {
		goto o
	}
	k = d
p:
	return k
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146503
	w = Fn536(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146511
	L = Fn24968(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146509
	H = Fn24944(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146513
	Q = Fn536(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = Q
	goto j
k:
	e = 1
	goto l
m:
	j = e
	goto n
o:
	k = S - d
	goto p
}
func Fn882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, c, n, o, p, d, e, i, f, g, q, h, r int32
	var s, t, u, v int32
	var w, x, y, z float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 143787
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143788
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn1454(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 143789
	o = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if o&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143790
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143791
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143792
	w = *(*float64)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_lt(w, x) == 0 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)+24))
	z = *(*float64)(unsafe.Add(a, uint32(e)+24))
	if base.F64_lt(y, z) == 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 143793
	if l0 == i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143794
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143795
	if g < 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q <= g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+g<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	Fn1455(m, h, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return
d:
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
b:
	return
}
func Fn896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, d, c, l, n, o, p, q, r, s, t int32
	var u, v, e, w, f, x, y, z, A, B, C, D, E, F, G, H int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121363
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121364
	if l0 == 0 {
		goto b
	}
	d = l0
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121365
	l = Fn24758(m, d, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121367
	o = Fn24758(m, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn1917(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121368
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121370
	s = Fn24758(m, c, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn1917(m, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if q != u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121371
	e = Fn24753(m, d, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121372
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn24753(m, c, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121364
	if e != 0 {
		d = e
		c = f
		goto e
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121373
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = Fn24758(m, d, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121374
	A = Fn1917(m, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121376
	if c == 0 {
		goto b
	}
	C = Fn24758(m, c, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121377
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = Fn1917(m, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return A - E
}
func Fn919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, p, q, c, f, r, s, i, t, u, j, d int32
	var e, v, w, x, y, z, A, g, B, h, C, D, E, F int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146608
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146609
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < 1 {
		goto c
	}
	c = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146611
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	r = Fn24729(m, f, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == l1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146609
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	i = c + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i < t {
		c = i
		goto f
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = u + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146612
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146613
	e = Fn24729(m, d, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146615
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto h
	}
	g = 0
d:
	Fn24730(m, d, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146617
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn24730(m, h, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
h:
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-5335) < 2 {
		g = e
		goto d
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto d
}
func Fn959(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, c, S, T, U int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = d, h, k, o, r, u, x, A, D, G, J, N, Q
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141797
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = Fn24794(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141798
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = Fn24794(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141799
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = Fn24794(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141800
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = Fn24794(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141801
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = Fn24794(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141802
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	x = Fn24794(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141803
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	A = Fn24794(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141804
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	D = Fn24794(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141805
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	G = Fn24794(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141806
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	J = Fn24794(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141807
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	N = Fn24794(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141808
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = Fn24794(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141809
	c = Fn22911(m, 82591976)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141811
	Fn22925(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn1034(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, c, S, T, U int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = d, h, k, o, r, u, x, A, D, G, J, N, Q
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 116818
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	h = Fn24794(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116819
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	k = Fn24794(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116820
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = Fn24794(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116821
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	r = Fn24794(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116822
	t = *(*int32)(unsafe.Add(a, _consts[23]))
	u = Fn24794(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116823
	w = *(*int32)(unsafe.Add(a, _consts[24]))
	x = Fn24794(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116824
	z = *(*int32)(unsafe.Add(a, _consts[25]))
	A = Fn24794(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116825
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	D = Fn24794(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116826
	F = *(*int32)(unsafe.Add(a, _consts[27]))
	G = Fn24794(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116827
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = Fn24794(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116828
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	N = Fn24794(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116829
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = Fn24794(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116830
	c = Fn22911(m, 82591976)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116831
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116832
	Fn22925(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn1204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, h, c, i, d, w, j, k, x, e, f int32
	var y, l, n, z, A, B, C, g, D, o, p, E, F, G int32
	var q int64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 662464345669636
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if u&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
d:
	h = 0
	c = h
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154243
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154244
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154245
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w <= c {
		goto b
	}
	j = (d + 15) & -4
	k = c << 2
	x = *(*int32)(unsafe.Add(a, uint32(j+k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154246
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154247
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154248
	f = c | 2
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y <= f {
		goto b
	}
	l = (e + 15) & -4
	n = f << 2
	z = *(*int32)(unsafe.Add(a, uint32(l+n)))
	if x <= z {
		goto f
	}
	p = 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return p
c:
	return 0
b:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154249
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A <= c {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l+k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154250
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C <= f {
		goto b
	}
	g = 1
	D = *(*int32)(unsafe.Add(a, uint32(j+n)))
	o = base.B2i32(B <= D)
	if (i^g)&o != 0 {
		c = g
		i = g
		goto e
	}
	p = o
	goto g
}
func Fn3175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, y, b, j, k, l, z, A, n, f, o, c, d, e, B, C int32
	var D, E, F, p, G, H, q, I, r, s, J, K, L, N, t, u int32
	var g, v, w, O, h, P, x, Q int32
	var R, S int64
	i = 0
	y = m.G0
	b = y - 208
	m.G0 = b
	j = -1
	k = i
	l = i
e:
	if j == 1 {
		c = k
		d = l
		goto f
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A
	f = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	o = b + 12
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	c = z
	d = b + 188
f:
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 55955
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	if e != 0 {
		goto i
	}
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 208
	return x
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto j
a:
	N = int32(m.ExcTag)
	S = int64(m.ExcVals[0])
	m.ExcPending = 0
	if N == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(H)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if c != 1 {
		goto m
	}
	I = 0
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = I
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s < J {
		x = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 55957
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = r
	Fn22925(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+132))
	R = m.T0[E].(func(*base.Module, int32, int32) int64)(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 55956
	p = Fn2076(m, R)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	x = p
	goto c
m:
	Fn95(m, q, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
k:
	t = int32(S)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == 0 {
		goto d
	}
	if v == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O == v {
		goto n
	}
	h = 0
o:
	if h != 0 {
		goto p
	}
	Fn95(m, g, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j = h
	k = u
	l = d
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = w
	goto o
}
func Fn3544(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, d, p, q, r, s, c, t, u, v int32
	var w, x, y, z, f, A, B, C, e, D, E, F, G, H, I, g int32
	var J, K, L, N, O, h, P, Q int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2834
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+104))
	d = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2836
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+224))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2837
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2838
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		h = u
		goto c
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2839
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+104))
	e = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2841
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+76))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2838
	g = H + f
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+108))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		f = g
		goto d
	}
	h = g
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return h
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
}
func Fn3563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, h, s, t, u, c, v, w, d, i, g, x, j int32
	var e, k, y, z, A, l, B, C, D, n, E, F, G, H, o, I int32
	var J, K, f, L, N int32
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
		f = 1
		goto b
	}
	h = 0
	if l1 == h {
		f = h
		goto b
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if base.B2i32(uint32(c+-1497) < 6794)&base.B2i32(uint32(c+-1509) < 4294967294)&(base.B2i32(uint32(c+-3969) < 4294964840)&base.B2i32(uint32(c+-4347) < 4294966920))&base.B2i32(uint32(c+-6365) < 4294965282)&(base.B2i32(uint32(c+-7025) < 4294966638)&base.B2i32(uint32(c+-8289) < 4294966034)) == 0 {
		f = s
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 86633
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if base.B2i32(uint32(d+-1497) < 6794)&base.B2i32(uint32(d+-1509) < 4294967294)&(base.B2i32(uint32(d+-3969) < 4294964840)&base.B2i32(uint32(d+-4347) < 4294966920))&base.B2i32(uint32(d+-6365) < 4294965282)&(base.B2i32(uint32(d+-7025) < 4294966638)&base.B2i32(uint32(d+-8289) < 4294966034)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = l1
	k = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86635
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+116))
	l = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	C = Fn3990(m, k, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86637
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+140))
	o = m.T0[H].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86638
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	J = Fn3990(m, n, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		f = 1
		goto b
	}
e:
	f = 0
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return f
f:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86634
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if g == 0 {
		goto f
	}
	e = g
	k = j
	goto d
a:
	return 0
}
func Fn3571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, h, s, t, u, c, v, w, d, i, g, x, j int32
	var e, k, y, z, A, l, B, C, D, n, E, F, G, H, o, I int32
	var J, K, f, L, N int32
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
		f = 1
		goto b
	}
	h = 0
	if l1 == h {
		f = h
		goto b
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if base.B2i32(uint32(c+-1497) < 6794)&base.B2i32(uint32(c+-1509) < 4294967294)&(base.B2i32(uint32(c+-3969) < 4294964840)&base.B2i32(uint32(c+-4347) < 4294966920))&base.B2i32(uint32(c+-6365) < 4294965282)&(base.B2i32(uint32(c+-7025) < 4294966638)&base.B2i32(uint32(c+-8289) < 4294966034)) == 0 {
		f = s
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55361
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if base.B2i32(uint32(d+-1497) < 6794)&base.B2i32(uint32(d+-1509) < 4294967294)&(base.B2i32(uint32(d+-3969) < 4294964840)&base.B2i32(uint32(d+-4347) < 4294966920))&base.B2i32(uint32(d+-6365) < 4294965282)&(base.B2i32(uint32(d+-7025) < 4294966638)&base.B2i32(uint32(d+-8289) < 4294966034)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = l1
	k = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55363
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+116))
	l = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	C = Fn3990(m, k, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55365
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+140))
	o = m.T0[H].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55366
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	J = Fn3990(m, n, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		f = 1
		goto b
	}
e:
	f = 0
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return f
f:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55362
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if g == 0 {
		goto f
	}
	e = g
	k = j
	goto d
a:
	return 0
}
func Fn3593(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, e, f, g, j, c, t, k, u, v, w int32
	var l, h, d, x, n, y, z, A, i, B, C, D, E, F int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59416
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = Fn3592(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	h = f
	d = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59420
	if d < 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if x <= d {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+d<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59421
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	y = Fn3594(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return n
b:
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59422
	i = Fn22911(m, 82670264)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59423
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1610(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59424
	Fn22925(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59417
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	c = Fn3595(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59419
	if c == k {
		goto c
	}
	h = c
	d = l
	goto f
}
func Fn3675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, k, l, g, v, w, h, n, i, o, j, p, c int32
	var d, e, x, q, y, f, z, A, r, B, C, D int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4444
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if l1 == s {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l < k {
		goto d
	}
	g = l
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4446
	v = base.I32_div_s(g+31, int32(32))
	Fn3664(m, l0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4447
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4448
	if i == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4449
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4450
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4451
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x <= d {
		goto c
	}
	q = (e+15)&-4 + c
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4452
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4453
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z <= d {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+c)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A | y
	r = d + 1
	if j != r {
		c = c + 4
		d = r
		goto i
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
c:
	Fn22930(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	g = k
	goto e
b:
	return
f:
	j = n
	goto g
}
func Fn3878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, b, n, o, p, q, d, e, r, c, s, t, u, v, w int32
	var x, g, y, f, z, A, B, C, D, h, i, j, E, F, G, H int32
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 71116068487169
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 71833328025600
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	Fn3885(m, l0, l1, 263)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16559
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == p {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16560
	if e < 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r <= e {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+e<<2)))
	if c == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-2153) < 2 {
		goto e
	}
d:
	h = base.B2i32(c != 0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16564
	if h != 0 {
		goto g
	}
	i = 616
h:
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16565
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn3880(m, l0, l2, j)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 48
		return
	}
a:
	return
c:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-2153) < 2 {
		f = c
		goto i
	}
	g = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = g
i:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
	goto f
g:
	i = 612
	goto h
}
func Fn4141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, c, t, f, e, g, h, u, v, w, x, i int32
	var j, k, y, z, l, A, B, C, D, d, E, n, F, o, G, H int32
	var I int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 155482
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	Fn4135(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155483
	c = Fn22911(m, 82675456)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if f != 0 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155484
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = g
c:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = base.I32_div_s(h-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	if e != 0 {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155485
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = i
d:
	k = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	l = 2048
	A = base.I32_div_s(j-z, l)
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = base.I32_div_s(l0-C, l)
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155486
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == k {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E + n
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = F + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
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
}
func Fn4710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, e, c, l, n, o, p, q, r, s, g, t, u int32
	var v, h, w, x, y, f, z, A, B, C, D, d, E, F int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 167568149053444
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l0 == i {
		goto b
	}
	e = -1
	c = Fn4711(m, l0, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39016
	n = Fn1709(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39017
	if l3 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if p < n+l1 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39018
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39019
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+68))
	g = m.T0[s].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39021
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = Fn1955(m, g, c, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39022
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1709(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h < 0 {
		d = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39023
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn4898(m, l3, x, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39025
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+116))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h+l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return d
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
func Fn4742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, f, c, i, s, t, d, j, u, v, w, x, k int32
	var y, z, A, B, C, g, e, D, l, n, E, F, G, H, I, h int32
	var J, o, K int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 165141492531202
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == p {
		goto b
	}
	c = 0
	i = f
c:
	s = Fn1709(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38452
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == j {
		goto b
	}
	u = Fn1709(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = u
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return o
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
f:
	goto b
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38454
	if d == 0 {
		goto b
	}
	w = Fn1702(m, d, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38455
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38456
	k = l1 + c
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l2, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if w == B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38458
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	e = Fn1702(m, g, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38459
	if 25 < uint32(e+-97) {
		goto h
	}
	n = (e + 96) & 95
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38460
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l2, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n != H {
		o = -1
		goto e
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38450
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		c = c + 1
		i = h
		goto c
	}
	goto f
h:
	if uint32(e+-65) < 26 {
		goto j
	}
	l = e
k:
	n = l
	goto i
j:
	l = e | 32
	goto k
}
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, o, b, p, e, j, q, r, f, g, c, s, t, u, v, k int32
	var w, h, x, y, z, A, B, C, l, d, D, E, F, G, H, n int32
	var I, J int32
	i = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 157139968458754
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36588
	if l3 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36589
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	Fn4898(m, l3, q, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if j < 1 {
		goto c
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36593
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	c = Fn3618(m, g, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-971) < 154 {
		h = c
		goto e
	}
	k = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	h = k
e:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+184))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, x, l1, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if 0 <= B {
		goto f
	}
	l = f + 1
	if j != l {
		f = l
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36591
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+116))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	n = G
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return n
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
	return 0
f:
	n = -1
	goto g
}
func Fn5110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, b, j, c, k, d, l, n, o, p, e, f, q, r int32
	var s int32
	g = l1
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3787
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 82689424)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3788
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82654536)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3789
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3661(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3790
	Fn4472(m, c, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3792
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
	e = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if l0 == e {
		goto c
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(e == f))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(base.B2i32(q == f))
c:
	if l0 == 0 {
		goto d
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(r)
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(g)
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return c
}
func Fn5523(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, e, q, d, r int32
	var s, t int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i == f {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104877
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if k != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p == 0 {
		goto e
	}
	e = 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104882
	d = Fn22911(m, 82587408)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104883
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104884
	Fn22925(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 1
	goto f
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104874
	c = Fn22911(m, 82587408)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104875
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104876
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
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, b, n, e, d, o, i, p, j, q, r, s, f, c, g int32
	var t, u, v, w, x, y, z, h, A, B, C, D, E, F int32
	_ = A
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96288
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l2 == k {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = e
d:
	g = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l4
	if l5 == g {
		goto e
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l5
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96294
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	A = Fn3413(m, h, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96295
	C = Fn8460(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96289
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	d = Fn5520(m, l0, l1, l2, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = Fn5510(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96291
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96292
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == j {
		goto b
	}
	c = f
	goto d
a:
	return 0
}
func Fn5560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, o, b, p, h, q, r, s, i, c, t, u, v, j, d, w int32
	var x, y, z, n, A, e, B, f, C, D, E, F, G, H, g, I int32
	var J, k, K, L int32
	l = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 414442869227523
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == l {
		goto a
	}
	q = Fn17703(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	if l1 == s {
		k = l
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96497
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto a
	}
	c = Fn3477(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96498
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96499
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u < v {
		goto f
	}
	k = 1
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return k
a:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	j = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96500
	d = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96502
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-6279) {
		e = d
		goto h
	}
	n = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	e = n
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B != l1 {
		g = j
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+244))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		g = j
		goto d
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	g = H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96499
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I < J {
		j = g
		goto g
	}
	k = g
	goto c
}
func Fn5673(m *base.Module) {
	a := m.M
	var j, k, b, l, c, n, h, o, p, q, r, s, t, u, d, v int32
	var w, x, e, y, z, f, g, i, A, B, C, D, E int32
	_ = C
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126906
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn22911(m, 82754352)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126907
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = *(*int32)(unsafe.Add(a, _consts[32]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = h | 1
	Fn5673(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126908
	p = Fn22911(m, 82591704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126909
	d = Fn22911(m, 83235008)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126910
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn16322(m, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126911
	e = Fn22911(m, 82755120)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126912
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn21080(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126914
	if g == 0 {
		goto b
	}
	i = Fn1718(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126916
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if f == 0 {
		goto b
	}
	Fn2266(m, f, i)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = 0
		*(*int32)(unsafe.Add(a, _consts[34])) = c
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn6053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, p, b, q, h, r, d, s, i, t, u, v, w, x, j, y int32
	var k, e, z, l, n, A, B, C, D, o, E, f, F, G, H, I int32
	var J, K, c, L, N int32
	g = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 416547403202561
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 416435734052865
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if h == g {
		goto c
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if d == r {
		c = g
		goto a
	}
	s = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(i+t<<3)+16))
	if uint32(u+-5029) < 4294967294 {
		c = s
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96989
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(i+w<<3)+16))
	if 4294967293 < uint32(x+-5029) {
		k = d
		goto d
	}
	j = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	k = j
d:
	e = Fn6054(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if e == 0 {
		c = v
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(n+A<<3)+16))
	if uint32(B+-5031) < 4294967294 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(n+C<<3)+16))
	if 4294967293 < uint32(D+-5031) {
		f = e
		goto e
	}
	o = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	f = o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96992
	F = Fn6055(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		c = l
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = base.I32_div_s(f-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = l1
	c = 1
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 48
	return c
c:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn6643(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var d, h, b, i, c, j, k, l, e, n, o, p, q, r, s, t int32
	var u, v, w, x, y int32
	var z, f, g float64
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 591069104308226
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137620
	z = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83119808)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137622
	f = float64(0)
	Fn13873(m, c, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137623
	g = base.F64_sub(l2, z)
	e = *(*int32)(unsafe.Add(a, _consts[35]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = e | 1
	Fn6628(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137624
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn13873(m, c, base.F64_sub(g, base.F64_convert_i32_s(o)), float64(0))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137625
	Fn13873(m, c, g, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137626
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn13873(m, c, base.F64_convert_i32_s(r), l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137627
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137628
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137629
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[3]))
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
func Fn6661(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var d, g, b, h, c, i, j, e, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	var y, f float64
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 591116348948482
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l0 == d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137631
	y = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83119808)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137632
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137633
	f = base.F64_sub(l2, y)
	e = *(*int32)(unsafe.Add(a, _consts[35]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = e | 1
	Fn6628(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137634
	l = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn13873(m, c, base.F64_convert_i32_s(l), float64(0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137635
	Fn13873(m, c, f, float64(0))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137636
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn13873(m, c, base.F64_sub(f, base.F64_convert_i32_s(p)), l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137637
	Fn13873(m, c, float64(0), l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137638
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137639
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137640
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+120))
	m.T0[u].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn7065(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, f, d, s, t, c, u, v, w, e, x, i, y int32
	var j, g, h, z, A, B, k, l, n, C, o, D, E, F, G, H int32
	var I, J int32
	_, _ = p, E
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 866226184126467
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	d = Fn22911(m, 82648584)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201685
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3962(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201687
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201688
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201689
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(v < w) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201690
	e = Fn3478(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201693
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	j = y << 3
	g = *(*int32)(unsafe.Add(a, uint32(i+j)+16))
	if uint32(g+-7665) < 168 {
		goto c
	}
	if uint32(g+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(g+-5855) {
		k = e
		l = i
		n = j
		goto f
	}
c:
	h = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	k = h
	l = B
	n = A << 3
f:
	C = *(*int32)(unsafe.Add(a, uint32(l+n)+224))
	o = m.T0[C].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if d == 0 {
		goto b
	}
	E = Fn3482(m, d, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201689
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G < H {
		goto e
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return d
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
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, d, s, i, t, f, j, u, v int32
	var e, k, w, x, g, y, z, A, B, C, h, D, E int32
	var F float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 880253547315203
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l3 == l {
		goto b
	}
	c = Fn3477(m, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204951
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204952
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		h = 0
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204953
	d = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204955
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(i+t<<3)+16))
	if uint32(f+-7665) < 168 {
		goto d
	}
	if uint32(f+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(f+-5855) {
		e = d
		k = i
		goto h
	}
d:
	j = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	e = j
	k = v
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204956
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(k+w<<3)+228))
	g = m.T0[x].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204958
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(g)+40))
	if base.F64_eq(F, float64(2.2250738585072014e-308)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204959
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = Fn7151(m, b, e, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	h = 1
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
a:
	return 0
f:
	h = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 204952
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		goto g
	}
	goto f
	goto f
}
func Fn7377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, f, o, c, p, q, r, g, s, d, t, u, v int32
	var h, w, x, y, i, e, z, A, B int32
	var C, D, E, j float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192029
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	f = Fn7378(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192031
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+228))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192033
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+152))
	h = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192034
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(h)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	if x != y {
		goto c
	}
	j = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192037
	e = Fn22911(m, 83039216)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192038
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
		*(*float64)(unsafe.Add(a, uint32(e)+16)) = j
		*(*float64)(unsafe.Add(a, uint32(e)+8)) = C
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return e
	}
b:
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192035
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if f == i {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192036
	if g == 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(g)+16))
	j = base.F64_mul(base.F64_sub(D, E), float64(0.5))
	goto d
}
func Fn7539(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, f, r, s, g, d, t, u, v, e int32
	var w, x, y, h, j, z, i, A, B, C, k, D, E, F, G, H int32
	var I, J int32
	_, _, _ = l, r, E
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 205559
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = Fn22911(m, 82648584)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205560
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3962(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205562
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	r = Fn3472(m, c, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205564
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn3477(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205565
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205566
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(u < v) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205567
	e = Fn3478(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205570
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if base.B2i32(uint32(h+-5771) < 2064)&base.B2i32(uint32(h+-7641) < 4294965510)&base.B2i32(uint32(h+-7833) < 4294967128) != 0 {
		i = e
		goto f
	}
	j = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	i = j
f:
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+224))
	k = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205572
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if c == 0 {
		goto b
	}
	E = Fn3482(m, c, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205566
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G < H {
		goto e
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return c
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
func Fn7699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, e, o, p, f, q, r, d, s, t, u int32
	var g, v, w int32
	var h, x, y, z, A, B, C, D, E, F, G, H, I, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205245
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205246
	if c == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205247
	x = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.F64_ne(x, float64(2.2250738585072014e-308)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205248
	e = Fn22911(m, 82797704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205249
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	z = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205250
	A = *(*float64)(unsafe.Add(a, uint32(c)+24))
	B = *(*float64)(unsafe.Add(a, uint32(c)+32))
	C = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Fn6731(m, e, y, base.F64_add(h, z), A, B, C)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205254
	H = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	I = Fn6769(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = base.F64_sub(H, I)
	if base.F64_gt(i, float64(0)) == 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205255
	t = Fn6765(m, d, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return g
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205251
	f = Fn22911(m, 82797704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205252
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	E = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205253
	F = *(*float64)(unsafe.Add(a, uint32(c)+24))
	G = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Fn6731(m, f, D, base.F64_add(h, E), F, G, float64(2.2250738585072014e-308))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = f
	goto d
}
func Fn7771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, p, q, c, r, s, g, t, u, h, i int32
	var j, v, w, x, y, e, z, A, B, f, C, D, E, F int32
	_ = x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48623
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l2 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	d = Fn1709(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48626
	p = Fn1709(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d < 0 {
		goto b
	}
	if p < d {
		goto b
	}
	if uint32(d) < 2 {
		goto d
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48628
	r = Fn1702(m, l2, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.B2i32(r&64512 == 55296) == 0 {
		i = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48630
	g = c + 1
	t = Fn1702(m, l2, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t&64512 == 56320 {
		goto g
	}
	h = c
h:
	i = h
f:
	j = i + 1
	if j < d+-1 {
		c = j
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48631
	v = Fn1709(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48632
	x = Fn7772(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48633
	e = Fn22911(m, 83101624)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48634
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13485(m, e, base.F64_convert_i32_s(v), float64(1))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return e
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48635
	f = Fn22911(m, 82571680)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48637
	Fn22925(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = g
	goto h
}
func Fn7938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, d, n, c, o, p, q, r, s, t, u int32
	var v, w, x, y, e, f, z, g, A, B, C, D, E int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 165373
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = Fn25510(m, 82575928)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = Fn22907(m, k, 10)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = (d + 15) & -4
	o = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	t = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	w = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165374
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 165375
	f = base.I32_rem_s(l1, y)
	if f < 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z <= f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165377
	if e != 0 {
		goto d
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
a:
	return 0
d:
	C = Fn12281(m, e, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return C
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
}
func Fn7966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, j, t, c, e, u, f, d, v, w, x, k, y int32
	var l, g, z, n, A, B, C, o, p, D, h, E, F, i, G int32
	var H float64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 426361403473923
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l1 == q {
		goto a
	}
	j = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t < j {
		i = j
		goto c
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	e = Fn3618(m, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99273
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	f = e
	d = 0
f:
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-5681) {
		l = f
		goto g
	}
	k = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	l = k
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99274
	g = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if z <= d {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99275
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l0 == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99276
	A = Fn7910(m, l0, c, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99278
	H = Fn7913(m, l0, c, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if base.F64_eq(base.F64_abs(H), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		goto d
	}
	i = 0
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return i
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
i:
	goto a
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = Fn3618(m, l1, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99273
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		f = h
		d = d + 1
		goto f
	}
	goto i
h:
	o = 1
	p = c + o
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p < D {
		c = p
		goto e
	}
	i = o
	goto c
}
func Fn8002(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, d, u, i, j, v, k, f, l, c, w, x, g int32
	var e, y, z, A, B, n, C, o, p, q, D, E, h, F, G int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 165879
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	d = Fn22911(m, 82854648)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165880
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn7995(m, d, j, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165882
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == k {
		goto b
	}
	l = f
	c = 0
c:
	w = Fn3754(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165884
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	e = Fn3753(m, g, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165886
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if 4294967293 < uint32(B+-5681) {
		o = e
		goto e
	}
	n = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
e:
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165887
	q = Fn8132(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165888
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	Fn7997(m, d, p, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165882
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		l = h
		c = c + 1
		goto c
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
a:
	return 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return d
}
func Fn8288(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, d, z, A, k, e, B, f, g, l, n int32
	var o, C, p, h, D, i, E, F, q, G, H, j, I, J, r, s int32
	var K, c, L, N, O, P, t, Q, R int32
	var S, T int64
	_, _ = u, O
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 96002
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = Fn25510(m, 82575928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = Fn22907(m, x, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	A = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = A - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if k < 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = B
	l = k
d:
	n = 4
	o = g + n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	p = l + -1
	if p != 0 {
		f = f + n
		g = o
		l = p
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 96003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	h = Fn3469(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 96004
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = Fn5530(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 96006
	F = 0
	q = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	if i == F {
		goto b
	}
	G = Fn17628(m, i, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto e
	}
	t = h
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return t
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 96007
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	j = Fn5530(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 96009
	J = 0
	r = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	if j == J {
		goto b
	}
	s = Fn17630(m, j, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 96010
	c = Fn22911(m, 82646704)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 96011
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn3617(m, c, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 96013
	if c == 0 {
		goto b
	}
	O = Fn3413(m, c, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = c
	goto f
}
func Fn8492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, g, q, h, r, s, i, t, c, u, v, w int32
	var d, x, e, y, j, z, f, A, B, C, D, E, F, G int32
	var k int64
	_ = B
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 282754876964868
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l2 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 65835
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	g = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 65836
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn5512(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 65837
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = *(*int32)(unsafe.Add(a, _consts[52]))
	i = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 65838
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 65839
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 65840
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 65842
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 65844
	if e == j {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 65846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	B = Fn1572(m, f, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 65847
	D = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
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
}
func Fn8498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, g, q, h, r, s, i, t, c, u, v, w int32
	var d, x, e, y, j, z, f, A, B, C, D, E, F, G int32
	var k int64
	_ = B
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 289734198820868
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l2 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67460
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	g = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67461
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn5512(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67462
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = *(*int32)(unsafe.Add(a, _consts[56]))
	i = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67463
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67464
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67465
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67467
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67469
	if e == j {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[58]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67471
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	B = Fn1572(m, f, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 67472
	D = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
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
}
func Fn8572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, i, r, e, s, f, t, u, j, g, v, w, x int32
	var y, h, c, z, A, B, C, k, d, l, D, E, F, G, H, n int32
	var I, J int32
	_, _ = v, E
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184298
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if l0 == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184299
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	i = Fn2171(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i == -1 {
		n = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184300
	e = Fn1709(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184301
	f = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184302
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1571(m, f, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	g = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184303
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	v = Fn1847(m, f, l0, j, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184304
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184305
	x = Fn1709(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x + g
	if e <= h {
		d = h
		goto b
	}
	c = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184306
	z = Fn1702(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 10 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184307
	B = Fn1702(m, l0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 13 {
		d = c
		goto b
	}
	k = c + 1
	if k < e {
		c = k
		goto f
	}
	d = e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184308
	l = Fn2170(m, l0, l1, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != -1 {
		j = d
		g = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184309
	E = Fn1847(m, f, l0, d, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184310
	G = Fn1573(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return n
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
}
func Fn8632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, d, t, c, e, u, v, f, w, g int32
	var x, y, h, i, z, A, B, C, D, E, j, F, G, H, I int32
	var k, l int64
	_, _ = n, y
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 359222474702852
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83639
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
c:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if base.B2i32(uint32(s+-1429) < 50) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83640
	e = Fn5530(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83641
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83642
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	f = Fn15668(m, l3, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83643
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn12457(m, e, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83644
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	z = Fn5794(m, l2, g, h, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	j = b + 16
	l = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83645
	F = Fn8460(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
d:
	d = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83639
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	c = d
	goto e
a:
	return 0
}
func Fn8751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, f, g, h, c, s, t, u, d int32
	var v, w, x, e, y, i, z, A, B, C, D, E, j, F, G int32
	_, _ = w, A
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83667
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83668
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = Fn20800(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83669
	q = Fn20800(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q + -2
	switch f {
	case 0:
		goto c
	case 1:
		g = 89351088
		goto d
	default:
	}
	g = 89351092
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83670
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83672
	u = *(*int32)(unsafe.Add(a, _consts[62]))
	d = Fn1572(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83674
	w = Fn1626(m, d, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83675
	e = Fn1572(m, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83677
	if e == i {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[63]))
	A = Fn1572(m, e, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83678
	C = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = C
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return j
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
	E = *(*int32)(unsafe.Add(a, _consts[64]))
	j = E
	goto e
a:
	return 0
}
func Fn8778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, f, g, h, c, s, t, u, d int32
	var v, w, x, e, y, i, z, A, B, C, D, E, j, F, G int32
	_, _ = w, A
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83702
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83703
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = Fn20800(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83704
	q = Fn20800(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q + -2
	switch f {
	case 0:
		goto c
	case 1:
		g = 89351088
		goto d
	default:
	}
	g = 89351092
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83705
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83706
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83707
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	d = Fn1572(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83708
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83709
	w = Fn1626(m, d, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83710
	e = Fn1572(m, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83712
	if e == i {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[63]))
	A = Fn1572(m, e, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83713
	C = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = C
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return j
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
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	j = E
	goto e
a:
	return 0
}
func Fn9634(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, f, r, s, t, u, v, w, g, x, y, c, z int32
	var h, d, A, i, e, B int32
	var C, j, D, k, E, l, n float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	if f == r {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[68]))
	if f == s {
		goto d
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = *(*int32)(unsafe.Add(a, _consts[69]))
	if f != u {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103986
	v = Fn12180(m, float64(2))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return e
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103992
	d = Fn22911(m, 83045880)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103994
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto f
	}
	l = float64(1)
g:
	n = float64(7)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = n
	e = d
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103989
	c = Fn22911(m, 83045880)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		k = float64(1)
		goto h
	}
	D = *(*float64)(unsafe.Add(a, uint32(h)+8))
	k = D
h:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = float64(3)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(1)
	e = c
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103988
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto i
	}
	j = float64(1)
j:
	x = Fn12180(m, j)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto b
	}
a:
	return 0
i:
	C = *(*float64)(unsafe.Add(a, uint32(g)+8))
	j = C
	goto j
f:
	E = *(*float64)(unsafe.Add(a, uint32(i)+8))
	l = E
	goto g
}
func Fn9667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, b, l, i, d, n, o, p, q, e, r, j, c, s, t int32
	var u, v, w, x, y, z, A, B, f, C, D, g, E, F, G, H int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109532
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	i = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = Fn17681(m, l0, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109535
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	e = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109536
	j = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	c = Fn17681(m, l0, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 6894 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109538
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+100))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
d:
	if f != 0 {
		g = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109539
	C = Fn12394(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109540
	E = Fn9666(m, e, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return E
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109538
	goto b
}
func Fn10065(m *base.Module) {
	a := m.M
	var r, s, b, t, u, v, c, w, x, y, z, j, e, A, f, g int32
	var k, l, n, B, o, C, D, E, F, p, d, G, H, I, h, J int32
	var i, K, q, L, N, O, P, Q, R, S int32
	_, _ = r, N
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 70586
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = Fn25510(m, 82575928)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = Fn22907(m, u, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = z - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if j < 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (c + 15) & -4
	g = A
	k = j
d:
	l = 4
	n = g + l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	o = k + -1
	if o != 0 {
		f = f + l
		g = n
		k = o
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 70587
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	C = Fn3469(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 70588
	E = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if E&1 != 0 {
		goto e
	}
	Fn8505(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 70589
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	d = Fn22911(m, 82569200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 70590
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn1584(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 70591
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	h = Fn1572(m, d, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 70593
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 70595
	if i == q {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[78]))
	N = Fn1572(m, i, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 70596
	P = Fn1573(m, d)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		*(*int32)(unsafe.Add(a, _consts[79])) = P
		R = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 48
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, t, u, d, v, g, i, w, x, y, z int32
	var A, B, C, e, j, D, E, F, G int32
	var k, c, h, l, n, o, H, I float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 745597732651011
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == p {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+152))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173599
	i = Fn22911(m, 83101624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173600
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	k = float64(0)
	Fn13485(m, i, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173602
	j = Fn22911(m, 83101624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173604
	if e == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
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
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	o = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173605
	H = *(*float64)(unsafe.Add(a, uint32(e)+16))
	I = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn13485(m, j, o, base.F64_add(I, H))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return j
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173601
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+152))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto f
d:
	o = n
	goto g
c:
	if base.F64_ge(c, h) != 0 {
		goto h
	}
	l = h
i:
	n = l
	goto d
h:
	l = c
	goto i
}
func Fn10089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, t, u, d, v, g, i, w, x, y, z int32
	var A, B, C, e, j, D, E, F, G int32
	var k, c, h, l, n, o, H, I float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 746233387810819
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == p {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+152))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173747
	i = Fn22911(m, 83101624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173748
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	k = float64(0)
	Fn13485(m, i, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173750
	j = Fn22911(m, 83101624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173751
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173752
	if e == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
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
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	o = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173753
	H = *(*float64)(unsafe.Add(a, uint32(e)+16))
	I = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn13485(m, j, o, base.F64_add(I, H))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return j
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173749
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+152))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto f
d:
	o = n
	goto g
c:
	if base.F64_ge(c, h) != 0 {
		goto h
	}
	l = h
i:
	n = l
	goto d
h:
	l = c
	goto i
}
func Fn10097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, t, u, d, v, g, i, w, x, y, z int32
	var A, B, C, e, j, D, E, F, G int32
	var k, c, h, l, n, o, H, I float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 745262725201923
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == p {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+152))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173521
	i = Fn22911(m, 83101624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173522
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	k = float64(0)
	Fn13485(m, i, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173524
	j = Fn22911(m, 83101624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173525
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173526
	if e == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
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
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	o = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173527
	H = *(*float64)(unsafe.Add(a, uint32(e)+16))
	I = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn13485(m, j, o, base.F64_add(I, H))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return j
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173523
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+152))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto f
d:
	o = n
	goto g
c:
	if base.F64_ge(c, h) != 0 {
		goto h
	}
	l = h
i:
	n = l
	goto d
h:
	l = c
	goto i
}
func Fn10537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, h, e, o, c, p, q, r, f, s, g, t, i, u int32
	var d, v, w, x, y, z, A, j, B, C, D, E, k, F int32
	_, _, _ = w, z, C
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 44246753083395
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l2 == l {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e == 0 {
		k = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10303
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10304
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10305
	r = *(*int32)(unsafe.Add(a, _consts[80]))
	f = Fn1572(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10309
	if g == i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[81]))
	d = Fn1572(m, g, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10310
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10311
	w = Fn1626(m, d, o+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10312
	y = *(*int32)(unsafe.Add(a, _consts[82]))
	z = Fn1572(m, d, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10313
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10315
	if l1 == 0 {
		goto b
	}
	C = Fn3413(m, l1, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = E
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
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
}
func Fn10644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, c, p, q, r, s, t, u, e, v int32
	var w, x, y, d, z, A, B, C, D, E, f, g, F, G, H, I int32
	var J, K, h, L, N int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45579
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l2 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45580
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+224))
	c = m.T0[o].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45581
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45582
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+108))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		h = l1
		goto d
	}
	e = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45583
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		f = v
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1) < 2 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45586
	if e == 0 {
		goto b
	}
	g = Fn18008(m, e, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45582
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		e = g
		goto e
	}
	h = g
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return h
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
}
func Fn11341(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, e, t, u, c, v, j, k, d, f, g, h, w int32
	var x, l, y, z, A, B, C, D, n, o, i, E, F, G, H, I int32
	var p int64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 545173083783172
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if l0 == q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126934
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = Fn25510(m, 82509392)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e < 1 {
		goto d
	}
	j = 15
	k = -4
	d = 0
	f = (c + j) & k
	g = (l0 + j) & k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126935
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = Fn22911(m, 82509392)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126936
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x <= d {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126937
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn413(m, h, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126938
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= d {
		goto b
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	n = 4
	o = d + 1
	if e != o {
		d = o
		f = f + n
		g = g + n
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 126939
	i = Fn22911(m, 82510672)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126940
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn428(m, i, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return i
b:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
}
func Fn11351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, d, q, e, r, c, s, t, u, f, v, g int32
	var w, i, x, y, j, z, A, B, h, C, D, E, F, k, G, H int32
	_ = x
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 549867483037699
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l2 == l {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[83]))
	d = Fn390(m, l2, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128027
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn21101(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128028
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128029
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128030
	u = *(*int32)(unsafe.Add(a, _consts[84]))
	f = Fn1572(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128034
	if g == i {
		goto b
	}
	x = Fn1586(m, g, 34)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128035
	j = Fn1573(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128036
	A = Fn10691(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = A
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return k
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128037
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	h = Fn22911(m, 82973392)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128038
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	E = Fn10689(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = E
	goto d
}
func Fn11382(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, e, o, g, p, d, q, r, s, f, t int32
	var u, v, h, w, x, y, z, A, B, C, D, E int32
	var i, F int64
	_, _ = j, u
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 699018812325892
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	c = Fn22911(m, 83021064)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162754
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l0 == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if -1 < F {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162755
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	e = Fn22911(m, 82573472)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162756
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	g = Fn1583(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162757
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162758
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162759
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	f = Fn1572(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162761
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	u = Fn1572(m, f, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 162762
	h = Fn1573(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162763
	Fn1605(m, e, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 162764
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
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return c
}
func Fn12030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, t, b, u, c, h, d, v, e, i, j, w, k, x, l, y int32
	var n, z, o, p, q, A, f, B, C, D, E int32
	var r, s int64
	g = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 568868418355206
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132451
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = Fn12457(m, h, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132452
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 132453
	i = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132454
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = Fn17976(m, l1, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132455
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	k = Fn17999(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = Fn18016(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132458
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	z = 0
	o = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if d == z {
		goto b
	}
	p = 0
	q = Fn12502(m, d, j, l, n, k, o, p, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = b + 28
	s = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132459
	B = Fn13745(m, q, float64(5), float64(2))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 48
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
func Fn12061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, e, c, s, t, u, d, v, w, x, y int32
	var h, z, i, A, B, C, f, D, E, F, G int32
	var H, I, j, J, k, g, l float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 132318
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	H = Fn12031(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132319
	I = Fn12032(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132321
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132323
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		g = float64(0)
		goto c
	}
	j = float64(0)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132324
	d = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-6341) {
		i = d
		goto e
	}
	h = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
e:
	J = Fn12033(m, i, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132323
	k = base.F64_add(j, J)
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		j = k
		goto d
	}
	g = k
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 132328
	f = Fn22911(m, 83101624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132329
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if base.F64_eq(g, float64(0)) != 0 {
		goto f
	}
	l = g
g:
	Fn13485(m, f, base.F64_add(H, I), l)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return f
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
f:
	l = float64(15)
	goto g
}
func Fn12151(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var o, p, b, q, d, r, g, h, s, i, f, c, t, u, v, e int32
	var w, x, y, z, j, A, k, l, B, C, D, E, n, F, G int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if base.F64_ne(l1, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(l2, float64(0)) != 0 {
		n = l0
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 92687
	d = Fn22911(m, 83044768)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92688
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn12146(m, d, h, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92690
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == i {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92691
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92692
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(u < v) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92693
	e = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-6267) < 2 {
		k = e
		goto g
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
g:
	l = Fn13561(m, k, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92697
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn12148(m, d, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92692
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D < E {
		goto f
	}
e:
	n = d
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return n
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
func Fn12553(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, i, j, o, c, p, q, r, d, s, e, t, u int32
	var f, v, g, w, x, h, y, z, A, B, C, D, E int32
	var F, G float64
	_, _ = k, z
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 663765720760323
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	F = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	j = Fn1583(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154546
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154547
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154548
	r = *(*int32)(unsafe.Add(a, _consts[87]))
	d = Fn1572(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1982(m, d, F)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154552
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	f = Fn1572(m, e, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1982(m, f, G)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[89]))
	h = Fn1572(m, g, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154558
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	z = Fn1572(m, h, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 154559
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
func Fn12662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, e, f, o, p, q, r, g, h, i, c, s, t int32
	var u, d, v, j, w, x, y, z, A, B, C, D, E, F, G int32
	var H float64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == k {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191694
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+212))
	m.T0[q].(func(*base.Module, int32, int32))(m, l1, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191697
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	d = m.T0[u].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, c, i, h, H, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191699
	if d == j {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+148))
	m.T0[y].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191701
	if l1 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+216))
	m.T0[D].(func(*base.Module, int32))(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 48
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
func Fn12755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, d, c, q, r, s, g, t, h, u int32
	var v, e, w, i, x, y, z, f, A, B, C, D int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185034
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if n&1 != 0 {
		goto c
	}
	Fn12756(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185036
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == p {
		goto b
	}
	c = Fn15345(m, d, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185037
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185038
	r = Fn15346(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185039
	g = Fn15347(m, c, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185040
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn14033(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185041
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185042
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	Fn12939(m, l4, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185043
	e = Fn15347(m, c, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185045
	if e == i {
		goto b
	}
	x = Fn1709(m, e)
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
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185046
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 82587408)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185047
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1610(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185048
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
func Fn12761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, d, c, q, r, s, g, t, h, u int32
	var v, e, w, i, x, y, z, f, A, B, C, D int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185009
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if n&1 != 0 {
		goto c
	}
	Fn12762(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185011
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == p {
		goto b
	}
	c = Fn15345(m, d, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185012
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185013
	r = Fn15346(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185014
	g = Fn15347(m, c, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185015
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn14045(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185016
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185017
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	Fn12939(m, l4, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185018
	e = Fn15347(m, c, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185020
	if e == i {
		goto b
	}
	x = Fn1709(m, e)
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
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185021
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 82587408)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185022
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1610(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185023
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
func Fn12830(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, o, b, p, c, i, q, d, j, r, s, t, u, e, v, w int32
	var x, f, y, g, h, z, A, B, C int32
	var k, l float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 408399850242051
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == n {
		goto a
	}
	i = Fn12854(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95089
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if 5 < uint32(j+-1) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95090
	r = *(*int32)(unsafe.Add(a, _consts[94]))
	s = Fn1706(m, r, 0, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95091
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95092
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	f = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, i, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95093
	if f == 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(k, float64(0)) != 0 {
		l = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95095
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto a
	}
	h = Fn12854(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95097
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	l = base.F64_mul(base.F64_convert_i32_s(A), float64(4))
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
	return float64(0)
c:
	u = *(*int32)(unsafe.Add(a, _consts[94]))
	e = u
	goto d
}
func Fn13293(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, b, o, e, i, d, p, q, f, r, s, t, u, j, v int32
	var g, w, k, x, c, y, z, A, B, C, l, D, E int32
	_ = t
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 458423334338562
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106736
	i = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106738
	f = Fn1572(m, d, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[95]))
	t = Fn1572(m, f, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106741
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106742
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	g = Fn13297(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		l = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106744
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[96]))
	c = Fn13209(m, b, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106745
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106746
	z = *(*int32)(unsafe.Add(a, _consts[97]))
	A = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn13211(m, c, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106747
	Fn13296(m, c, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = c
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
}
func Fn13445(m *base.Module) {
	a := m.M
	var l, n, b, o, c, p, d, q, e, r, f, s, g, t, h, u int32
	var i, v, j, w, x, k, y, z int32
	_, _ = l, x
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32022
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = Fn22911(m, 83101016)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 100
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32024
	d = Fn22911(m, 83101016)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 200
	*(*int32)(unsafe.Add(a, _consts[100])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32026
	e = Fn22911(m, 83101016)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 300
	*(*int32)(unsafe.Add(a, _consts[101])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32028
	f = Fn22911(m, 83101016)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 400
	*(*int32)(unsafe.Add(a, _consts[102])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32030
	g = Fn22911(m, 83101016)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 500
	*(*int32)(unsafe.Add(a, _consts[103])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32032
	h = Fn22911(m, 83101016)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 600
	*(*int32)(unsafe.Add(a, _consts[104])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32034
	i = Fn22911(m, 83101016)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 700
	*(*int32)(unsafe.Add(a, _consts[105])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32036
	j = Fn22911(m, 83101016)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 800
	x = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32038
	k = Fn22911(m, 83101016)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[107])) = k
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = 900
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13875(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, p, q, r, f, c, s, t, u int32
	var e, v, w, x, y, h, z, g, A, B, C, D, E int32
	var F, G float64
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 92372
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	d = Fn22911(m, 83119808)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92373
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 92345
	Fn13869(m, d, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92375
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == q {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92376
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92377
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92378
	e = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-4655) {
		g = e
		goto e
	}
	h = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	g = h
e:
	F = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92381
	G = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn13873(m, d, base.F64_add(l1, F), base.F64_add(l2, G))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92377
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		goto d
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 48
	return d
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
func Fn14264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, i, b, j, k, l, n, d, o, p, q, c, r, s, t, u int32
	var v, w, x, y, z, e, A, B, C, D, g, E, h, F, G, H int32
	var I, J, K, L, N int32
	_ = l
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105674
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto b
	}
	l = Fn3413(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105676
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	c = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105677
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105678
	s = *(*int32)(unsafe.Add(a, _consts[3]))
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105679
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	e = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if 4294967293 < uint32(D+-5019) {
		h = e
		goto f
	}
	g = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
f:
	Fn14264(m, h, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105678
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto e
	}
	goto c
a:
	return
}
func Fn14284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, f, j, c, k, l, n, o, d, p, e, q, r int32
	var s, t, u, v, w int32
	var x, y, z, A, B, C float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 101328
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	f = *(*int32)(unsafe.Add(a, _consts[108]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = f | 1
	Fn14275(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101329
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101330
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101331
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	x = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101332
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101333
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101334
	e = Fn22911(m, 83119296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101335
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101336
	z = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	C = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(B, C)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(z, A)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101338
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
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
func Fn14581(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, g, h, o, i, p, q, d, r, s, e, t, u int32
	var v, f, w, j, x, c, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _ = k, u, z, B, D
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 202043851538435
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn1583(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47043
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47045
	e = Fn1572(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47046
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47047
	u = Fn1586(m, e, 40)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47048
	f = Fn1572(m, e, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47050
	if f == j {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[109]))
	c = Fn1572(m, f, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47051
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47052
	z = Fn1626(m, c, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47053
	B = Fn1586(m, c, 58)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47054
	D = Fn1626(m, c, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47055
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
func Fn14621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, h, r, c, s, i, d, t, j, u, v int32
	var w, x, y, f, k, z, A, B, e, C, D, E, F, G, H, g int32
	var I, J, K, L, N int32
	_ = p
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42077
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = Fn4163(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42078
	h = Fn14611(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42079
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 83155672)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42080
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = Fn4163(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42081
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = 0
	if d == j {
		f = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-1517) < 2 {
		f = d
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
	k = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42082
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	e = Fn4163(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42083
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		g = l
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-1) < 2 {
		g = e
		goto c
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
c:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn14648(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, f, r, d, s, t, u, e, c, v, g, w, x int32
	var h, y, i, z, j, k, l, A, B, C, D, E, F, G int32
	var n int64
	_, _ = o, B
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 421989126766596
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	f = *(*int32)(unsafe.Add(a, _consts[110]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = f | 1
	Fn14660(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98253
	d = Fn22911(m, 82673568)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98254
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn4057(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98256
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == u {
		goto b
	}
	c = Fn5061(m, e, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98257
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98258
	w = Fn5018(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98259
	h = Fn5012(m, c, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98260
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn5012(m, c, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i != 0 {
		goto f
	}
	j = 98261
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if i != 0 {
		goto h
	}
	k = 2
i:
	l = Fn5012(m, c, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98264
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if d == 0 {
		goto b
	}
	B = Fn4068(m, d, h, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 98258
	D = Fn5018(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return d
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
	j = 98262
	goto g
h:
	k = 3
	goto i
}
func Fn14756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, n, b, o, p, q, r, s, t, e, u, c, v, w, x, f int32
	var d, y, k, z, A, B, C, D, g, l, E, h, F, G, i, H int32
	var I int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 123584
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = Fn14802(m, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		i = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123585
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123586
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	e = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123588
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123589
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123590
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w < x {
		goto e
	}
	i = 2147483647
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return i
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
e:
	f = 2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123591
	d = Fn3478(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = 0
	if d == k {
		g = k
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if 4294967293 < uint32(B+-6041) {
		g = d
		goto d
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
d:
	l = Fn14740(m, l0, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if f < l {
		goto g
	}
	h = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123590
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F < G {
		f = h
		goto f
	}
	i = h
	goto c
g:
	h = f
	goto h
}
func Fn14821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, q, b, r, s, t, u, v, w, c, x, y, z, A, B, d int32
	var f, g, C, h, i, D, j, l, E, n, k, o, F, p, G, H int32
	e = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 135860
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l1 == e {
		c = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-6217) {
		c = l1
		goto c
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135861
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l2 == 0 {
		d = e
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-6217) {
		d = l2
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135863
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn14812(m, f, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135865
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn14812(m, h, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == i {
		goto e
	}
	p = base.B2i32(i < g) - base.B2i32(g < i)
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return p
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135867
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	l = Fn14813(m, j, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135869
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == n {
		goto b
	}
	o = Fn14813(m, k, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = base.B2i32(o < l) - base.B2i32(l < o)
	goto f
}
func Fn14880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var x, y, c, z, e, A, B, C, D, h, E, i, f, F, G, H int32
	var a, p, d, q, r, s, j, k, l, t, u, I, v, J, K, L int32
	var w, n, N, o, O, P, g, Q, R int32
	_ = O
	x = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 3
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 162033
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c + 4
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = z
	e = Fn14878(m, l1)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162035
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	if e == 0 {
		goto b
	}
	B = Fn3474(m, e)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		g = x
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162036
	D = *(*int32)(unsafe.Add(b, _consts[112]))
	h = Fn2194(m, D, e)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162038
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	if i == 0 {
		goto b
	}
	f = Fn3383(m, i, h)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162039
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f
	if f == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, _consts[3]))
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	a = *(*int32)(unsafe.Add(b, uint32(G+H<<3)+16))
	p = -28
	d = -2
	q = -4
	r = -42
	s = -12
	j = -14
	k = -22
	l = -10
	t = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(p))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(q)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(r))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(s)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(j)))&(base.B2i32(uint32(a+-6901) < uint32(k))&base.B2i32(uint32(a+-6915) < uint32(l)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(p)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(l)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(t)))&(base.B2i32(uint32(a+-7377) < uint32(s))&base.B2i32(uint32(a+-7391) < uint32(q)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(l)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(k)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(r)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(k)))&(base.B2i32(uint32(a+-7797) < uint32(t))&base.B2i32(uint32(a+-7813) < uint32(j)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(j)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		g = f
		goto c
	}
	u = Fn25607(m)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if u != 0 {
		g = u
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162040
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	v = Fn12484(m, e)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = v
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 162041
	K = int32(*(*uint8)(unsafe.Add(b, _consts[113])))
	if K&1 != 0 {
		goto e
	}
	Fn18259(m)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162042
	w = *(*int32)(unsafe.Add(b, _consts[114]))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = w
	n = Fn14877(m, l0, v, w)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162044
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = o
	if o == 0 {
		goto b
	}
	O = Fn3462(m, o, h, n)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = n
c:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, _consts[0])) = Q
	m.G0 = c + 32
	return g
a:
	return 0
b:
	Fn22909(m)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn14881(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var x, y, c, z, g, A, B, h, e, C, D, E, F, G, p, H int32
	var I, i, q, J, K, j, f, L, r, N, O, a, s, d, t, u int32
	var v, k, l, n, w, P, Q, o, R, S int32
	_ = J
	x = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = 695982270447619
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c + 4
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = z
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = g
	if g == x {
		goto b
	}
	A = Fn3917(m, g, l1)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162047
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	e = Fn14882(m, l0, l1)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162048
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162049
	D = Fn12493(m, e)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162050
	F = int32(*(*uint8)(unsafe.Add(b, _consts[113])))
	if F&1 != 0 {
		goto f
	}
	Fn18259(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162051
	p = *(*int32)(unsafe.Add(b, _consts[115]))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = p
	H = Fn14877(m, l0, e, p)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
e:
	q = 0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162053
	if h == q {
		goto b
	}
	J = Fn3462(m, h, l1, i)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162055
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = j
	if j == 0 {
		goto b
	}
	f = Fn3383(m, j, l1)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 162056
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
	r = 0
	if f == r {
		o = r
		goto c
	}
	N = *(*int32)(unsafe.Add(b, _consts[3]))
	O = *(*int32)(unsafe.Add(b, uint32(f)))
	a = *(*int32)(unsafe.Add(b, uint32(N+O<<3)+16))
	s = -28
	d = -2
	t = -4
	u = -42
	v = -12
	k = -14
	l = -22
	n = -10
	w = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(s))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(t)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(u))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(v)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(k)))&(base.B2i32(uint32(a+-6901) < uint32(l))&base.B2i32(uint32(a+-6915) < uint32(n)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(s)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(n)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(w)))&(base.B2i32(uint32(a+-7377) < uint32(v))&base.B2i32(uint32(a+-7391) < uint32(t)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(n)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(l)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(u)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(l)))&(base.B2i32(uint32(a+-7797) < uint32(w))&base.B2i32(uint32(a+-7813) < uint32(k)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(k)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		o = f
		goto c
	}
	P = Fn25607(m)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = P
c:
	R = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, _consts[0])) = R
	m.G0 = c + 32
	return o
b:
	Fn22909(m)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14925(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var k, l, b, n, c, o, f, p, g, q, h, d, r, s, t, u int32
	var e, v, j, w, x, y, i, z, A, B int32
	var C, D, E float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 155063
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155065
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	C = Fn14755(m, f, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155067
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	D = Fn14774(m, g, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155068
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_sub(C, D)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155070
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	d = Fn14879(m, h, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155072
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+164))
	e = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155074
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+100))
	i = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, e, j, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155075
	if i == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	E = *(*float64)(unsafe.Add(a, uint32(i)+16))
	m.G0 = b + 32
	return E
a:
	return float64(0)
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
func Fn15039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, d, p, q, r, e, s, t, u, v, w int32
	var x, h, f, y, z, A, g, B, j, C, D, E, F, G, i, H int32
	var I, J, K, L, N int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 54324
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 83172304)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54326
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	e = m.T0[r].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54327
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		h = k
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-3955) {
		h = e
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54329
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	g = m.T0[A].(func(*base.Module, int32, int32) int32)(m, f, l1+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54331
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	j = 0
	if g == j {
		i = j
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-3955) {
		i = g
		goto d
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = F
d:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return c
a:
	return 0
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
}
func Fn15059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, o, g, p, q, h, i, r, s, t, u int32
	var c, v, w, x, d, y, z, A, B, e, C, D, E int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49993
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49994
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	f = Fn2171(m, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49995
	o = *(*int32)(unsafe.Add(a, _consts[116]))
	g = Fn2170(m, l1, o, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49996
	q = *(*int32)(unsafe.Add(a, _consts[116]))
	h = g + 1
	i = Fn2170(m, l1, q, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50000
	s = Fn1706(m, l1, h, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49997
	e = Fn22911(m, 82573472)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49998
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49999
	Fn22925(m, e)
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
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50004
	d = Fn22911(m, 82573472)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50006
	Fn22925(m, d)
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50001
	c = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50002
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50003
	Fn22925(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, n, b, o, d, p, q, r, c, s, t, u, v, w, x, y int32
	var z, A, e, B, h, C, i, D, f, E, F, G, j, k, l, H int32
	var I, J, K, L, N, O, P, Q int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111918257799170
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+224))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26059
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26060
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26061
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26064
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	i = C << 3
	D = *(*int32)(unsafe.Add(a, uint32(h+i)+16))
	if 4294967283 < uint32(D+-2231) {
		j = e
		k = h
		l = i
		goto e
	}
	f = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	j = f
	k = G
	l = F << 3
e:
	H = *(*int32)(unsafe.Add(a, uint32(k+l)+104))
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, j, l1, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26060
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+108))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn15685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, h, q, d, c, r, i, j, e, s, k, t, u int32
	var v, w, x, l, y, z, A, B, C, D int32
	var f, g int64
	_ = n
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 428234009214982
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	h = Fn15722(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99707
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	c = Fn22911(m, 82955248)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99708
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(s)
	g = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	k = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99709
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	w = Fn13790(m, l1, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99711
	if d != 0 {
		goto b
	}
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
b:
	Fn3599(m, d, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 48
	return
}
func Fn15715(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, i, j, k, l, n, o, p, c, q, g, d, r, s int32
	var t, e, u, v, w, x, y, z, A, B, C, D, E int32
	_ = v
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 681542590398468
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158685
	Fn21047(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158686
	Fn21047(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158687
	Fn21047(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158688
	n = Fn21045(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158689
	Fn21047(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 158690
	c = Fn22911(m, 83205264)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158691
	g = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158693
	t = *(*int32)(unsafe.Add(a, _consts[118]))
	e = Fn1572(m, d, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	v = Fn1586(m, e, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 158696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = Fn1573(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return c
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
func Fn15717(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, d, y, z, A, B, C, D, E int32
	_ = t
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 681426626281474
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158658
	Fn21047(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158659
	Fn21047(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158660
	Fn21047(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158661
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158662
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158663
	n = Fn21045(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158667
	p = Fn21045(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 41 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158669
	r = Fn21045(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn1586(m, c, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158670
	Fn21047(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158663
	w = Fn21045(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158664
	d = Fn22911(m, 83205520)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158665
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	z = *(*int32)(unsafe.Add(a, _consts[119]))
	Fn1605(m, d, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158666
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
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158671
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21047(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return
}
func Fn15857(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var l, w, b, x, i, d, y, z, A, e, B, C, D, E, n, F int32
	var o, f, G, H, I, j, J, K, L, N int32
	var p, q, g, c, h, r, s, k, O, t, u, v float64
	l = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 782371242639362
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == l {
		goto b
	}
	d = Fn3477(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182161
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182162
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z < A {
		goto e
	}
	p = float64(0)
	u = p
	v = p
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182168
	j = Fn22911(m, 83101624)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182169
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn13485(m, j, v, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return j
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
	q = float64(0)
	g = q
	c = q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182163
	e = Fn3478(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 6692 {
		o = e
		goto h
	}
	n = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
h:
	f = Fn15854(m, o, l1, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182167
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(f)+8))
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
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	k = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182162
	O = *(*float64)(unsafe.Add(a, uint32(f)+16))
	t = base.F64_add(g, O)
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H < I {
		g = t
		c = k
		goto g
	}
	u = t
	v = k
	goto f
d:
	k = s
	goto i
c:
	if base.F64_ge(c, h) != 0 {
		goto j
	}
	r = h
k:
	s = r
	goto d
j:
	r = c
	goto k
}
func Fn16041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, h, b, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var v, d, w, x, y, z, g, A, e, B, C, D, E, F, G, H int32
	var I, J, K int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 122031
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122032
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+224))
	c = m.T0[l].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 122033
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122034
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+108))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122035
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122037
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-4977) < 2 {
		e = d
		goto e
	}
	g = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	e = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122038
	B = Fn5576(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 122039
	Fn16040(m, l0, l1, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 122034
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+108))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto d
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn16436(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, s, b, t, c, d, e, u, f, l, n, v, o, g, w, h int32
	var p, q, r, x, y, i, z, A, j, B, C, D, E, F, G, H int32
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 630423889641475
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	c = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if c == k {
		goto b
	}
	e = Fn16831(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146783
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146785
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto b
	}
	n = Fn18001(m, e, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146787
	if d == o {
		goto b
	}
	g = Fn17680(m, d, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146788
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	p = 0
	if g == p {
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146789
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	x = Fn18009(m, g, r, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146790
	z = Fn25510(m, 83283184)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = Fn22907(m, z, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(j-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32((j+15)&-4))) = i
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return j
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
}
func Fn16615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, g, l, d, n, o, p, q, r, s, c, e, t int32
	var u, v, h, f, w, x, y, z int32
	_, _ = t, x
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 57831
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	g = Fn16601(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57832
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn4162(m, g, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57833
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		c = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-4941) {
		c = d
		goto b
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57835
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	t = Fn3625(m, e, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57836
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57840
	Fn16603(m, l0, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57842
	h = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		goto d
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
a:
	return
d:
	x = Fn3462(m, f, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
}
func Fn16823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, k, b, l, n, o, p, q, r, c, s, g, t, u, h, v int32
	var w, i, x, e, d, y, z, A, B, C, D, E int32
	var j int64
	_ = z
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 269809845534724
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l1 == f {
		c = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 1436 {
		c = l1
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62821
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62822
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[122]))
	g = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62823
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	u = *(*int32)(unsafe.Add(a, _consts[123]))
	h = Fn15667(m, l3, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	w = *(*int32)(unsafe.Add(a, _consts[124]))
	i = Fn15667(m, l3, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62825
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62826
	e = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	d = Fn22911(m, 83244512)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62828
	if e == 0 {
		goto b
	}
	z = Fn3413(m, e, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 62829
	B = Fn8460(m)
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
func Fn16971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, r, s, t, u, v int32
	var w, d, x, y, z, A, e, B, f, C, D, g, E, F, G, H int32
	var I, J float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156197
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156199
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+180))
	I = m.T0[o].(func(*base.Module, int32) float64)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156200
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+200))
	J = m.T0[s].(func(*base.Module, int32) float64)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = J
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156201
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156202
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+192))
	d = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156203
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156204
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if e != 0 {
		goto c
	}
	f = 156206
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto e
	}
	g = 148
f:
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3+g)))
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, l0, d, l2)
	a = m.M
	F = m.ExcPending
	if F == 0 {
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
	f = 156205
	goto d
e:
	g = 152
	goto f
}
func Fn16989(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, b, l, g, d, n, o, p, q, r, c, s, t, u, v int32
	var w, x, y, z, A, e, B, i, C, D, E, F, G, f, H, I int32
	var J, K, L, j, N, O int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 583638810886146
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == h {
		goto b
	}
	d = Fn16992(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135891
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+224))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135892
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135893
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		j = o
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135894
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135895
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	i = 0
	if e == i {
		f = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135893
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+108))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto e
	}
	j = f
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return j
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
func Fn17334(m *base.Module, l0 int32) float64 {
	a := m.M
	var o, p, b, q, g, h, r, c, s, t, d, u, e, v, w, x int32
	var i, y, j, z, f, A, B, C, k, D, l, E, F int32
	var G, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 585674625384451
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == o {
		goto a
	}
	h = Fn4303(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136365
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto a
	}
	c = Fn4323(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136366
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136367
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < t {
		goto e
	}
	n = float64(0)
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return n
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
b:
	return float64(0)
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136373
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if C&-2 == 750 {
		l = f
		goto g
	}
	k = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	l = k
g:
	G = *(*float64)(unsafe.Add(a, uint32(l)+8))
	n = G
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136368
	d = Fn4319(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136369
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136371
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-2153) < 2 {
		j = e
		goto h
	}
	i = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	j = i
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if z == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn17385(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, h, d, t, i, u, j, e, v, f, w, x, k int32
	var g, l, y, z, A, c, B, n, C, D, E, o, F, G, p, H int32
	var I int32
	var J float64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 643553604665347
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	d = Fn17267(m, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149840
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	J = Fn17266(m, l0, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149842
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == j {
		goto b
	}
	e = Fn15501(m, d, J)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149843
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	if w != x {
		p = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149845
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	l = Fn17030(m, g, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149846
	z = Fn25510(m, 83196568)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = Fn22907(m, z, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(n)
	o = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149847
	F = Fn15556(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = F
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return p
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
func Fn17394(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, l, b, n, e, f, o, p, g, c, q, r, s, t, k, u int32
	var v, w, x, y, z, A, B, h, C, i, D, E, F, d, G, H int32
	j = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 643862842310658
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == j {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149912
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = Fn17389(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149914
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn16991(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[126]))
	if f == r {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	if f == t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149915
	k = Fn17387(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149917
	if c == 0 {
		goto b
	}
	v = base.I32_div_s(k, int32(-2))
	w = Fn15501(m, c, base.F64_convert_i32_s(k+v+-1))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn17391(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149923
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn16990(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149925
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	E = Fn15501(m, i, float64(-1))
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = E
		goto c
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149918
	y = Fn17388(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149920
	if c == 0 {
		goto b
	}
	A = Fn15501(m, c, base.F64_convert_i32_s(y+1))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto c
}
func Fn17400(m *base.Module, l0 int32) float64 {
	a := m.M
	var s, t, b, u, g, d, v, w, x, e, y, l, z, A, B, C int32
	var D, h, E, i, F, n, j, G, o, H, I, J, K int32
	var c, f, p, q, k, r float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 644575806881795
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == s {
		goto b
	}
	d = Fn16573(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150078
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150079
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w < x {
		goto f
	}
	r = float64(0)
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return r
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
	return float64(0)
f:
	c = float64(0)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150080
	e = Fn3478(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150081
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = 0
	if e == l {
		h = l
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if B&-2 == 4954 {
		h = e
		goto d
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150082
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	i = Fn17401(m, l0, b, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150084
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if i == 0 {
		goto b
	}
	j = Fn16958(m, i, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150085
	if j == o {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(j)+16))
	if base.F64_ne(c, c) != 0 {
		q = c
		goto e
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150079
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H < I {
		c = k
		goto h
	}
	r = k
	goto g
e:
	k = q
	goto i
c:
	if base.F64_ge(c, f) != 0 {
		goto j
	}
	p = f
k:
	q = p
	goto e
j:
	p = c
	goto k
}
func Fn17410(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, r, f, c, s, t, u, e, v, h, w int32
	var x, y, z, A, g, i, j, B, k, C, D, E, F, G, H, I int32
	var J int32
	var l int64
	_, _ = n, C
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 644743310606340
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	d = Fn22911(m, 82646704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150117
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn3419(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150119
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn16573(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150120
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150121
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150122
	e = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150123
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = 0
	if e == h {
		g = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 4954 {
		g = e
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150124
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn17404(m, l0, i, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150126
	if d == k {
		goto b
	}
	C = Fn3413(m, d, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150121
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E < F {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	G = Fn15559(m, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return G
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
func Fn17411(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, r, f, c, s, t, u, e, v, h, w int32
	var x, y, z, A, g, i, j, B, k, C, D, E, F, G, H, I int32
	var J int32
	var l int64
	_, _ = n, C
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 644812030083076
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	d = Fn22911(m, 82646704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150133
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn3419(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150135
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn16573(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150136
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150137
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150138
	e = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = 0
	if e == h {
		g = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 4954 {
		g = e
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150140
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn17409(m, l0, i, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150142
	if d == k {
		goto b
	}
	C = Fn3413(m, d, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150137
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E < F {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150143
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	G = Fn15557(m, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return G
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
func Fn17712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, b, l, n, o, p, h, q, r, s, i, t, c, u, v int32
	var d, w, x, y, z, A, e, f, B, C, D, E, F, G, j, H int32
	var I int32
	var J float64
	_, _ = p, x
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l3 == g {
		e = l1
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43807
	n = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if n&1 != 0 {
		goto c
	}
	Fn19281(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43808
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+128))
	i = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l3, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43809
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43810
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43811
	d = Fn1572(m, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43813
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	x = Fn1572(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43814
	z = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43815
	f = Fn17676(m, l0, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43816
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	C = Fn17645(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		j = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43817
	J = Fn1983(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43818
	F = Fn1980(m, J)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = F
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return j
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
a:
	return 0
}
func Fn17738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, v, d, g, w, h int32
	var e, x, y, z, A, k, B, f, C, D, i, E, F, j, G, H int32
	_, _ = l, E
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43990
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = Fn25510(m, 82571160)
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
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43991
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	g = Fn3469(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43993
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	e = Fn3383(m, h, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43994
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-6653) < 2 {
		j = e
		goto c
	}
	k = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		j = k
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43995
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 83075488)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43996
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn12868(m, f, l1, l2, l0, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43998
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	E = Fn3462(m, i, g, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = f
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return j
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
func Fn17809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64) {
	a := m.M
	var i, j, b, k, c, l, n, o, p, q, d, r, s, t, u, e int32
	var v, f, w, x, y, z, A, B int32
	var g, h float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 88963
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83119808)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88964
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn13868(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88965
	g = base.F64_convert_i32_s(l3 + -2)
	Fn13873(m, c, base.F64_mul(g, float64(0.5)), float64(1))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88966
	h = base.F64_convert_i32_s(l3 + -3)
	Fn13873(m, c, float64(0), h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88967
	Fn13873(m, c, g, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88968
	d = Fn22911(m, 83039216)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88969
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = l5
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(l4, float64(1))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88970
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88971
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+192))
	e = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88973
	if e == f {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+120))
	m.T0[y].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn17820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, b, i, d, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, c, y, z, A, B, C, D, E, F, G int32
	var e, f, H float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156111
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = float64(1)
	f = float64(7)
	d = Fn17821(m, e, f, e, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn17501(m, l0, l1, l1, l5, d, l4, l2, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 17179869194
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156113
	l = Fn17367(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156114
	s = Fn17491(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156115
	c = Fn17493(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156117
	if l3 == 0 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	z = Fn17012(m, l3, H)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		D = *(*int32)(unsafe.Add(a, _consts[6]))
		E = base.I32_div_s(l0-D, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
		F = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn18080(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, g, q, d, r, s, h, t, i, u, e, c, v, j int32
	var w, x, f, y, k, z, A, B, C, D, E, F, G, l, n int32
	_ = A
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == o {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89437
	d = Fn22911(m, 82646704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89438
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89439
	h = *(*int32)(unsafe.Add(a, _consts[130]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = h | 1
	Fn18073(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89441
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == u {
		goto b
	}
	c = Fn5061(m, e, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89442
	if c == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89443
	w = Fn5018(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89444
	f = Fn5012(m, c, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89446
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	k = Fn2179(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89448
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if d == 0 {
		goto b
	}
	A = Fn3413(m, d, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89443
	C = Fn5018(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto f
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = E
	n = d
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return n
c:
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	l = g
	n = G
	goto g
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
func Fn18132(m *base.Module, l0 int32) {
	a := m.M
	var k, o, b, p, c, q, r, h, d, s, t, u, v, w, x, i int32
	var e, y, z, j, f, A, B, C, D, l, E, n, F, G, g, H int32
	var I, J, K int32
	_ = I
	k = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 350830108606466
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == k {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q == r {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81686
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	d = Fn3603(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81687
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto e
	}
	i = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81689
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y == z {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81691
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	f = Fn3606(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81693
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if 4294967293 < uint32(D+-4393) {
		n = f
		goto g
	}
	l = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	n = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81695
	F = *(*int32)(unsafe.Add(a, uint32(n)+24))
	g = F
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto i
	}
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
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
i:
	I = Fn3413(m, g, i)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto c
	}
b:
	return
e:
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-4393) {
		i = d
		goto d
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	i = w
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81697
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = G
	goto h
}
func Fn18475(m *base.Module) {
	a := m.M
	var h, i, b, j, k, l, n, o, c, p, d, q, r, s int32
	var f, g, e float64
	_, _ = h, r
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169578
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = float64(5)
	g = float64(10)
	k = Fn17821(m, f, g, f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169579
	e = float64(5)
	n = Fn17821(m, e, float64(15), e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169580
	c = Fn22911(m, 83315728)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169581
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = 0
	Fn18520(m, c, d, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = 0
		*(*int32)(unsafe.Add(a, _consts[135])) = c
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 728074266083328
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[136]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = c | 1
	Fn18475(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, _consts[6]))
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
func Fn18918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, c, i, t, u, v, d, w, x, y, j, e, z int32
	var k, l, A, f, n, g, B, o, h, p, C, D, E, F int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 747126741008387
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == q {
		goto b
	}
	i = Fn17649(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 173955
	u = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if u&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173956
	d = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	w = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if w&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173958
	y = 0
	j = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == y {
		goto b
	}
	e = Fn18232(m, d, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173960
	if e == k {
		goto b
	}
	l = Fn18003(m, e, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173961
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173962
	n = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	g = Fn18914(m, i, l, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173963
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173965
	p = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if g == 0 {
		goto b
	}
	C = Fn17976(m, g, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn18979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, t, u, d, v, g, i, w, x, y, z int32
	var A, B, C, e, j, D, E, F, G int32
	var k, c, h, l, n, o, H, I float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 741448794243075
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == p {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+152))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172633
	i = Fn22911(m, 83101624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172634
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	k = float64(0)
	Fn13485(m, i, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172636
	j = Fn22911(m, 83101624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172638
	if e == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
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
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	o = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172639
	H = *(*float64)(unsafe.Add(a, uint32(e)+16))
	I = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn13485(m, j, o, base.F64_add(I, H))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return j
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172635
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+152))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto f
d:
	o = n
	goto g
c:
	if base.F64_ge(c, h) != 0 {
		goto h
	}
	l = h
i:
	n = l
	goto d
h:
	l = c
	goto i
}
func Fn18997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, t, u, d, v, g, i, w, x, y, z int32
	var A, B, C, e, j, D, E, F, G int32
	var k, c, h, l, n, o, H, I float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 740641340391427
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == p {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+152))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172445
	i = Fn22911(m, 83101624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172446
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	k = float64(0)
	Fn13485(m, i, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172448
	j = Fn22911(m, 83101624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172449
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172450
	if e == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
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
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	o = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172451
	H = *(*float64)(unsafe.Add(a, uint32(e)+16))
	I = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn13485(m, j, o, base.F64_add(I, H))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return j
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 172447
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+152))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto f
d:
	o = n
	goto g
c:
	if base.F64_ge(c, h) != 0 {
		goto h
	}
	l = h
i:
	n = l
	goto d
h:
	l = c
	goto i
}
func Fn19284(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, g, n, c, o, p, q, r, s, t, u, h, v int32
	var i, w, d, x, y, e, z, A, B, C, D, f, E, F int32
	_, _ = j, A
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18940
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	g = *(*int32)(unsafe.Add(a, _consts[140]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = g | 1
	Fn19285(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18941
	c = Fn19286(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18942
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18943
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	p = *(*int32)(unsafe.Add(a, _consts[141]))
	q = Fn1955(m, l0, p, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18944
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	t = Fn1955(m, l0, s, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18945
	h = Fn1706(m, l0, 0, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18946
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn1703(m, l0, c+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18947
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18948
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18949
	e = Fn1572(m, d, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18951
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	A = Fn1572(m, e, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18952
	C = Fn1573(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return f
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
func Fn19410(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, q, r, s, t, u, c, v, f int32
	var w, x, d, y, z, A, B, C, D, e, E, g, F, G, h, H int32
	var I int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 1552 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(r&-2 == 1548) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81559
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if base.B2i32(u&-2 == 1548) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81561
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = l0
f:
	w = Fn11942(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return h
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81565
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if base.B2i32(D&-2 == 1552) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = l0
i:
	F = Fn11880(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F
	goto g
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81562
	d = Fn22911(m, 82573472)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81564
	Fn22925(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81561
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	f = c
	goto f
a:
	return 0
h:
	e = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	g = e
	goto i
}
func Fn19535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, c, p, q, d, r, s, t, u, g int32
	var v, e, w, x, y, z, A, B, f, C, h, D, E, F int32
	_ = t
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == i {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 738 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28592
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28593
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28594
	d = Fn1572(m, c, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[143]))
	t = Fn1572(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28597
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28598
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	e = Fn23465(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28600
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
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
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28601
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(A+y<<3)+16))
	if base.B2i32(B&-2 == 738) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28602
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = l1
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.G0 = b + 32
	return E
a:
	return 0
e:
	f = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28602
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	h = f
	goto f
}
func Fn19978(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, e, n, g, o, p, q, h, c, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, d int32
	var I, J int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13875
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, _consts[144]))
	if f&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = f | 1
	Fn19974(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13876
	e = Fn16321(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13877
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	g = 0
	if l0 == g {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13878
	o = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if o&1 != 0 {
		goto f
	}
	Fn4157(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13879
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	c = Fn2186(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13881
	s = *(*int32)(unsafe.Add(a, _consts[147]))
	t = Fn1952(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13882
	v = *(*int32)(unsafe.Add(a, _consts[148]))
	w = Fn1952(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13883
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	z = Fn1714(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13884
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	C = Fn1714(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[151]))
	if e != F {
		d = E
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13885
	G = Fn2252(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return d
a:
	return 0
d:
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
func Fn20424(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, p, q, r, d, s, t, u, v int32
	var w, x, e, y, z, A, B, C, f, D, E, F, G, H, I, g int32
	var J, K, h, L, N, O int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74534862454785
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+116))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l == q {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17356
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+116))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17358
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+100))
	f = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17359
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		g = y
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-1403) < 2 {
		g = f
		goto c
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = H
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return g
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17360
	h = Fn22911(m, 82587408)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17361
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1610(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17362
	Fn22925(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn20611(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, o, b, p, q, d, r, s, e, t, u, f, v, w, c, x int32
	var y, z, A, h, B, i, C, D, g, j, E, F, G int32
	var H, I, J, k, K, l float64
	var L, N int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, _consts[152]))
	if l1 != q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102903
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = Fn3474(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102904
	e = Fn20687(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102906
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	H = Fn2380(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102907
	f = Fn20593(m, l0, H)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102909
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = Fn3618(m, f, w+-1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if A&-2 == 750 {
		i = c
		goto d
	}
	h = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
d:
	I = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102912
	J = Fn20594(m, l0, I)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = J
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return l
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102913
	k = Fn20610(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = -2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102914
	j = g + 1
	L = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	K = Fn20601(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if base.F64_le(base.F64_add(k, base.F64_convert_i64_s(L*base.I64_extend_i32_s(g+2))), K) != 0 {
		g = j
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	l = base.F64_add(k, base.F64_convert_i64_s(N*base.I64_extend_i32_s(j)))
	goto e
a:
	return float64(0)
}
func Fn20687(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, e, c, n, o, p, q, r, s, t, u, v, d int32
	var w, x, y, z, i, A, f, g, B, C, D, E, F, h, G, H int32
	var I int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 442617854689283
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == j {
		goto b
	}
	c = Fn4343(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 103056
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103057
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+108))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103061
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103063
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-5107) {
		f = d
		goto e
	}
	i = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	f = i
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103065
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	B = Fn2365(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.G0 = b + 32
	return E
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103058
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn22911(m, 82587408)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103059
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103060
	Fn22925(m, h)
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
func Fn21046(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, o, b, p, c, k, q, e, r, f, s, l, d, t, u, g int32
	var v, w, x, y, z, h, A, i, B, C, n, D, E int32
	_ = w
	j = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if q == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95605
	if c == 0 {
		goto b
	}
	e = Fn21020(m, c, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95607
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn19197(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95608
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 95609
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95610
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95611
	g = Fn1572(m, d, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95613
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	w = Fn1586(m, g, 10)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95614
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn1573(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = y
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return n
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95616
	if c == 0 {
		goto b
	}
	h = Fn21020(m, c, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95618
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn19197(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95619
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	n = C
	goto d
a:
	return 0
}
func Fn21197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var i, t, b, j, k, l, n, u, f, c, d, v, w, x, y, z int32
	var A, B, C, D, E, o, F, G, H, I, J, p, q, g, r, K int32
	var h, L, e, s, N int32
	var O int64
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
	n = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	f = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = n
	d = b + 176
e:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	if l3 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 98009
	w = *(*int32)(unsafe.Add(a, _consts[153]))
	x = Fn8458(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	s = e
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 192
	return s
k:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto k
a:
	J = int32(m.ExcTag)
	O = int64(m.ExcVals[0])
	m.ExcPending = 0
	if J == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(E)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if c != 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 98013
	F = *(*int32)(unsafe.Add(a, _consts[154]))
	G = Fn8458(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = G
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 98012
	C = Fn21201(m, l0, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 98010
	Fn21200(m, l0, l2, l4, l5, l7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 98011
	A = Fn8460(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
	goto b
o:
	Fn95(m, o, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
m:
	p = int32(O)
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K == b {
		goto p
	}
	h = 0
q:
	if h != 0 {
		goto r
	}
	Fn95(m, g, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j = h
	k = q
	l = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h = r
	goto q
}
func Fn21662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, f, c, q, d, g, r, i, e, j, s, t, u int32
	var v, k, l, h, w, x, y, z, A int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90289
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l1 == n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90290
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Fn22907(m, 82491784, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f < 1 {
		goto d
	}
	d = 0
	g = (c + 13) & -2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90291
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= d {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12+d))))
	if uint32(i) < 32 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90292
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90293
	j = i + -32
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s <= j {
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32((e+13)&-2+j<<1))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90294
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < u {
		k = t
		goto e
	}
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
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90296
	h = Fn22911(m, 82575928)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1720(m, h, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return h
e:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(k)
	l = d + 1
	if f != l {
		d = l
		g = g + 2
		goto f
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90295
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= d {
		goto b
	}
	k = 0
	goto e
}
func Fn21756(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, p, f, q, r, g, h, s, i, t, c int32
	var u, v, w, d, x, y, z, A, B, C, j, D, E int32
	_, _ = k, y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190299
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, _consts[155]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = e | 1
	Fn21704(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190300
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l0 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190301
	q = Fn21567(m, l0, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190302
	g = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn21567(m, l0, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190303
	i = Fn1583(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190304
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190305
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190306
	w = *(*int32)(unsafe.Add(a, _consts[157]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	y = Fn1572(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190309
	A = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = A
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
d:
	C = *(*int32)(unsafe.Add(a, _consts[158]))
	j = C
	goto e
}
func Fn21829(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, e, p, q, r, s, d, t, f, u int32
	var v, g, w, x, y, h, z, A, B, C, D, E, F, i, G int32
	var H int64
	_ = A
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170608
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170609
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170610
	e = Fn21824(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch e + -10 {
	case 0:
		goto b
	case 1, 2:
		goto f
	case 3:
		goto g
	default:
	}
	if e == -1 {
		goto h
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170618
	A = Fn1586(m, c, e)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto e
	}
a:
	return 0
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170619
	E = Fn1573(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = E
	goto c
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
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		goto b
	}
	i = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170611
	Fn21826(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170612
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170613
	Fn1805(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(f)+8))
	u = Fn25564(m, H)
	a = m.M
	g = u
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170616
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = Fn21824(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 10 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170617
	if r != 0 {
		goto k
	}
	h = 0
l:
	Fn21827(m, l0, g+h-w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = v
	goto j
k:
	h = -1
	goto l
}
func Fn22073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, b, j, c, k, l, f, g, n, o, p, d, q, r, s int32
	var t, u, v, w, e, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l1 != 0 {
		f = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207047
	c = Fn22911(m, 83493472)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207048
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22287(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = c
c:
	g = 0
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if l2 == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207050
	d = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[159]))
	r = Fn1714(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
d:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
e:
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207052
	e = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[159]))
	y = Fn1714(m, e, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
f:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l4
g:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return
a:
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
}
func Fn22290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, b, l, e, c, n, d, o, p, q, r, s, t, u, v int32
	var w int32
	var g, x, h, y, i, z, j, A float32
	_ = s
	f = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 888366740537346
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == f {
		goto a
	}
	c = Fn22291(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206840
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83490600)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = float32(0)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if p == 0 {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto a
	}
	x = *(*float32)(unsafe.Add(a, uint32(c)+20))
	h = x
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if q == 0 {
		i = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206842
	if c == 0 {
		goto a
	}
	y = *(*float32)(unsafe.Add(a, uint32(c)+24))
	i = y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206843
	if c == 0 {
		goto a
	}
	z = *(*float32)(unsafe.Add(a, uint32(c)+28))
	j = z
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206845
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	A = *(*float32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(d)+32)) = A
	*(*float32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*float32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*float32)(unsafe.Add(a, uint32(d)+20)) = h
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 48
	return d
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206844
	if c == 0 {
		goto a
	}
	j = float32(0)
	goto f
}
func Fn22415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198319
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198320
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198321
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198323
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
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
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198324
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198326
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	f = c
	goto b
}
func Fn22416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198327
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198328
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198329
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198330
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198331
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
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
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198332
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	f = c
	goto b
}
func Fn22417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198335
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198336
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198337
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198338
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198339
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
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
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198340
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	f = c
	goto b
}
func Fn22418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198343
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198344
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198345
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198346
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198347
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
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
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198348
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198350
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	f = c
	goto b
}
func Fn22419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198351
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198352
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198353
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198354
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198355
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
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
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198356
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198358
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	f = c
	goto b
}
func Fn22420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198359
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198360
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198361
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198362
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198363
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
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
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	f = c
	goto b
}
func Fn22421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198367
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198368
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198370
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198371
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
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
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198374
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	f = c
	goto b
}
func Fn22422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, e, p, q, h, r, i, d, s, t, u int32
	var c, v, w, x, y, z, A, j, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 198375
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = g | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198376
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198377
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198378
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198379
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22521(m, e, l0, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == i {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967294 <= uint32(u+-8061) {
		goto f
	}
	f = d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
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
d:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198380
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83473872)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 198382
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-8061) {
		j = d
		goto g
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	f = c
	goto b
}
func Fn22852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, e, n, d, o, c, p, q, f, r, s, g int32
	var t, u, v, w, x, y, z, A int32
	var h, B, C float32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 207961
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, _consts[161]))
	e = Fn22523(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207963
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	d = Fn22729(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207964
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 83491128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207965
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn22274(m, c, d, float32(0), 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207966
	f = Fn22911(m, 83490080)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207967
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	h = float32(0)
	Fn22236(m, f, 5, h, float32(4), h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207968
	g = Fn22237(m, f, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207969
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22244(m, c, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207970
	Fn22244(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207971
	Fn22244(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22244(m, c, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 207973
	if c == 0 {
		goto b
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	B = *(*float32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	C = *(*float32)(unsafe.Add(a, uint32(c)+24))
	*(*float32)(unsafe.Add(a, uint32(c)+24)) = base.F32_add(B, C)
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
func Fn22998(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var l, n, b, o, e, c, p, q, i, f, j, r, s, t, u, g int32
	var k, v, w, h, x, y, d, z, A, B int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 394939422736385
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = Fn3422(m, e, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if -1 < c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91955
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c^-1 < q {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91956
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91957
	if c == -1 {
		goto c
	}
	j = -2 - c
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r <= j {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+j<<2)))
	d = s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return d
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91961
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91962
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if x <= c {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+c<<2)))
	d = y
	goto d
a:
	return 0
f:
	if c != -1 {
		goto h
	}
	d = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91958
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	t = Fn23004(m, i, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91959
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91960
	k = -2 - c
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if v <= k {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+k<<2)))
	d = w
	goto d
}
func Fn23216(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, i, j, k, e, l, b, n, o, d, p, f, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	g = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 36228
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	j = Fn25510(m, 82571160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn22907(m, j, 14)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = (e + 15) & -4
	n = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 36229
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	o = *(*int32)(unsafe.Add(a, _consts[163]))
	d = Fn22908(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[163]))
	if f == 0 {
		goto b
	}
	base.MemoryFill(m, d, int32(0), f)
b:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(82646704-q) >> 3)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 36230
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	Fn3419(m, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[5]))
		u = *(*int32)(unsafe.Add(a, _consts[6]))
		v = base.I32_div_s(e-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		w = *(*int32)(unsafe.Add(a, _consts[164]))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
		x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
		y = *(*int32)(unsafe.Add(a, _consts[165]))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
		A = *(*int32)(unsafe.Add(a, _consts[166]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
		B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
		C = *(*int32)(unsafe.Add(a, _consts[167]))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
		D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
		E = *(*int32)(unsafe.Add(a, _consts[168]))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
		F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
		G = *(*int32)(unsafe.Add(a, _consts[169]))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
		H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
		I = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = c + 32
		return e
	}
a:
	return 0
}
func Fn23463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, b, o, c, g, p, h, d, q, r, e, s, t, u, v int32
	var i, w, f, x, j, y, z, A, B, k, C, D, E, F, G int32
	_, _ = l, u
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30264
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	h = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	d = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30266
	e = Fn1572(m, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30268
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[171]))
	u = Fn1572(m, e, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30269
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn1573(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30270
	f = Fn24163(m, h, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30272
	if f == j {
		goto b
	}
	Fn22925(m, f)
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
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30273
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	k = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30274
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	D = Fn23461(m, k)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return D
	}
a:
	return 0
}
func Fn23741(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, b, B, C, D, E, F, f, G, H, l, I, J, K, n int32
	var d, L, N, o, O, P, Q, p, e, R, S, T, g, U, c, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae int32
	var h, q, r, i, af, ag, s, t, j, u, v, w, x, y, k, ah int64
	var ai int64
	_, _, _ = z, J, P
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32946
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = *(*int32)(unsafe.Add(a, _consts[172]))
	D = Fn23738(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32947
	F = *(*int32)(unsafe.Add(a, _consts[173]))
	f = Fn23738(m, l0, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32948
	H = *(*int32)(unsafe.Add(a, _consts[174]))
	l = Fn23738(m, l0, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32949
	h = base.I64_extend_i32_s(D)
	J = 0
	K = m.G0
	n = 16
	d = K - n
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 140243567116288
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	q = h - base.I64_extend_i32_u(base.B2i32(f < 3))
	r = Fn2103(m, q, 400)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = d + n
	if 2 < f {
		goto b
	}
	o = 9
c:
	O = base.I32_div_s((o+f)*153+2, int32(5))
	i = r*-400 + q
	af = base.I64_div_s(i, int64(4))
	ag = base.I64_div_s(i, int64(-100))
	s = base.I64_extend_i32_s(l+O+-1) + r*146097 + af + i*365 + ag + -719468
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32950
	t = s + 3
	j = 7
	u = 0
	v = base.I64_rem_s(t, j)
	if v != u {
		goto d
	}
	w = u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32951
	P = 0
	Q = m.G0
	p = 16
	e = Q - p
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 140243567116288
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	x = h - base.I64_extend_i32_u(int32(1))
	y = Fn2103(m, x, 400)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = e + p
	T = base.I32_div_s(int32(1532), int32(5))
	k = y*-400 + x
	ah = base.I64_div_s(k, int64(4))
	ai = base.I64_div_s(k, int64(-100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32952
	g = Fn22907(m, 82492808, 9)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = (g + 19) & -8
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_s(f)
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32953
	V = *(*int32)(unsafe.Add(a, _consts[175]))
	W = Fn23738(m, l0, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_s(W)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32954
	Y = *(*int32)(unsafe.Add(a, _consts[176]))
	Z = Fn23738(m, l0, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32955
	ab = *(*int32)(unsafe.Add(a, _consts[177]))
	ac = Fn23738(m, l0, ab)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+64)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = s - (base.I64_extend_i32_s(T+0) + y*146097 + ah + k*365 + ai + -719468) + 1
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = (j^t)>>63&w + v
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_s(ac)
		ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 32
		return g
	}
a:
	return 0
b:
	o = -3
	goto c
d:
	w = j
	goto e
}
func Fn23768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var c, v, w, d, x, e, y, z, A, B, C int32
	var D, E, F int64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33409
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l0 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33410
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	i = Fn1709(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 10 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33411
	k = Fn1702(m, l0, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 45 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33412
	n = Fn1702(m, l0, 7)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 45 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33413
	p = Fn23766(m, l0, 0, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33414
	r = Fn23766(m, l0, 5, 7)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33415
	t = Fn23766(m, l0, 8, 10)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33420
	c = Fn23763(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33422
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto e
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
e:
	Fn22925(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33416
	d = Fn22907(m, 82492808, 3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = (d + 19) & -8
	D = Fn23767(m, l0, 0, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33418
	E = Fn23767(m, l0, 5, 7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33419
	F = Fn23767(m, l0, 8, 10)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = F
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn24071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, t, L, N, O, P, l, u, h, v, Q, R, S, w int32
	var T, n, U, V, W int32
	var d, o, x, c, y, i, z, A, B, j, k, p, X, C, D, Y float64
	var Z, aa, e, E, q, g, F float64
	var G, H, f, I, r, s int64
	_ = J
	J = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34692
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = *(*int32)(unsafe.Add(a, _consts[178]))
	Fn23967(m, N, l2, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34693
	d = Fn23956(m, l2, 0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.F64_le(d, float64(0)) != 0 {
		goto g
	}
	G = base.I64_reinterpret_f64(d)
	l = base.I32_wrap_i64(int64(uint64(G)>>52)) & 2047
	u = l + -1023
	if u != 0 {
		goto h
	}
	o = float64(1)
d:
	if base.F64_eq(d, o) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34698
	f = base.I64_reinterpret_f64(d)
	if 854320534781951 < uint64(f+-4606619468846596096) {
		goto j
	}
	if f != 4607182418800017408 {
		goto k
	}
	g = float64(0)
b:
	F = base.F64_div(g, float64(0.6931471805599453))
l:
	Q = Fn1980(m, F)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 32
		return Q
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34700
	w = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	T = *(*int32)(unsafe.Add(a, _consts[180]))
	n = Fn24163(m, w, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n != 0 {
		goto m
	}
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l == 0 {
		goto n
	}
	if l != 2047 {
		goto o
	}
	o = math.Float64frombits(uint64(0x7ff0000000000000))
	goto d
e:
	o = base.F64_reinterpret_i64(H)
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34697
	H = 2251799813685248
	goto e
o:
	H = G & 9218868437227405312
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34699
	F = base.F64_convert_i32_s(u)
	goto l
f:
	s = r + -4604367669032910848
	h = base.I32_wrap_i64(int64(uint64(s)>>45)) & 127 << 4
	X = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	v = 20
	C = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(s)>>52)) << (uint(v) % 32) >> (uint(v) % 32))
	D = base.F64_add(X, base.F64_mul(C, float64(0.6931471805598903)))
	Y = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	Z = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	aa = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	e = base.F64_mul(Y, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(r-s&-4503599627370496), Z), aa))
	E = base.F64_add(D, e)
	q = base.F64_mul(e, e)
	g = base.F64_add(E, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(C, float64(5.497923018708371e-14)), base.F64_add(e, base.F64_sub(D, E))), base.F64_mul(q, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(e, q), base.F64_add(base.F64_add(base.F64_mul(e, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(q, base.F64_add(base.F64_mul(e, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto b
c:
	g = p
	goto b
k:
	c = base.F64_add(d, float64(-1))
	y = base.F64_mul(c, float64(1.34217728e+08))
	i = base.F64_sub(base.F64_add(c, y), y)
	z = float64(-0.5)
	A = base.F64_mul(base.F64_mul(i, i), z)
	B = base.F64_add(c, A)
	j = base.F64_mul(c, c)
	k = base.F64_mul(c, j)
	p = base.F64_add(B, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(j, float64(0.19999999999320328))), base.F64_mul(k, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(j, float64(-0.12499997863982555))), base.F64_mul(k, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(j, float64(0.09181994006195467))), base.F64_mul(k, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(A, base.F64_sub(c, B)), base.F64_mul(base.F64_add(c, i), base.F64_mul(base.F64_sub(c, i), z)))))
	goto c
j:
	if 9232379236109516800 <= uint64(f+-9218868437227405312) {
		r = f
		goto f
	}
	if base.F64_ne(d, float64(0)) == 0 {
		g = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	if f == 9218868437227405312 {
		g = d
		goto b
	}
	x = math.Float64frombits(uint64(0x7ff8000000000000))
	if f < 0 {
		p = x
		goto c
	}
	I = 9218868437227405312
	if f&I == I {
		p = x
		goto c
	}
	r = base.I64_reinterpret_f64(base.F64_mul(d, float64(4.503599627370496e+15))) + -234187180623265792
	goto f
m:
	Fn22925(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, b, j, c, k, l, f, n, o, d, p, q, r, s, e int32
	var t, u, v, w, x, g, y, z, A, B, C, D, E, F int32
	_, _, _ = q, u, w
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26455
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26456
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26457
	f = Fn1572(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26459
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[81]))
	d = Fn1572(m, f, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26460
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26461
	q = Fn1626(m, d, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26462
	s = *(*int32)(unsafe.Add(a, _consts[185]))
	e = Fn1572(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26464
	u = Fn1626(m, e, l3+1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26465
	w = Fn1586(m, e, 41)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26467
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1605(m, l0, g)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[5]))
		C = *(*int32)(unsafe.Add(a, _consts[6]))
		D = base.I32_div_s(l0-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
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
func Fn24450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, j, o, b, p, e, f, q, d, r, c, s, t, k, l, u int32
	var v, g, h, w, x, y, i, z, A, B, C int32
	n = l2
	j = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 150942330650628
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == j {
		goto b
	}
	f = Fn4073(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 35145
	d = Fn22911(m, 83703304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35148
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if f == 0 {
		goto b
	}
	c = Fn4107(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35149
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35150
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(t != 0) == 0 {
		goto c
	}
	k = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35152
	l = Fn4100(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35153
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	v = int32(*(*int8)(unsafe.Add(a, uint32(d)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35154
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35156
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	w = Fn3917(m, h, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == v {
		i = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35157
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn4094(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35150
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z != 0 {
		k = i
		goto d
	}
	if i == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A + 1
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn24465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, j, t, u, e, v, c, f, g, w, h int32
	var i, x, y, d, z, k, A, B, C, l, D, E, F, n, G, H int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if l0 == o {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = r + s<<3
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(t+-2551) < 4294967294 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 31045
	u = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(u+-2551) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31046
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = l0
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31048
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn24626(m, f, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31049
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31050
	i = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	x = Fn25510(m, 82571160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = Fn22907(m, x, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = base.I32_div_s(d-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(k)
	l = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31052
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if i == k {
		goto b
	}
	D = Fn23919(m, i, g, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = D
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return n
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
	F = *(*int32)(unsafe.Add(a, _consts[186]))
	n = F
	goto f
d:
	e = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31046
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	c = e
	goto e
a:
	return 0
}
func Fn24500(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, h, q, d, r, s, t, e, u, f int32
	var v, i, w, x, j, y, g, z, A, B, C, D, E, F int32
	_, _, _ = k, w, B
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22809
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn24488(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22810
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22811
	h = Fn1583(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22812
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	d = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22813
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22814
	t = *(*int32)(unsafe.Add(a, _consts[187]))
	e = Fn1572(m, d, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22818
	if f == i {
		goto b
	}
	w = Fn1586(m, f, 39)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22819
	j = Fn1573(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22820
	g = Fn24492(m, l0, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22822
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	Fn22925(m, g)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22823
	B = Fn24490(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = b + 32
	return E
}
func Fn25082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, k, s, t, u, b, O, d, e, P, Q, v, w, l, R, f int32
	var n, x, o, p, q, y, c, g, h, r, z, A, i, B, C, j int32
	var D, E, F, G, H, I, J, S, K int32
	var L int64
	N = 0
	k = *(*int32)(unsafe.Add(a, _consts[188]))
	if k == N {
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(k+-8)))
	s = base.I32_wrap_i64(L)
	t = int32(1) << (uint(s) % 32)
	Fn86(m, k-t, int32(int64(t)+int64(base.I32_wrap_i64(int64(uint64(L)>>5)))), s)
	a = m.M
d:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = u
	*(*int32)(unsafe.Add(a, _consts[188])) = u
	if l1 < 1 {
		goto a
	}
	b = Fn25422(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = e * d
	w = v << 2
	l = Fn84(m, w+16, 4)
	a = m.M
	if l == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(w)<<5 | 4
	f = l + 16
g:
	if f == 0 {
		goto h
	}
	if e < 1 {
		goto i
	}
	n = Q
	x = 0
	o = f
j:
	if d < 1 {
		goto k
	}
	p = o
	q = n
	y = d
l:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	g = int32(uint32(c) >> 24)
	if 253 < uint32(g+-1) {
		F = c
		goto m
	}
	h = 255
	r = int32(uint32(c) >> 25)
	z = base.I32_div_u_s((int32(uint32(c)>>16)&h*h+r)&65535, g)
	if uint32(z) < uint32(h) {
		goto n
	}
	A = h
o:
	i = 255
	B = base.I32_div_u_s((int32(uint32(c)>>8)&i*i+r)&65535, g)
	if uint32(B) < uint32(i) {
		goto p
	}
	C = i
q:
	j = 255
	D = base.I32_div_u_s((c&j*j+r)&65535, g)
	if uint32(D) < uint32(j) {
		goto r
	}
	E = j
s:
	F = A<<16 | c&-16777216 | C<<8 | E
m:
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	G = 4
	H = y + -1
	if H != 0 {
		p = p + G
		q = q + G
		y = H
		goto l
	}
k:
	I = x + 1
	if I != e {
		n = n + P
		x = I
		o = o + d<<2
		goto j
	}
i:
	if b == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J + -1
	if J != 1 {
		goto b
	}
	Fn88(m, b)
	a = m.M
b:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = v
	*(*int32)(unsafe.Add(a, _consts[188])) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return S
a:
	return -1
e:
	return 0
h:
	if b == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K + -1
	if K != 1 {
		goto c
	}
	Fn88(m, b)
	a = m.M
c:
	goto a
f:
	R = 0
	*(*int32)(unsafe.Add(a, _consts[190])) = 48
	f = R
	goto g
n:
	A = z
	goto o
p:
	C = B
	goto q
r:
	E = D
	goto s
}
func Fn25155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, al, u, i, am, an, v, ao, ap, w, aq, ar, as, at, au, x int32
	var av, j, y, z, aw, e, A, k, l, b, B, C, f, c, ax, D int32
	var ay, E, az, F, aA, G, aB, H, aC, I, aD, J, aE, n, K, L int32
	var g, o, p, h, q, N, O, P, aF, r, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, aG, aH, aI, aJ, aK, ac, ad, aL, aM, ae int32
	var aN, af, ag, ah, d, aO, aP, aQ, aR, aS, ai, aT, aU, aV, aj, s int32
	var ak, aW int32
	if l0 != 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
j:
	if l4 == 0 {
		ak = -2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	return -2
e:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	return aW
d:
	return ak
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l3
	t = 0
	if l2 == t {
		u = t
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = al
k:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l5
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(l3|l4 != i)^base.B2i32(am == i) != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if an != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l5 == 4 {
		goto l
	}
	if v != 0 {
		goto b
	}
l:
	if l2 == 0 {
		goto f
	}
	if l1 != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao != 0 {
		goto m
	}
f:
	if l4 == 0 {
		goto c
	}
	if l3 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ap == 0 {
		goto c
	}
b:
	if l2 == 0 {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
n:
	if l4 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
o:
	s = -2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = s
	ak = s
	goto d
c:
	w = base.B2i32(l5 == 4)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = v | w
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ar != 0 {
		goto a
	}
	as = Fn25156(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	if as == 0 {
		goto e
	}
	if l1 == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au&12288 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	j = av - l1
	if l1 != 0 {
		goto q
	}
	ab = 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab
h:
	if l5 == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aI != 0 {
		goto a
	}
	aJ = Fn25157(m, l0, l5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto g
	}
	if aJ <= -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = w
	if l5 != 3 {
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ac
	base.MemoryFill(m, l0+103026, ac, int32(131072))
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ad == 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL - aM
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ae == 0 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ag = aN - af
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(ag) < uint32(ah) {
		goto u
	}
	d = ah
v:
	if d == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	base.MemoryCopy(m, aO+af, l0+aP+234098, d)
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aQ + d
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aR - d
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ai = aS + d
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = ai
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(aT))) = ai
t:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aU != 0 {
		goto x
	}
	aj = 0
y:
	s = aj
	goto p
g:
	return 0
q:
	y = x & 65535
	z = int32(uint32(x) >> 16)
	if j == 0 {
		Z = y
		aa = z
		goto z
	}
	aw = base.I32_rem_u_s(j, int32(5552))
	e = l1
	A = j
	k = y
	l = z
	b = aw
A:
	if uint32(b) < 8 {
		g = e
		o = k
		p = l
		h = 0
		goto B
	}
	B = k
	C = l
	f = 0
C:
	c = e + f
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = B + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	E = D + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	F = E + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	G = F + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	H = G + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	I = H + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	J = I + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	n = J + aE
	K = D + C + E + F + G + H + I + J + n
	L = f + 8
	if uint32(f+15) < uint32(b) {
		B = n
		C = K
		f = L
		goto C
	}
	g = e + L
	o = n
	p = K
	h = b & 8184
B:
	if uint32(b) <= uint32(h) {
		S = g
		T = o
		U = p
		goto D
	}
	q = g
	N = o
	O = p
	P = b - h
E:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = N + aF
	Q = r + O
	R = P + -1
	if R != 0 {
		q = q + 1
		N = r
		O = Q
		P = R
		goto E
	}
	S = g + (b - h)
	T = r
	U = Q
D:
	V = A - b
	W = 65521
	X = base.I32_rem_u_s(U, W)
	Y = base.I32_rem_u_s(T, W)
	if V != 0 {
		e = S
		A = V
		k = Y
		l = X
		b = 5552
		goto A
	}
	Z = Y
	aa = X
z:
	ab = aa<<16 | Z
	goto r
u:
	d = ag
	goto v
x:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aj = base.B2i32(aV == 0)
	goto y
}
func Fn25642(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var e, j int64
	var u, k int32
	var l, b, f, d, n, a, g, c, h, o, p, q, r, s, i, t float64
	e = base.I64_reinterpret_f64(l0)
	u = base.B2i32(4604249089280835584 < uint64(e&9223372002495037440))
	if 4604249089280835584 < uint64(e&9223372002495037440) {
		if e < 0 {
			l = base.F64_neg(l1)
		} else {
			l = l1
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), l))
		f = float64(0)
		k = base.I32_wrap_i64(int64(uint64(e) >> 63))
	} else {
		b = l0
		f = l1
		k = 0
	}
	d = base.F64_mul(b, b)
	n = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	g = base.F64_add(base.F64_mul(n, float64(0.3333333333333341)), base.F64_add(f, base.F64_mul(d, base.F64_add(f, base.F64_mul(n, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605)))))))))
	c = base.F64_add(b, g)
	if u == 0 {
		if l2&1 == 0 {
			t = c
		} else {
			r = base.F64_div(float64(-1), c)
			j = -4294967296
			s = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & j)
			i = base.F64_reinterpret_i64(base.I64_reinterpret_f64(r) & j)
			t = base.F64_add(base.F64_mul(r, base.F64_add(base.F64_add(base.F64_mul(s, i), float64(1)), base.F64_mul(base.F64_sub(g, base.F64_sub(s, b)), i))), i)
		}
		return t
	}
	if l2&1 != 0 {
		h = float64(-1)
	} else {
		h = float64(1)
	}
	o = base.F64_add(b, base.F64_sub(g, base.F64_div(base.F64_mul(c, c), base.F64_add(h, c))))
	p = base.F64_sub(h, base.F64_add(o, o))
	if k&1 != 0 {
		q = base.F64_neg(p)
	} else {
		q = p
	}
	return q
}
