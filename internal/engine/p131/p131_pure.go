package p131

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p130"
	"math"
	"unsafe"
)

func Fn87(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, h, f, g int32
	c = 32 - base.I32_clz(l0+-1)
	d = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(c)&65535) % 64))
	e = c & 65535 << 2
	b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	if b == 0 {
		f = base.MemoryGrow(m, d)
		a = m.M
		if f == -1 {
			g = 0
		} else {
			g = f << 16
		}
		return g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d<<16+b+-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = h
	return b
}
func Fn504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, g, p, q, r, h, i, s, d, t, c, u, v int32
	var w, e, x, y, z, j, A, B, f, C, D, E, F, G, k, H int32
	var I int32
	_, _ = l, y
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111164
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = g | 1
	Fn503(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111165
	q = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111166
	h = 0
	i = Fn502(m, l0, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == 0 {
		k = h
		goto b
	}
	if uint32(l1) < 4 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111167
	d = Fn1696(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111168
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111169
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111170
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	y = Fn1626(m, e, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111173
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111175
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == 0 {
		goto c
	}
	Fn1794(m, d, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111176
	f = Fn22911(m, 82591976)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111177
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1610(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111178
	Fn22925(m, f)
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
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	m.G0 = b + 32
	return k
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[4])))
	G = *(*int32)(unsafe.Add(a, uint32(i+F)))
	k = G
	goto b
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, r, b, s, t, u, k, v, f, w, l, x, g, y, n, h int32
	var z, A, c, i, o, B, p, j, C, D, E, d, F, G int32
	var q int64
	e = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 477067787370500
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if t&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111077
	k = Fn24804(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111078
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	f = Fn544(m, l0, l1, k, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 111079
	l = Fn24807(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111080
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	g = Fn544(m, l0, l1, l, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	if g == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 111081
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111082
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	h = Fn533(m, l0, l1, f, g, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111083
	Fn535(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = l2
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111084
	if i == o {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111085
	if j == p {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if B != C {
		goto g
	}
	d = c
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	m.G0 = b + 32
	return d
a:
	return 0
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
	if h == 0 {
		d = e
		goto b
	}
	c = h
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 111086
	D = Fn24801(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto b
}
func Fn1095(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, s, t, u, v, j, w, x, y, c, f, z, g int32
	var A, d, B, C, D, E, k, F, l, h, n, e, G, H, I, J int32
	var K, L, i, N, o, O, P, Q, R int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138617
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if s&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138618
	u = Fn24866(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138619
	j = Fn24853(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138620
	x = Fn24849(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < j {
		goto c
	}
	c = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138621
	f = Fn24866(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138622
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn24864(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	d = Fn24721(m, g, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138626
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 5442 {
		l = d
		goto g
	}
	k = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138628
	h = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	n = 0
	e = Fn24729(m, h, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		i = n
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-5333) < 2 {
		i = e
		goto d
	}
	K = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138631
	if f == 0 {
		goto b
	}
	Fn24730(m, f, c, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138620
	o = c + 1
	O = Fn24849(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if o <= O {
		c = o
		goto f
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = Q
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, p, b, q, r, s, t, u, f, v, g, k, d, w, x, y int32
	var z, A, B, c, C, D, l, e, E, F, G, h, n, H, I, J int32
	var o, K, L, N, i, O, P int32
	j = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 139968
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139969
	t = Fn24908(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 1 {
		i = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139970
	f = Fn24932(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139971
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139973
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	k = 0
	d = Fn24729(m, g, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139974
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		c = k
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-5335) < 2 {
		c = d
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139975
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	C = Fn24959(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		h = c
		goto f
	}
	l = c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139976
	e = Fn24959(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139975
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	F = Fn24959(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		l = e
		goto g
	}
	h = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139977
	n = Fn536(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139978
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	I = Fn650(m, l0, l1, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		i = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn537(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 139980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	L = Fn650(m, l0, l1, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = L ^ 1
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	m.G0 = b + 32
	return i
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1612(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, i, t, f, j, k, g, u, v, w, d, x, y, z int32
	var A, B, e, l, c, n, C, o, p, h, D, E, F, G, H, I int32
	var J, K, L, q, N int32
	_ = v
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	if t == r {
		q = i
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 467
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if -1 < f {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = j + f<<2
	if k != 0 {
		c = k
		n = j
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 468
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = Fn22911(m, 82588768)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32(g-d)>>2) | -2147483648
	if uint32(l0) < uint32(d) {
		e = d
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(d+x) <= uint32(l0) {
		e = d
		goto d
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+A))) = uint8(y)
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	e = B
d:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 <= l {
		goto h
	}
	c = l<<2 + e
	n = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	C = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p == C {
		goto i
	}
	if p == o {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 470
	h = Fn22911(m, 82587408)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 471
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn1605(m, h, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 472
	Fn22925(m, h)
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
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 469
	goto b
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return
a:
	return
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = L
	goto c
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+J))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	goto e
}
func Fn1719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, r, h, i, j, d, s, e, t, u, v int32
	var w, x, y, z, A, k, l, f, B, C, D, E, F, c, G, H int32
	_ = n
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10737
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	g = Fn1704(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10739
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	r = Fn25566(m)
	a = m.M
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if r == h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10740
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10741
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s < 3 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10743
	e = 0
	t = Fn1702(m, l1, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn1705(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10744
	x = Fn1702(m, l1, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 58 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10745
	z = Fn1702(m, l1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = base.B2i32(z == 92)
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 48
	return c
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10746
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10747
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 270582939649
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == k {
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C == B {
		c = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10748
	D = Fn1702(m, l1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	c = base.B2i32(D == F)
	goto c
}
func Fn2168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, w, b, n, f, c, x, o, d, y, p, q, r, s, g, h int32
	var t, i, j, z, A, B, C, u, k, v, e, D, E int32
	l = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l3|l1 < l {
		e = l
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 98
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if c == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x < l4+l1 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100
	o = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if d == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y < l4+l3 {
		e = o
		goto a
	}
	p = 1
	if l4 < p {
		e = p
		goto a
	}
	q = 13
	r = -2
	s = 1
	g = l1
	h = (d+q)&r + l3<<(uint(s)%32)
	t = l4
	i = (c+q)&r + l1<<(uint(s)%32)
	j = l3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 < 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= g {
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l3 < 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B <= j {
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if A&65535 == C {
		goto f
	}
	e = 0
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 48
	return e
b:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = k
	goto a
f:
	u = 2
	k = 1
	v = t + -1
	if v != 0 {
		g = g + k
		h = h + u
		t = v
		i = i + u
		j = j + k
		goto e
	}
	goto g
d:
	return 0
}
func Fn2517(m *base.Module) {
	a := m.M
	var p, q, b, r, f, s, t, u, v, d, w, i, x, y, z, A int32
	var B, C, c, D, E, F, G, H, j, g, k, e, I, h, l, J int32
	var K, n, L, N int32
	var o int64
	_, _ = p, J
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 138014479089668
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	f = Fn22911(m, 82645600)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32135
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn3393(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 32136
	u = Fn25510(m, 82602960)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = Fn22907(m, u, 6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32137
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = i | 1
	Fn2521(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = base.I32_div_s(d-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(y)
	c = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	F = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	H = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j < 1 {
		goto d
	}
	g = c
	k = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32138
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	I = 0
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32139
	if e == I {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32141
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if h == 0 {
		goto b
	}
	J = Fn3462(m, h, l, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = k + -1
	if n != 0 {
		g = g + 4
		k = n
		goto e
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = L
	m.G0 = b + 32
	return
a:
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
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var n, o, b, p, q, h, d, e, r, i, s, j, t, k, f, u int32
	var v, w, c, x, y, z, A, l, B, C, g, D, E, F int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if q != 0 {
		goto e
	}
	f = l5
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100029
	v = Fn2610(m, b, l1, l2, l3, l4, f, l6, l7)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = v
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = D
	m.G0 = b + 32
	return g
a:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100030
	B = Fn2611(m, b, l1, l2, l3, l4, f, l6, l7)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	g = B
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100026
	if l7 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100028
	c = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z < A {
		goto i
	}
	l = y
j:
	g = l
	goto d
e:
	h = l5 + 2
	if l6 < h {
		goto h
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = l5 + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if r == d {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100020
	if l4 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100021
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	if l5 < 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if i <= l5 {
		goto a
	}
	s = 255
	*(*uint8)(unsafe.Add(a, uint32(l4+12+l5))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100022
	if uint32(i) <= uint32(e) {
		goto a
	}
	k = 254
l:
	*(*uint8)(unsafe.Add(a, uint32(l4+e)+12)) = uint8(k)
	f = h
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100023
	if l4 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100024
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	if l5 < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j <= l5 {
		goto a
	}
	t = 254
	*(*uint8)(unsafe.Add(a, uint32(l4+12+l5))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100025
	if uint32(j) <= uint32(e) {
		goto a
	}
	k = 255
	goto l
b:
	return 0
i:
	l = x
	goto j
}
func Fn2976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, v, f, w, g, h, x, i, c, j, d int32
	var y, z, e, A, B int32
	var k, l, C, D, E, F, n, o, p, G, H, I, J int64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l1 == q {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 3852 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53119
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53121
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	k = Fn2897(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53122
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53124
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = 1
	l = Fn2897(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l < k {
		e = h
		goto c
	}
	if k != l {
		goto f
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53126
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == i {
		goto a
	}
	C = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	D = int64(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	E = int64(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	F = int64(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53128
	if d == j {
		goto a
	}
	n = 60000000000
	o = 3600000000000
	p = 1000000000
	G = int64(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	H = int64(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	I = int64(*(*int8)(unsafe.Add(a, uint32(d)+10)))
	J = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	if G*n+H*o+I*p+J < E*n+F*o+D*p+C {
		e = h
		goto c
	}
f:
	e = 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = A
	m.G0 = b + 32
	return e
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 53129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn2975(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = base.B2i32(0 < y)
		goto c
	}
b:
	return 0
}
func Fn2977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, v, f, w, g, h, x, i, c, j, d int32
	var y, z, e, A, B int32
	var k, l, C, D, E, F, n, o, p, G, H, I, J int64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l1 == q {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 3852 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53130
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53132
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	k = Fn2897(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53133
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53135
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = 1
	l = Fn2897(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if k < l {
		e = h
		goto c
	}
	if k != l {
		goto f
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53137
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == i {
		goto a
	}
	C = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	D = int64(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	E = int64(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	F = int64(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53139
	if d == j {
		goto a
	}
	n = 60000000000
	o = 3600000000000
	p = 1000000000
	G = int64(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	H = int64(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	I = int64(*(*int8)(unsafe.Add(a, uint32(d)+10)))
	J = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	if E*n+F*o+D*p+C < G*n+H*o+I*p+J {
		e = h
		goto c
	}
f:
	e = 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = A
	m.G0 = b + 32
	return e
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 53140
	y = Fn2975(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = int32(uint32(y) >> 31)
		goto c
	}
b:
	return 0
}
func Fn3211(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53315
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 82637368)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[23])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53317
	e = Fn22911(m, 82637368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53318
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[24]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[25])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53319
	f = Fn22911(m, 82637368)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53320
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[27])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53321
	c = Fn22911(m, 82637368)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53322
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[28]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[29])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53323
	K = Fn25510(m, 82637368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[23]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[30])) = h
		T = *(*int32)(unsafe.Add(a, _consts[25]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[27]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn4488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, d, p, g, h, q, i, j, r, s, t, u int32
	var v, w, x, c, e, y, z, A, f, B, C, D, E, F, G, H int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if o == k {
		c = l1
		goto c
	}
	if uint32(l1&-33+-91) < 4294967270 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4472
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4473
	if 25 < uint32(l1+-97) {
		goto i
	}
	h = (l1 + 96) & 95
j:
	Fn3663(m, d, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = l1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4479
	if c&-1024 == 55296 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4480
	if base.B2i32(c&-1024 == 56320) == 0 {
		goto d
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	if y != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4482
	if e == 0 {
		goto b
	}
	Fn3663(m, e, c+-55296)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if B != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4486
	if f == 0 {
		goto b
	}
	Fn3663(m, f, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if E != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4489
	if base.B2i32(uint32(c+-65536) < 1048576) == 0 {
		goto f
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(F)
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 32
	return l0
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
g:
	if l1 < 129 {
		c = l1
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if s&255 == 0 {
		c = l1
		goto c
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4478
	u = Fn1920(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn1738(m, u)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4475
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4476
	if 25 < uint32(l1+-97) {
		goto n
	}
	j = (l1 + 96) & 95
o:
	Fn3666(m, d, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = l1
	goto c
i:
	if uint32(l1+-65) < 26 {
		goto p
	}
	g = l1
q:
	h = g
	goto j
p:
	g = l1 | 32
	goto q
a:
	return 0
n:
	if uint32(l1+-65) < 26 {
		goto r
	}
	i = l1
s:
	j = i
	goto o
r:
	i = l1 | 32
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4484
	if e == 0 {
		goto b
	}
	Fn3666(m, e, c+-55296)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4488
	if f == 0 {
		goto b
	}
	Fn3666(m, f, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4977(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, s, b, t, c, u, g, v, w, h, x, y, z, l, n, d int32
	var e, f, A, B, o, C, D, E, p, q, i, F, j, G, r, H int32
	var I, J, K, L, N int32
	_, _ = y, D
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 148726127525890
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == k {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34629
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g < 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= g {
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+g<<1))))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34630
	h = Fn1921(m, w, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34631
	y = Fn4975(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 3 < h {
		goto f
	}
	l = 2
g:
	n = l
	d = h
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u+-2 <= e {
		i = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34632
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34633
	if e < 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A <= e {
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32((f+13)&-2+e<<1))))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34634
	o = Fn1921(m, B, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o < 0 {
		i = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34635
	D = Fn4975(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = o + d<<3
	q = n + -1
	if q != 0 {
		n = q
		d = p
		goto h
	}
	i = p
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	m.G0 = b + 32
	return i
b:
	Fn22930(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34636
	j = Fn22911(m, 82720656)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34637
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	H = *(*int32)(unsafe.Add(a, _consts[31]))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn4976(m, j, H, r, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34638
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, j)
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
f:
	l = 1
	goto g
}
func Fn4995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, t, u, v, w, x, y, d, g, h int32
	var i, z, j, c, A, B, C, f, D, E, F, G, H, k, l, I int32
	var J, e, K, L int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l3 == n {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if base.B2i32(uint32(s+-1) < 2) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39159
	if l4 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39160
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	v = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	w = *(*int32)(unsafe.Add(a, uint32(u+t<<3)+16))
	if uint32(w+-1) < 2 {
		d = l3
		goto f
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
f:
	if l2 < l1 {
		e = -1
		goto b
	}
	g = 0
	if g < l1 {
		goto g
	}
	h = g
h:
	i = l2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39161
	if d == 0 {
		goto c
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39162
	j = -1
	c = Fn1731(m, d, z, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c < h {
		e = j
		goto b
	}
	if c <= v {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39164
	B = Fn1702(m, d, c+-1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B&64512 == 55296 {
		k = -2
		goto e
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39166
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+116))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, c+1, l3, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= -1 {
		k = -1
		goto e
	}
	e = c
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	m.G0 = b + 32
	return e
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39167
	I = Fn4671(m, l0, l1, l2, l3, l4)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		e = I
		goto b
	}
a:
	return 0
g:
	h = l1
	goto h
e:
	l = c + k
	if l1 <= l {
		i = l
		goto i
	}
	e = j
	goto b
}
func Fn5163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, q, b, r, e, j, s, t, k, c, u, v, w, l, x, y int32
	var z, f, g, d, A, B, C, D, n, E, h, F, G, H, I, J int32
	var o, K, L, N, p, O int32
	i = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 157092723818498
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36577
	if l3 == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if s != 0 {
		k = 0
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	k = t
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36579
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+116))
	l = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36580
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4898(m, l3, y, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j < 1 {
		goto c
	}
	f = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36582
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	d = Fn3618(m, g, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36585
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(D+-971) < 154 {
		h = d
		goto h
	}
	n = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	h = n
h:
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+184))
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, k, l1, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		goto d
	}
	o = f + 1
	if j == o {
		goto c
	}
	f = o
	goto g
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	m.G0 = b + 32
	return p
c:
	p = -1
	goto e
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36586
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4898(m, l3, K, -1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = l
	goto e
	goto d
}
func Fn5392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, c, e, h, o, p, q, r, s, f, t, u int32
	var v, w, x, g, y, z, A, B, C, d, D, E, F, G, H, I int32
	var i, J, K int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192895
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192896
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192897
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 == 738 {
		f = c
		goto e
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192898
	if l1 == 0 {
		goto f
	}
	g = f
g:
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if A&-2 == 738 {
		d = l1
		goto h
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = B
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192899
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192900
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = base.I32_div_s(l0-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	if D < E {
		goto i
	}
	i = c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	m.G0 = b + 32
	return 1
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
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	goto k
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192899
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192900
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192898
	if l1 != 0 {
		g = 0
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192899
	goto a
b:
	return 0
i:
	i = l1
	goto j
}
func Fn6292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, j, k, l, n, o, p, d, e, y, f, q, z int32
	var A, c, B, C, D, r, E, s, g, F, G, h, H, I, t, J int32
	var K int32
	var u, i int64
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 677763019177991
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if l1 == v {
		goto b
	}
	d = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157805
	e = Fn6741(m, l1, p, j, o, n, l, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		c = e
		goto c
	}
	q = b + 32
	u = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = u
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157806
	z = Fn6743(m, l1, e, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157807
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157808
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+212))
	r = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157809
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	g = Fn6199(m, l0, l1, c, r, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if G != 0 {
		goto d
	}
	t = g
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	m.G0 = b + 48
	return t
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157810
	h = Fn22911(m, 82799344)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157811
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn6800(m, h, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = h
	goto e
}
func Fn6345(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, h, i, u, j, k, v, l, n, w, c, x, y int32
	var z, e, A, f, B, o, C, g, D, d, E, p, F, G, H, I int32
	var J, K, L, N int32
	var q int64
	_, _, _ = r, F, H
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 777462095020037
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn1583(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181018
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	k = Fn1583(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181019
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = Fn1583(m, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181021
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181022
	z = *(*int32)(unsafe.Add(a, _consts[33]))
	e = Fn1572(m, c, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181024
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181026
	if f == o {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	g = Fn1572(m, f, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181028
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	d = Fn1572(m, g, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181029
	if d == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181030
	F = Fn1586(m, d, 32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181031
	H = Fn1572(m, d, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181032
	J = Fn1573(m, c)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = L
		m.G0 = b + 48
		return J
	}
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
func Fn6649(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var e, h, b, i, c, j, k, f, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D int32
	var E, d, g float64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 591288147640322
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137671
	E = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83119808)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137672
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137673
	d = base.F64_sub(l2, E)
	f = *(*int32)(unsafe.Add(a, _consts[35]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = f | 1
	Fn6628(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137674
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn13873(m, c, base.F64_convert_i32_s(n-o), float64(0))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137675
	Fn13873(m, c, d, float64(0))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137676
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	g = base.F64_mul(l3, float64(0.5))
	Fn13873(m, c, base.F64_add(d, base.F64_convert_i32_s(r)), g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137677
	Fn13873(m, c, d, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137678
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn13873(m, c, base.F64_convert_i32_s(u-v), l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137679
	Fn13873(m, c, float64(0), g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137680
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137681
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+120))
	m.T0[A].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = C
	m.G0 = b + 32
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
a:
	return
}
func Fn6697(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, q, r, s, e, t, f, g, u, v, w, x, c int32
	var y, h, z, A, B, C, i, j, D, E, F, G, H, d, I, k int32
	var J, K, L, N, O, P int32
	var l int64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 833193590652932
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193994
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+184))
	e = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193995
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn6693(m, l0, f, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193996
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+192))
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193998
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+120))
	m.T0[B].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193999
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn6693(m, l0, i, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 194000
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+192))
	d = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 194002
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if d == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+120))
	m.T0[L].(func(*base.Module, int32, int32))(m, d, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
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
func Fn7738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, g, p, h, q, r, s, t, c, u, i, v, w int32
	var f, x, y, z, d, A, j, B, C, D, E, e, F, k, G, H int32
	var I, J, K, L int32
	var N, O, P float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 210387
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	N = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	O = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	g = Fn13825(m, base.F64_sub(N, O))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210388
	P = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	h = Fn12063(m, P)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210389
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210390
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+192))
	c = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210391
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = Fn12395(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210393
	f = v
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+192))
	d = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210396
	j = Fn12180(m, float64(1.5))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210398
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	e = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210400
	if e == k {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+120))
	m.T0[I].(func(*base.Module, int32, int32))(m, e, g)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = K
		m.G0 = b + 32
		return
	}
a:
	return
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210395
	f = i
	goto d
}
func Fn7817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, o, p, j, e, q, r, f, s, g, t, u, k, c int32
	var v, w, x, y, h, z, A, B, d, C, D, E, F, i, G, H int32
	var I, J int32
	_, _, _ = l, x, A
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if p != 0 {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191431
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == j {
		goto b
	}
	q = Fn1708(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191432
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191434
	if g == 0 {
		goto b
	}
	t = Fn1709(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if s < t+4 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191435
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191436
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191437
	x = Fn1586(m, c, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191438
	h = Fn1572(m, c, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	A = Fn1586(m, h, 32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191441
	d = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191442
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191443
	D = Fn1709(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191444
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191445
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	F = base.I32_div_s(l2-D, int32(2))
	i = Fn7812(m, l1, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191447
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	Fn7816(m, i, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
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
func Fn7936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, r, b, s, t, c, u, j, k, v, d, w, e, x, l, n int32
	var y, o, f, z, p, A, B, g, C, D, E, h, F, G int32
	var q int64
	i = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 710293101477893
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l2 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	t = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165379
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165380
	c = Fn17649(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165381
	j = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165382
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	k = Fn18001(m, l1, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165384
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if c == 0 {
		goto b
	}
	d = Fn17680(m, c, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165385
	e = Fn17649(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165386
	l = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = Fn18003(m, l1, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165388
	if e == o {
		goto b
	}
	f = Fn17680(m, e, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165389
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	A = Fn17659(m, d, f, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = A
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165391
	if l0 == 0 {
		goto b
	}
	g = Fn17649(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165393
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	D = Fn17680(m, g, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		h = D
		goto c
	}
a:
	return 0
}
func Fn7980(m *base.Module, l0 float64) int32 {
	a := m.M
	var j, k, b, l, n, o, h, p, q, d, r, s, t, u, v, w int32
	var x, y, c, z, i, A, B, C, D, E, F, G, f, e, H, I int32
	var g, J, K, L, N, O, P, Q int32
	_ = K
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137258
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if n&1 != 0 {
		goto c
	}
	Fn4157(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137259
	h = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	p = Fn25510(m, 82571160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = Fn22907(m, p, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137260
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = Fn1980(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(d-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137261
	y = *(*int32)(unsafe.Add(a, _consts[40]))
	c = Fn2193(m, h, y, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137262
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137263
	A = *(*int32)(unsafe.Add(a, _consts[41]))
	B = Fn2169(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		f = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137265
	D = Fn1709(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn1706(m, c, 0, D+-2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137266
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	e = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137268
	g = Fn1572(m, e, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137270
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	K = Fn1586(m, g, 37)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137271
	N = Fn1573(m, e)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = P
		m.G0 = b + 32
		return N
	}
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
func Fn8034(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126407
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 82849344)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126408
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126409
	e = Fn22911(m, 82849344)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[44]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[45])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126411
	f = Fn22911(m, 82849344)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126412
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[46]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[47])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126413
	c = Fn22911(m, 82849344)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[49])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126415
	K = Fn25510(m, 82849344)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[43]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[50])) = h
		T = *(*int32)(unsafe.Add(a, _consts[45]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[47]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8274(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, e, f, s, t, u, l, c, v, g, w, x, n int32
	var d, y, z, h, A, B, i, C, j, D, o, E, F, G, H, k int32
	var I, J int32
	_ = E
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 131797
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l0 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131798
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131799
	s = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if s&1 != 0 {
		goto d
	}
	Fn4157(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131801
	u = 0
	l = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if f == u {
		goto b
	}
	c = Fn2186(m, f, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131802
	w = Fn1708(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		k = c
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 131803
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	d = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131804
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131805
	h = Fn1572(m, d, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[51]))
	i = Fn1572(m, h, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = Fn1572(m, i, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131811
	if j == o {
		goto b
	}
	E = Fn1586(m, j, 41)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131812
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	G = Fn1573(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = G
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return k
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
}
func Fn8337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, e, f, c, r, g, s, t, h, k, d, u, v int32
	var w, i, x, y, z, l, A, B, C, D, E, n, F, j, G int32
	_ = y
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95891
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95892
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95893
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95894
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95896
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	s = Fn5523(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95897
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95898
	k = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	d = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95899
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95900
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	i = Fn1572(m, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95902
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	y = Fn1572(m, i, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95903
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	l = Fn1573(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95904
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	B = Fn8458(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = B
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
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
g:
	goto b
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95893
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j != 0 {
		c = j
		goto d
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95905
	D = Fn8460(m)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		n = D
		goto f
	}
a:
	return 0
}
func Fn8418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, c, l, n, o, p, q, r, s, g, t int32
	var u, v, w, x, y, z, A, B, C, D, E, d, F, G, H, e int32
	var I, J, K int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 83190
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l1 == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83191
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	f = Fn1706(m, l1, 0, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = Fn5742(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83193
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83194
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	o = Fn1714(m, c, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	d = 89436748
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	m.G0 = b + 32
	return G
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 83200
	e = Fn22911(m, 82573472)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83201
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83202
	Fn22925(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83195
	q = *(*int32)(unsafe.Add(a, _consts[54]))
	r = Fn1714(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = 89436740
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83196
	g = 89436744
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	u = Fn1714(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83197
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	x = Fn1714(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83198
	z = *(*int32)(unsafe.Add(a, _consts[57]))
	A = Fn1714(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = 89436512
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83199
	C = *(*int32)(unsafe.Add(a, _consts[58]))
	D = Fn1714(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	d = 89436516
	goto b
}
func Fn8457(m *base.Module) int32 {
	a := m.M
	var v, w, b, x, i, y, j, c, e, d, z, A, B, k, l, C int32
	var n, D, o, p, E, q, F, f, G, g, H, r, I, J, s, t int32
	var h, K, L, u, N int32
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66563
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	i = *(*int32)(unsafe.Add(a, _consts[59]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = i | 1
	Fn8439(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[60]))
	if j != 0 {
		u = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66564
	c = 0
	e = 1
	d = Fn5108(m, c, c, c, c, c, e, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66565
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn5109(m, d, 45, 47)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66566
	Fn5109(m, d, 61, 62)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66567
	k = 1
	l = Fn5111(m, d, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66568
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = Fn5121(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66569
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = 1
	p = Fn5110(m, o, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66570
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = Fn5113(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66571
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	f = Fn5112(m, n, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66572
	g = Fn5127(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66573
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	r = Fn5133(m, f, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66574
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	J = *(*int32)(unsafe.Add(a, _consts[61]))
	s = 0
	t = -1
	h = Fn5102(m, J, s, r, s, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66575
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn5103(m, f, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = h
	u = h
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = N
	m.G0 = b + 32
	return u
a:
	return 0
}
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var e, J, K, L, N, O, P, Q int32
	_, _, _, _, _, _, _, _ = f, l, t, v, y, A, G, K
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67561
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67562
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67563
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67564
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67565
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	d = Fn15667(m, l1, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67566
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = Fn1708(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67567
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67568
	v = Fn1723(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67569
	x = *(*int32)(unsafe.Add(a, _consts[65]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67570
	A = Fn1723(m, c, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67571
	C = *(*int32)(unsafe.Add(a, _consts[66]))
	D = Fn15667(m, l1, C, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67572
	F = *(*int32)(unsafe.Add(a, _consts[67]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67573
	I = *(*int32)(unsafe.Add(a, _consts[66]))
	e = Fn15667(m, l1, I, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67574
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	K = Fn1723(m, c, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67575
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = P
		m.G0 = b + 32
		return N
	}
a:
	return 0
c:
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
func Fn9381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, b, k, c, l, n, o, p, f, d, q, r, g, s int32
	var t, u, v, w, e, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q int32
	_ = i
	h = l2
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16114
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 82910480)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16115
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if n&1 != 0 {
		goto c
	}
	Fn12398(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16117
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == p {
		goto b
	}
	q = Fn12363(m, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = Fn18204(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 42
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16119
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16120
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+96))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16121
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+96))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = P
	m.G0 = b + 32
	return c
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
func Fn9509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, f, p, q, r, c, s, t, u, v, w, g int32
	var x, d, y, z, A, B, e, C, D, E, h, F, i, G, H, I int32
	var J, j, K, L int32
	_, _ = A, D
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 157642
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157643
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[71]))
	f = Fn1716(m, l1, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == -1 {
		c = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157644
	q = Fn1703(m, l1, f+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 157645
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157646
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	t = Fn2174(m, l2, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157647
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	w = *(*int32)(unsafe.Add(a, _consts[73]))
	g = Fn2175(m, l2, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157648
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157649
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157650
	A = Fn1586(m, d, 94)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157651
	e = Fn1572(m, d, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157653
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	D = Fn1586(m, e, 36)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 157654
	h = Fn1573(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157656
	if c == i {
		goto b
	}
	G = Fn2189(m, c, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = G
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	m.G0 = b + 32
	return j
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157658
	if c == 0 {
		goto b
	}
	I = Fn1714(m, c, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = I
	goto e
}
func Fn9590(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var p, z, c, A, B, C, D, d, E, F, G, H, I, J, K, L int32
	var N, g, O, P, Q, a, q, e, r, s, t, i, j, k, u, v int32
	var R, l, S, T, U, n, V, W, X, Y, Z, aa, ab, ac int32
	var f, h, w, x, o, y float64
	p = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = p
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 177812
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, _consts[1])) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = A
	if l2 == p {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 177813
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l2
	B = *(*int32)(unsafe.Add(b, _consts[6]))
	C = *(*int32)(unsafe.Add(b, uint32(l2)))
	D = *(*int32)(unsafe.Add(b, uint32(B+C<<3)+224))
	d = m.T0[D].(func(*base.Module, int32) int32)(m, l2)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 177814
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 177815
	F = *(*int32)(unsafe.Add(b, _consts[6]))
	G = *(*int32)(unsafe.Add(b, uint32(d)))
	H = *(*int32)(unsafe.Add(b, uint32(F+G<<3)+108))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	y = float64(0)
f:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[1])) = ab
	m.G0 = c + 32
	return y
b:
	Fn22909(m)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
e:
	f = float64(0)
g:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 177816
	K = *(*int32)(unsafe.Add(b, _consts[6]))
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	N = *(*int32)(unsafe.Add(b, uint32(K+L<<3)+104))
	g = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 177819
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(b, _consts[6]))
	Q = *(*int32)(unsafe.Add(b, uint32(g)))
	a = *(*int32)(unsafe.Add(b, uint32(P+Q<<3)+16))
	q = -28
	e = -2
	r = -4
	s = -42
	t = -12
	i = -14
	j = -22
	k = -10
	u = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(q))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(e))&base.B2i32(uint32(a+-2051) < uint32(e)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(r)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(e)))&base.B2i32(uint32(a&-9+-5717) < uint32(e))&(base.B2i32(uint32(a+-5771) < uint32(s))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(t)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(i)))&(base.B2i32(uint32(a+-6901) < uint32(j))&base.B2i32(uint32(a+-6915) < uint32(k)))&(base.B2i32(uint32(a+-6925) < uint32(e))&base.B2i32(uint32(a+-6955) < uint32(q)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(e)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(k)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(u)))&(base.B2i32(uint32(a+-7377) < uint32(t))&base.B2i32(uint32(a+-7391) < uint32(r)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(k)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(j)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(s)))&(base.B2i32(uint32(a+-7717) < uint32(e))&base.B2i32(uint32(a+-7741) < uint32(j)))&(base.B2i32(uint32(a+-7797) < uint32(u))&base.B2i32(uint32(a+-7813) < uint32(i)))&(base.B2i32(uint32(a+-7817) < uint32(e))&base.B2i32(uint32(a+-7833) < uint32(i)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		l = g
		goto h
	}
	v = Fn25607(m)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	l = v
h:
	S = *(*int32)(unsafe.Add(b, _consts[6]))
	T = *(*int32)(unsafe.Add(b, uint32(l)))
	U = *(*int32)(unsafe.Add(b, uint32(S+T<<3)+152))
	n = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l, l1)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 177820
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = n
	if n == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(b, uint32(n)+8))
	if base.F64_ne(f, f) != 0 {
		x = f
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	o = h
i:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 177815
	W = *(*int32)(unsafe.Add(b, _consts[6]))
	X = *(*int32)(unsafe.Add(b, uint32(d)))
	Y = *(*int32)(unsafe.Add(b, uint32(W+X<<3)+108))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		f = o
		goto g
	}
	y = o
	goto f
d:
	o = x
	goto i
c:
	if base.F64_ge(f, h) != 0 {
		goto j
	}
	w = h
k:
	x = w
	goto d
j:
	w = f
	goto k
}
func Fn10293(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 182255
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 82953344)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182256
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[74]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 182257
	e = Fn22911(m, 82953344)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182258
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[77])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 182259
	f = Fn22911(m, 82953344)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182260
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[78]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[79])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 182261
	c = Fn22911(m, 82953344)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182262
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[80]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[81])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 182263
	K = Fn25510(m, 82953344)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[75]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[82])) = h
		T = *(*int32)(unsafe.Add(a, _consts[77]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[79]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, i, b, j, k, l, n, o, e, p, c, q, h, r, s, t int32
	var u, v, w, x, y, d, z, A, B, C, D, E, F, G, H, f int32
	var I, J int32
	_, _ = s, A
	g = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7579
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l2 == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[83]))
	l = Fn1736(m, l2, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7581
	o = *(*int32)(unsafe.Add(a, _consts[83]))
	e = Fn5759(m, l2, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	f = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 48
	return f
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7585
	d = Fn22911(m, 82962544)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7586
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	C = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 253274221445120
	Fn9313(m, d, l1, l3)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[10]))
		G = *(*int32)(unsafe.Add(a, _consts[8]))
		H = base.I32_div_s(d-G, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
		f = d
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7582
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn22911(m, 82962544)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = Fn5742(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 253274221445120
	Fn9313(m, c, l1, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	f = c
	goto b
}
func Fn10793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, f, c, u, d, v, w, x, g, y, h, i, j int32
	var z, k, l, n, A, o, B, C, D, E, p, F, G int32
	var e, q int64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124365
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l1 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124366
	if l0 == 0 {
		goto b
	}
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124367
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn10794(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124368
	d = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124370
	x = 0
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if c == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124371
	q = base.I64_div_s(e, int64(86400))
	Fn10795(m, c, d, q, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124372
	h = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = base.I32_wrap_i64(e - q*86400)
	j = base.I32_div_s(i, int32(3600))
	Fn10795(m, c, d, base.I64_extend_i32_s(j), h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124373
	k = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = i - j*3600
	n = base.I32_div_s(base.I32_extend16_s(l), int32(60))
	Fn10795(m, c, d, base.I64_extend16_s(base.I64_extend_i32_u(n)), k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124374
	o = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	Fn10795(m, c, d, base.I64_extend16_s(base.I64_extend_i32_u(l-n*60)), o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124375
	C = Fn1573(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = C
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	m.G0 = b + 32
	return p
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124376
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = E
	goto d
}
func Fn10860(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 136793
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 82988040)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136794
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[89]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[85])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 136795
	e = Fn22911(m, 82988040)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136796
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[86])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 136797
	f = Fn22911(m, 82988040)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[91]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[87])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 136799
	c = Fn22911(m, 82988040)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136800
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[92]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[88])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136801
	K = Fn25510(m, 82988040)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[85]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[93])) = h
		T = *(*int32)(unsafe.Add(a, _consts[86]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[87]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11342(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, c, p, d, q, r, s, t, u, v, w int32
	var e, f, x, g, y, z, A, B, i, C, D, E, h, F, G, H int32
	var I, J, K, L, N, O, P int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85874
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = Fn25510(m, 82509136)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82509392)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85876
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	r = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn413(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85877
	f = Fn22911(m, 82509904)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85878
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn22911(m, 82509392)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85879
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	z = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn413(m, g, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85880
	Fn419(m, f, l0, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85881
	h = Fn22911(m, 82509392)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85882
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	G = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn413(m, h, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85883
	N = Fn409(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = P
		m.G0 = b + 32
		return N
	}
a:
	return 0
}
func Fn11415(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, c, p, d, q, r, s, t, u, v, w int32
	var e, f, x, g, y, z, A, B, C, i, D, E, F, h, G, H int32
	var I, J, K, L, N, O, P, Q int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127983
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = Fn25510(m, 82509136)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127984
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82509392)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127985
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	r = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn413(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127986
	f = Fn22911(m, 82509904)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127987
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn22911(m, 82509392)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127988
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	z = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn413(m, g, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127989
	B = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn419(m, f, B, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127990
	h = Fn22911(m, 82509392)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127991
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	H = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn413(m, h, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127992
	O = Fn409(m, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = Q
		m.G0 = b + 32
		return O
	}
a:
	return 0
}
func Fn11643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, b, k, l, n, o, p, q, c, g, r, h, s, t, u int32
	var v, w, f, x, y, z, A, B, d, i, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127785
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l2 == e {
		c = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-6021) < 8 {
		c = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127786
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = Fn2844(m, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn11382(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127789
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+120))
	m.T0[v].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127790
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l3 == f {
		d = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if z&-2 == 3960 {
		d = l3
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = Fn11777(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127792
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	m.T0[F].(func(*base.Module, int32, int32))(m, c, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127793
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+200))
	m.T0[K].(func(*base.Module, int32, int32))(m, c, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127794
	N = Fn8460(m)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = P
		m.G0 = b + 32
		return N
	}
a:
	return 0
d:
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
func Fn11741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, d, r, e, s, i, t, u, j, v, w, c, x int32
	var y, f, z, g, A, B, h, k, l, C, D int32
	var n, E int64
	_ = v
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 726639747006468
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169185
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = Fn2919(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169186
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn2906(m, l1, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169188
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	i = Fn2919(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169190
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if l0 == u {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 801264803774464
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	c = Fn22911(m, 83024096)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 9999
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169192
	f = Fn11689(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169193
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169195
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	A = Fn2977(m, g, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	l = 1
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = C
	m.G0 = b + 48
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
c:
	l = 0
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169196
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == k {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if E == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn11746(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, i, o, p, q, r, d, s, t, u, v, w, f int32
	var c, x, y, z, e, A, j, B, C, D, E, F, g, G, H, I int32
	var J, h, K, L, N, O int32
	_, _, _ = k, q, G
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 186517
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	i = *(*int32)(unsafe.Add(a, _consts[99]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = i | 1
	Fn11745(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186518
	p = *(*int32)(unsafe.Add(a, _consts[100]))
	q = Fn4162(m, l0, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186519
	d = Fn22911(m, 82661232)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186520
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	t = Fn25522(m, 82620832)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn3810(m, d, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186522
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == w {
		goto b
	}
	c = Fn3591(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186523
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186524
	y = Fn3592(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186525
	e = Fn3593(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186527
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = 0
	if e == j {
		g = j
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if D&-2 == 460 {
		g = e
		goto c
	}
	E = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
c:
	G = Fn3827(m, d, g, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186524
	I = Fn3592(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186528
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn22911(m, 83027816)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186529
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn11744(m, h, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = N
		m.G0 = b + 32
		return h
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
func Fn11934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, j, p, c, d, q, k, r, e, s, t, f, u int32
	var v, g, w, x, y, h, z, A, B, C, i, D, E, F, G, H int32
	_, _, _ = s, u, w
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 == l {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13031
	j = Fn11935(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13032
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13034
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if d == k {
		goto b
	}
	Fn11870(m, d, l1, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13036
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = Fn3413(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13038
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	u = Fn3413(m, f, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = y
	m.G0 = b + 32
	return l0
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13044
	i = Fn22911(m, 82572704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13045
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	E = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn1605(m, i, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13046
	Fn22925(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13041
	h = Fn22911(m, 82572704)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13042
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	A = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn1605(m, h, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13043
	Fn22925(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13040
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	w = Fn3621(m, g, j, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto f
	}
a:
	return 0
}
func Fn11962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, r, s, t, c, u, v, h, i, w, e int32
	var x, y, f, z, A, g, B, C, D, j, k, E, F, G, H, I int32
	var J, K, L int32
	var l int64
	_ = C
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190898411405317
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	d = Fn22911(m, 83036048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44448
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = Fn22911(m, 83036304)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = s + r + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h - t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44449
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	i = Fn1583(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44450
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	e = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	Fn1584(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44452
	f = Fn1572(m, e, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44454
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[104]))
	g = Fn1572(m, f, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44456
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	C = Fn1572(m, g, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44457
	k = Fn1573(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44458
	Fn1605(m, d, k)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[10]))
		I = *(*int32)(unsafe.Add(a, _consts[8]))
		J = base.I32_div_s(d-I, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
		K = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = K
		m.G0 = b + 48
		return d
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
}
func Fn12163(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87390
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83045288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87391
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[106])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87392
	e = Fn22911(m, 83045288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87393
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[107]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[108])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87394
	f = Fn22911(m, 83045288)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87395
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[109]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[110])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87396
	c = Fn22911(m, 83045288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87397
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[111]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[112])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87398
	K = Fn25510(m, 83045288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[106]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[113])) = h
		T = *(*int32)(unsafe.Add(a, _consts[108]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[110]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12470(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20864
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83059712)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20865
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[114])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20866
	e = Fn22911(m, 83059712)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20867
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[115]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[116])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20868
	f = Fn22911(m, 83059712)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20869
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[118])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 20870
	c = Fn22911(m, 83059712)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20871
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[120])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20872
	K = Fn25510(m, 83059712)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[114]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[121])) = h
		T = *(*int32)(unsafe.Add(a, _consts[116]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[118]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, b, r, d, s, e, f, g, h, t, u, c, v, i, w int32
	var x, j, y, z, A, B, C, k, D, E, l, F, G, H, I, J int32
	var n, o int64
	_, _, _ = z, B, G
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 408515814359045
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = Fn22911(m, 83061784)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95116
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	Fn12729(m, d, l2, h, g, f, e, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95117
	c = Fn12468(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95118
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, _consts[122]))
	if i == w {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[123]))
	if i != x {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95119
	j = Fn12517(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95121
	if l1 == 0 {
		goto b
	}
	z = Fn3413(m, l1, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95123
	B = Fn3413(m, l1, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, _consts[122]))
	if k == D {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[123]))
	if k != E {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95124
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	l = Fn12517(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95125
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	G = Fn3413(m, l1, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 48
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, v, d, c, w, e, x, i, y, f, z int32
	var g, j, A, k, B, h, C, D, l, E, F int32
	var n, o, p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[124]))
	if l0 == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[125]))
	if l0 != u {
		goto e
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32072
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32073
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != d {
		goto f
	}
	f = c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32076
	h = f
c:
	C = Fn13396(m, l1, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = C
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = E
	m.G0 = b + 32
	return l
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
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32081
	k = Fn13395(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32082
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32083
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	h = k
	goto c
e:
	z = *(*int32)(unsafe.Add(a, _consts[127]))
	if l0 != z {
		l = l1
		goto h
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32077
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32079
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto a
	}
	j = Fn13394(m, g, 700)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32080
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	h = j
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32074
	e = Fn22911(m, 83099528)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32075
	Fn13393(m, e, d, i)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = e
		goto g
	}
b:
	return 0
}
func Fn13549(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191362
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83107232)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[129])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191364
	e = Fn22911(m, 83107232)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191365
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[131])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191366
	f = Fn22911(m, 83107232)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191367
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[132]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[133])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191368
	c = Fn22911(m, 83107232)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[134]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[135])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191370
	K = Fn25510(m, 83107232)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[129]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[136])) = h
		T = *(*int32)(unsafe.Add(a, _consts[131]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[133]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13701(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var x, W, d, X, k, g, Y, y, Z, z, a, A, e, B, C, D int32
	var l, n, o, E, p, aa, ab, ac, F, G, H, ad, I, ae, q, r int32
	var h, i, af, j, ag, J, ah, K, b, L, f, N, O, P, s, t int32
	var u, Q, v, ai, aj, ak, R, S, T, al, U, am, V, an, w, ao int32
	var ap int32
	x = 0
	W = m.G0
	d = W - 32
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = x
	*(*int64)(unsafe.Add(c, uint32(d)+16)) = 212819924484098
	X = *(*int32)(unsafe.Add(c, _consts[1]))
	*(*int32)(unsafe.Add(c, _consts[1])) = d + 8
	*(*int32)(unsafe.Add(c, uint32(d)+8)) = X
	k = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = k
	if k == x {
		goto b
	}
	g = Fn3618(m, k, 0)
	c = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 49554
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = g
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(c, _consts[6]))
	Z = *(*int32)(unsafe.Add(c, uint32(g)))
	z = Z << 3
	a = *(*int32)(unsafe.Add(c, uint32(y+z)+16))
	A = -28
	e = -2
	B = -4
	C = -42
	D = -12
	l = -14
	n = -22
	o = -10
	E = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(A))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(e))&base.B2i32(uint32(a+-2051) < uint32(e)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(B)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(e)))&base.B2i32(uint32(a&-9+-5717) < uint32(e))&(base.B2i32(uint32(a+-5771) < uint32(C))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(D)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(l)))&(base.B2i32(uint32(a+-6901) < uint32(n))&base.B2i32(uint32(a+-6915) < uint32(o)))&(base.B2i32(uint32(a+-6925) < uint32(e))&base.B2i32(uint32(a+-6955) < uint32(A)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(e)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(o)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(E)))&(base.B2i32(uint32(a+-7377) < uint32(D))&base.B2i32(uint32(a+-7391) < uint32(B)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(o)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(n)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(C)))&(base.B2i32(uint32(a+-7717) < uint32(e))&base.B2i32(uint32(a+-7741) < uint32(n)))&(base.B2i32(uint32(a+-7797) < uint32(E))&base.B2i32(uint32(a+-7813) < uint32(l)))&(base.B2i32(uint32(a+-7817) < uint32(e))&base.B2i32(uint32(a+-7833) < uint32(l)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		F = g
		G = y
		H = z
		goto c
	}
	p = Fn25607(m)
	c = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(c, uint32(p)))
	ac = *(*int32)(unsafe.Add(c, _consts[6]))
	F = p
	G = ac
	H = ab << 3
c:
	ad = *(*int32)(unsafe.Add(c, uint32(G+H)+152))
	I = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, F, l1)
	c = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 49555
	q = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = q
	if q == 0 {
		goto b
	}
	r = q
	h = 1
	i = I
d:
	af = *(*int32)(unsafe.Add(c, uint32(r)+16))
	if af <= h {
		goto e
	}
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 49556
	j = Fn3618(m, r, h)
	c = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 49559
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = j
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(c, _consts[6]))
	ah = *(*int32)(unsafe.Add(c, uint32(j)))
	K = ah << 3
	b = *(*int32)(unsafe.Add(c, uint32(J+K)+16))
	L = -28
	f = -2
	N = -4
	O = -42
	P = -12
	s = -14
	t = -22
	u = -10
	Q = -20
	if base.B2i32(uint32(b+-1415) < 6894)&base.B2i32(uint32(b+-1432) < 4294967291)&(base.B2i32(uint32(b+-1462) < uint32(L))&base.B2i32(uint32(b+-1839) < 4294966921))&(base.B2i32(uint32(b+-1843) < uint32(f))&base.B2i32(uint32(b+-2051) < uint32(f)))&(base.B2i32(uint32(b+-2183) < 4294967166)&base.B2i32(uint32(b+-3705) < 4294965776))&(base.B2i32(uint32(b+-3769) < 4294967234)&base.B2i32(uint32(b+-4049) < 4294967018))&(base.B2i32(uint32(b+-4371) < 4294966976)&base.B2i32(uint32(b+-4381) < uint32(N)))&(base.B2i32(uint32(b+-4719) < 4294966960)&base.B2i32(uint32(b+-4865) < 4294967152))&(base.B2i32(uint32(b+-4875) < 4294967288)&base.B2i32(uint32(b+-5019) < 4294967154))&(base.B2i32(uint32(b+-5109) < 4294967208)&base.B2i32(uint32(b+-5607) < 4294966800))&(base.B2i32(uint32(b+-5703) < 4294967202)&base.B2i32(uint32(b+-5711) < uint32(f)))&base.B2i32(uint32(b&-9+-5717) < uint32(f))&(base.B2i32(uint32(b+-5771) < uint32(O))&base.B2i32(uint32(b+-6061) < 4294967090))&(base.B2i32(uint32(b+-6529) < 4294966832)&base.B2i32(uint32(b+-6763) < 4294967064))&(base.B2i32(uint32(b+-6819) < 4294967246)&base.B2i32(uint32(b+-6835) < uint32(P)))&(base.B2i32(uint32(b+-6857) < 4294967278)&base.B2i32(uint32(b+-6873) < uint32(s)))&(base.B2i32(uint32(b+-6901) < uint32(t))&base.B2i32(uint32(b+-6915) < uint32(u)))&(base.B2i32(uint32(b+-6925) < uint32(f))&base.B2i32(uint32(b+-6955) < uint32(L)))&(base.B2i32(uint32(b+-7069) < 4294967226)&base.B2i32(uint32(b+-7073) < uint32(f)))&(base.B2i32(uint32(b+-7191) < 4294967180)&base.B2i32(uint32(b+-7203) < uint32(u)))&(base.B2i32(uint32(b+-7221) < 4294967280)&base.B2i32(uint32(b+-7247) < 4294967272))&(base.B2i32(uint32(b+-7341) < 4294967204)&base.B2i32(uint32(b+-7363) < uint32(Q)))&(base.B2i32(uint32(b+-7377) < uint32(P))&base.B2i32(uint32(b+-7391) < uint32(N)))&(base.B2i32(uint32(b+-7431) < 4294967258)&base.B2i32(uint32(b+-7447) < uint32(u)))&(base.B2i32(uint32(b+-7455) < 4294967290)&base.B2i32(uint32(b+-7483) < uint32(t)))&(base.B2i32(uint32(b+-7641) < 4294967140)&base.B2i32(uint32(b+-7707) < uint32(O)))&(base.B2i32(uint32(b+-7717) < uint32(f))&base.B2i32(uint32(b+-7741) < uint32(t)))&(base.B2i32(uint32(b+-7797) < uint32(Q))&base.B2i32(uint32(b+-7813) < uint32(s)))&(base.B2i32(uint32(b+-7817) < uint32(f))&base.B2i32(uint32(b+-7833) < uint32(s)))&base.B2i32(uint32(b+-8307) < 4294966824) != 0 {
		R = j
		S = J
		T = K
		goto f
	}
	v = Fn25607(m)
	c = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(c, uint32(v)))
	ak = *(*int32)(unsafe.Add(c, _consts[6]))
	R = v
	S = ak
	T = aj << 3
f:
	al = *(*int32)(unsafe.Add(c, uint32(S+T)+152))
	U = m.T0[al].(func(*base.Module, int32, int32) int32)(m, R, l1)
	c = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 49561
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = U
	if i == 0 {
		goto b
	}
	V = Fn13586(m, i, U)
	c = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = V
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 49555
	w = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = w
	if w != 0 {
		r = w
		h = h + 1
		i = V
		goto d
	}
b:
	Fn22909(m)
	c = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = *(*int32)(unsafe.Add(c, uint32(d)+8))
	*(*int32)(unsafe.Add(c, _consts[1])) = ap
	m.G0 = d + 32
	return i
a:
	return 0
}
func Fn13770(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var x, W, d, X, k, g, Y, y, Z, z, a, A, e, B, C, D int32
	var l, n, o, E, p, aa, ab, ac, F, G, H, ad, I, ae, q, r int32
	var h, i, af, j, ag, J, ah, K, b, L, f, N, O, P, s, t int32
	var u, Q, v, ai, aj, ak, R, S, T, al, U, am, V, an, w, ao int32
	var ap int32
	x = 0
	W = m.G0
	d = W - 32
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = x
	*(*int64)(unsafe.Add(c, uint32(d)+16)) = 205312321650690
	X = *(*int32)(unsafe.Add(c, _consts[1]))
	*(*int32)(unsafe.Add(c, _consts[1])) = d + 8
	*(*int32)(unsafe.Add(c, uint32(d)+8)) = X
	k = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = k
	if k == x {
		goto b
	}
	g = Fn3618(m, k, 0)
	c = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 47806
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = g
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(c, _consts[6]))
	Z = *(*int32)(unsafe.Add(c, uint32(g)))
	z = Z << 3
	a = *(*int32)(unsafe.Add(c, uint32(y+z)+16))
	A = -28
	e = -2
	B = -4
	C = -42
	D = -12
	l = -14
	n = -22
	o = -10
	E = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(A))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(e))&base.B2i32(uint32(a+-2051) < uint32(e)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(B)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(e)))&base.B2i32(uint32(a&-9+-5717) < uint32(e))&(base.B2i32(uint32(a+-5771) < uint32(C))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(D)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(l)))&(base.B2i32(uint32(a+-6901) < uint32(n))&base.B2i32(uint32(a+-6915) < uint32(o)))&(base.B2i32(uint32(a+-6925) < uint32(e))&base.B2i32(uint32(a+-6955) < uint32(A)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(e)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(o)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(E)))&(base.B2i32(uint32(a+-7377) < uint32(D))&base.B2i32(uint32(a+-7391) < uint32(B)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(o)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(n)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(C)))&(base.B2i32(uint32(a+-7717) < uint32(e))&base.B2i32(uint32(a+-7741) < uint32(n)))&(base.B2i32(uint32(a+-7797) < uint32(E))&base.B2i32(uint32(a+-7813) < uint32(l)))&(base.B2i32(uint32(a+-7817) < uint32(e))&base.B2i32(uint32(a+-7833) < uint32(l)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		F = g
		G = y
		H = z
		goto c
	}
	p = Fn25607(m)
	c = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(c, uint32(p)))
	ac = *(*int32)(unsafe.Add(c, _consts[6]))
	F = p
	G = ac
	H = ab << 3
c:
	ad = *(*int32)(unsafe.Add(c, uint32(G+H)+152))
	I = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, F, l1)
	c = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 47807
	q = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = q
	if q == 0 {
		goto b
	}
	r = q
	h = 1
	i = I
d:
	af = *(*int32)(unsafe.Add(c, uint32(r)+16))
	if af <= h {
		goto e
	}
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 47808
	j = Fn3618(m, r, h)
	c = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 47811
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = j
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(c, _consts[6]))
	ah = *(*int32)(unsafe.Add(c, uint32(j)))
	K = ah << 3
	b = *(*int32)(unsafe.Add(c, uint32(J+K)+16))
	L = -28
	f = -2
	N = -4
	O = -42
	P = -12
	s = -14
	t = -22
	u = -10
	Q = -20
	if base.B2i32(uint32(b+-1415) < 6894)&base.B2i32(uint32(b+-1432) < 4294967291)&(base.B2i32(uint32(b+-1462) < uint32(L))&base.B2i32(uint32(b+-1839) < 4294966921))&(base.B2i32(uint32(b+-1843) < uint32(f))&base.B2i32(uint32(b+-2051) < uint32(f)))&(base.B2i32(uint32(b+-2183) < 4294967166)&base.B2i32(uint32(b+-3705) < 4294965776))&(base.B2i32(uint32(b+-3769) < 4294967234)&base.B2i32(uint32(b+-4049) < 4294967018))&(base.B2i32(uint32(b+-4371) < 4294966976)&base.B2i32(uint32(b+-4381) < uint32(N)))&(base.B2i32(uint32(b+-4719) < 4294966960)&base.B2i32(uint32(b+-4865) < 4294967152))&(base.B2i32(uint32(b+-4875) < 4294967288)&base.B2i32(uint32(b+-5019) < 4294967154))&(base.B2i32(uint32(b+-5109) < 4294967208)&base.B2i32(uint32(b+-5607) < 4294966800))&(base.B2i32(uint32(b+-5703) < 4294967202)&base.B2i32(uint32(b+-5711) < uint32(f)))&base.B2i32(uint32(b&-9+-5717) < uint32(f))&(base.B2i32(uint32(b+-5771) < uint32(O))&base.B2i32(uint32(b+-6061) < 4294967090))&(base.B2i32(uint32(b+-6529) < 4294966832)&base.B2i32(uint32(b+-6763) < 4294967064))&(base.B2i32(uint32(b+-6819) < 4294967246)&base.B2i32(uint32(b+-6835) < uint32(P)))&(base.B2i32(uint32(b+-6857) < 4294967278)&base.B2i32(uint32(b+-6873) < uint32(s)))&(base.B2i32(uint32(b+-6901) < uint32(t))&base.B2i32(uint32(b+-6915) < uint32(u)))&(base.B2i32(uint32(b+-6925) < uint32(f))&base.B2i32(uint32(b+-6955) < uint32(L)))&(base.B2i32(uint32(b+-7069) < 4294967226)&base.B2i32(uint32(b+-7073) < uint32(f)))&(base.B2i32(uint32(b+-7191) < 4294967180)&base.B2i32(uint32(b+-7203) < uint32(u)))&(base.B2i32(uint32(b+-7221) < 4294967280)&base.B2i32(uint32(b+-7247) < 4294967272))&(base.B2i32(uint32(b+-7341) < 4294967204)&base.B2i32(uint32(b+-7363) < uint32(Q)))&(base.B2i32(uint32(b+-7377) < uint32(P))&base.B2i32(uint32(b+-7391) < uint32(N)))&(base.B2i32(uint32(b+-7431) < 4294967258)&base.B2i32(uint32(b+-7447) < uint32(u)))&(base.B2i32(uint32(b+-7455) < 4294967290)&base.B2i32(uint32(b+-7483) < uint32(t)))&(base.B2i32(uint32(b+-7641) < 4294967140)&base.B2i32(uint32(b+-7707) < uint32(O)))&(base.B2i32(uint32(b+-7717) < uint32(f))&base.B2i32(uint32(b+-7741) < uint32(t)))&(base.B2i32(uint32(b+-7797) < uint32(Q))&base.B2i32(uint32(b+-7813) < uint32(s)))&(base.B2i32(uint32(b+-7817) < uint32(f))&base.B2i32(uint32(b+-7833) < uint32(s)))&base.B2i32(uint32(b+-8307) < 4294966824) != 0 {
		R = j
		S = J
		T = K
		goto f
	}
	v = Fn25607(m)
	c = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(c, uint32(v)))
	ak = *(*int32)(unsafe.Add(c, _consts[6]))
	R = v
	S = ak
	T = aj << 3
f:
	al = *(*int32)(unsafe.Add(c, uint32(S+T)+152))
	U = m.T0[al].(func(*base.Module, int32, int32) int32)(m, R, l1)
	c = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 47813
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = U
	if i == 0 {
		goto b
	}
	V = Fn13584(m, i, U)
	c = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = V
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 47807
	w = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = w
	if w != 0 {
		r = w
		h = h + 1
		i = V
		goto d
	}
b:
	Fn22909(m)
	c = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = *(*int32)(unsafe.Add(c, uint32(d)+8))
	*(*int32)(unsafe.Add(c, _consts[1])) = ap
	m.G0 = d + 32
	return i
a:
	return 0
}
func Fn13885(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var h, i, b, e, j, k, c, l, n, o, p, q, r, s, t, u int32
	var v, w, f, g, d, x, y, z, A int32
	var B, C, D, E, F, G, H, I float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if k != 0 {
		goto b
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto c
	}
	f = e
	g = l0
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return g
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
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87840
	d = Fn22911(m, 82587408)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87842
	Fn22925(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87829
	c = Fn12007(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87830
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87831
	Fn12013(m, c, l1, float64(0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87832
	B = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn12015(m, c, base.F64_sub(B, l1), float64(0))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87833
	C = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn12015(m, c, C, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87834
	D = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	E = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn12015(m, c, D, base.F64_sub(E, l1))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87835
	F = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	G = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn12015(m, c, base.F64_sub(F, l1), G)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87836
	H = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn12015(m, c, l1, H)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87837
	I = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn12015(m, c, float64(0), base.F64_sub(I, l1))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87838
	Fn12015(m, c, float64(0), l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87839
	Fn12015(m, c, l1, float64(0))
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		f = w
		g = c
		goto d
	}
a:
	return 0
}
func Fn14287(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, y, h, i, z, j, k, A, l, n, B, o, p, C int32
	var q, r, s, D, c, E, F, d, G, e, H, t, f, I, u, g int32
	var J, v, K, L, N, O, P, Q int32
	_ = K
	w = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = 8
	*(*int32)(unsafe.Add(a, _consts[1])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if z != 0 {
		goto c
	}
	j = h
d:
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if A != 0 {
		goto e
	}
	l = 8
f:
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if B != 0 {
		goto g
	}
	o = 8
h:
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if C != 0 {
		goto i
	}
	q = 8
j:
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105788
	s = Fn1583(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105789
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	c = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105790
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn1584(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105791
	d = Fn1572(m, c, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105793
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105795
	if e == t {
		goto b
	}
	f = Fn1572(m, e, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105797
	if f == u {
		goto b
	}
	g = Fn1572(m, f, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 105799
	if g == v {
		goto b
	}
	K = Fn1572(m, g, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 105800
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = P
	m.G0 = b + 48
	return N
c:
	j = 52452
	goto d
e:
	l = 3424
	goto f
g:
	o = 1012
	goto h
i:
	q = 41108
	goto j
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
func Fn14449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, c, q, r, s, e, t, i, u, d, v, w int32
	var x, f, y, g, z, A, h, B, C, D, j, E, F, G, H, I int32
	var k int64
	_, _ = l, C
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 474172979412996
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn14323(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110403
	c = Fn14447(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110404
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110405
	r = Fn14448(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110406
	e = Fn22911(m, 83147680)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110407
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = Fn1583(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110408
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110409
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110410
	x = *(*int32)(unsafe.Add(a, _consts[138]))
	f = Fn1572(m, d, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110412
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[139]))
	h = Fn1572(m, g, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110416
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	C = Fn1572(m, h, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 110417
	j = Fn1573(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110418
	Fn1605(m, e, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 110419
	Fn22925(m, e)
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
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	m.G0 = b + 32
	return
}
func Fn14456(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114621
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83148208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[141])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114623
	e = Fn22911(m, 83148208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[142]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[143])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114625
	f = Fn22911(m, 83148208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114626
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[144]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[145])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114627
	c = Fn22911(m, 83148208)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114628
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[146]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[147])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114629
	K = Fn25510(m, 83148208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[141]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[148])) = h
		T = *(*int32)(unsafe.Add(a, _consts[143]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[145]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, p, b, i, e, f, q, o, r, s, t, u, j, v, k, l int32
	var w int32
	var x, y, z, A, B, c, C, d, g, h float64
	n = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120563
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l2 == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120564
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l1 == 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120565
	if l0 == 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	z = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	A = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120566
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120567
	if e == 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(e)+8))
	c = base.F64_mul(B, float64(0.5))
	if base.F64_le(c, float64(0)) == 0 {
		goto e
	}
	k = 0
	l = i
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return k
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
e:
	C = *(*float64)(unsafe.Add(a, uint32(e)+16))
	d = base.F64_mul(C, float64(0.5))
	if base.F64_le(d, float64(0)) != 0 {
		k = 0
		l = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120568
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	o = *(*int32)(unsafe.Add(a, _consts[149]))
	if o&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = o | 1
	Fn14369(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
f:
	g = base.F64_sub(z, y)
	h = base.F64_sub(x, A)
	s = *(*int32)(unsafe.Add(a, _consts[150]))
	if f == s {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, _consts[151]))
	if t != u {
		goto h
	}
	j = base.F64_le(base.F64_abs(h), c) & base.F64_le(base.F64_abs(g), d)
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = j
	l = v
	goto b
c:
	return 0
g:
	j = base.F64_le(base.F64_add(base.F64_div(base.F64_abs(h), c), base.F64_div(base.F64_abs(g), d)), float64(1))
	goto d
h:
	j = base.F64_le(base.F64_add(base.F64_div(base.F64_mul(h, h), base.F64_mul(c, c)), base.F64_div(base.F64_mul(g, g), base.F64_mul(d, d))), float64(1))
	goto d
}
func Fn14501(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109058
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83150008)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109059
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[152]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[153])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109060
	e = Fn22911(m, 83150008)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109061
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[154]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[155])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109062
	f = Fn22911(m, 83150008)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109063
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[156]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[157])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109064
	c = Fn22911(m, 83150008)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109065
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[158]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[159])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109066
	K = Fn25510(m, 83150008)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[153]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[160])) = h
		T = *(*int32)(unsafe.Add(a, _consts[155]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[157]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, c, B, d, e, C, D, E, F, G, H, I int32
	var J, K, L int32
	var f int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 189708705464324
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn14542(m, l0, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 45 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44171
	Fn14543(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44173
	o = Fn14542(m, l0, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if uint32(o+-58) < 4294967286 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44174
	Fn14543(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44173
	r = Fn14542(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 4294967285 < uint32(r+-58) {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44175
	t = Fn14542(m, l0, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 46 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44176
	Fn14543(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44178
	w = Fn14542(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if uint32(w+-58) < 4294967286 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44179
	Fn14543(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44178
	z = Fn14542(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 4294967285 < uint32(z+-58) {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44180
	c = Fn22911(m, 83152256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44182
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if d != 0 {
		goto g
	}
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
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = Fn1706(m, d, j, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[162]))
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = L
	m.G0 = b + 32
	return c
}
func Fn14560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, d, s, i, t, c, u, v, w, e, x int32
	var f, y, z, g, A, B, C, j, D, k, E, h, F, l, G, H int32
	var I, J, K int32
	_, _ = n, B
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40448
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = Fn14558(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40449
	d = Fn14555(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40451
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	i = Fn14556(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40452
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40453
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40454
	w = *(*int32)(unsafe.Add(a, _consts[163]))
	e = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40456
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40458
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[164]))
	g = Fn1572(m, f, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40460
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	B = Fn1572(m, g, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40461
	j = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40462
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn14555(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40463
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	h = Fn14557(m, j, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40465
	if h == l {
		goto b
	}
	Fn22925(m, h)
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
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40466
	H = Fn14563(m, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = J
		m.G0 = b + 32
		return H
	}
a:
	return 0
}
func Fn14583(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48776
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83153560)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48777
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[165]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[166])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48778
	e = Fn22911(m, 83153560)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48779
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[162])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48780
	f = Fn22911(m, 83153560)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48781
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[168]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[169])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48782
	c = Fn22911(m, 83153560)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48783
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[170]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[171])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48784
	K = Fn25510(m, 83153560)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[166]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[172])) = h
		T = *(*int32)(unsafe.Add(a, _consts[162]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[169]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, q, b, r, f, g, n, s, c, t, h, u, v, w, i, x int32
	var y, z, A, d, j, e, B, o, C, D, E, F, G, k, H, p int32
	var I, J, K int32
	var L, N float64
	l = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 535861594685443
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if f == l {
		goto b
	}
	n = Fn14742(m, f, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124767
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if g == 0 {
		goto b
	}
	c = Fn14759(m, g, n)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124769
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	L = Fn14805(m, h, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	v = Fn14718(m, L)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124772
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	N = Fn14806(m, i, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124773
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	y = Fn14718(m, N)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124774
	if c == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < 1 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124775
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	e = Fn3618(m, c, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = 0
	if e == o {
		k = o
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-1) < 2 {
		k = e
		goto c
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = F
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124778
	if j == 0 {
		goto b
	}
	Fn14726(m, j, v, y+d, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = d + 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p < I {
		d = p
		goto e
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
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
func Fn15048(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, l, b, n, c, o, p, q, r, d, s, j, t, u, v, e int32
	var w, k, x, y, z, f, A, g, B, C, D, h, E, F, G, H int32
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 234157322010626
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == i {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if o == 99 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54521
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if p == 115 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54523
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if q == 67 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54525
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if r != 83 {
		f = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54526
	d = Fn15042(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54527
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = Fn15039(m, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54529
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	u = Fn15049(m, d, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = A
	m.G0 = b + 32
	return f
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54537
	h = Fn22911(m, 82587408)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54538
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1610(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54539
	Fn22925(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54534
	g = Fn22911(m, 82587408)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54535
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1610(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54536
	Fn22925(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54530
	e = Fn15042(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54531
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	k = Fn15039(m, l0, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54533
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if e == 0 {
		goto b
	}
	y = Fn15049(m, e, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		f = y
		goto c
	}
a:
	return 0
}
func Fn15709(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, b, k, g, l, n, o, p, c, q, r, s, t, u, v int32
	var h, w, x, e, y, z, A, B, d, C, D, E, F, G, H, i int32
	var I, J int32
	_, _, _ = s, u, E
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 682221195231234
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158843
	g = Fn21045(m, l0, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 46 {
		goto c
	}
	if g != 92 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158844
	Fn21047(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158845
	o = Fn21045(m, l0, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158846
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158848
	s = Fn1586(m, c, 92)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158849
	u = Fn1586(m, c, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158850
	h = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158851
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn21047(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = h
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158855
	Fn21047(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158856
	d = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158857
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158858
	E = Fn1586(m, d, 46)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158859
	G = Fn1573(m, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		i = G
		goto e
	}
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158852
	e = Fn22911(m, 82587408)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158853
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158854
	Fn22925(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, b, F, g, G, h, o, H, I, i, J, p, K, L, N int32
	var O int32
	var P, Q, R, S, q, c, T, j, r, s, t, d, U, k, u, v float64
	var w, V, e, W, l, x, y, z, f, X, Y, n, A, B, C, Z float64
	var aa float64
	D = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168603
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	g = Fn16077(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168604
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168605
	o = Fn22911(m, 83101624)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(h)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168606
	R = *(*float64)(unsafe.Add(a, uint32(h)+24))
	S = *(*float64)(unsafe.Add(a, uint32(h)+32))
	Fn13485(m, o, base.F64_sub(P, R), base.F64_sub(Q, S))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168607
	q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	i = Fn13583(m, o, base.F64_add(base.F64_add(q, q), float64(4)), base.F64_add(q, float64(16)))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == 0 {
		goto b
	}
	c = float64(0)
	T = *(*float64)(unsafe.Add(a, uint32(g)+24))
	j = base.F64_neg(T)
	if base.F64_ne(c, c) != 0 {
		s = c
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto c
	}
	t = j
k:
	d = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(g)+32))
	k = base.F64_neg(U)
	if base.F64_ne(d, d) != 0 {
		v = d
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto d
	}
	w = k
l:
	V = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168609
	if i == 0 {
		goto b
	}
	e = float64(0)
	W = *(*float64)(unsafe.Add(a, uint32(i)+8))
	l = base.F64_sub(V, W)
	if base.F64_ne(e, e) != 0 {
		y = e
		goto i
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto e
	}
	z = l
m:
	f = float64(0)
	X = *(*float64)(unsafe.Add(a, uint32(g)+16))
	Y = *(*float64)(unsafe.Add(a, uint32(i)+16))
	n = base.F64_sub(X, Y)
	if base.F64_ne(f, f) != 0 {
		B = f
		goto j
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto f
	}
	if base.F64_ne(n, float64(0)) != 0 {
		goto f
	}
	C = n
n:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168610
	p = Fn22911(m, 83101624)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(i)+8))
	aa = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168611
	Fn13485(m, p, base.F64_add(z, base.F64_add(t, Z)), base.F64_add(C, base.F64_add(w, aa)))
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = N
		m.G0 = b + 32
		return p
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
g:
	t = s
	goto k
c:
	if base.F64_ge(c, j) != 0 {
		goto o
	}
	r = j
p:
	s = r
	goto g
o:
	r = c
	goto p
h:
	w = v
	goto l
d:
	if base.F64_ge(d, k) != 0 {
		goto q
	}
	u = k
r:
	v = u
	goto h
q:
	u = d
	goto r
i:
	z = y
	goto m
e:
	if base.F64_ge(e, l) != 0 {
		goto s
	}
	x = l
t:
	y = x
	goto i
s:
	x = e
	goto t
j:
	C = B
	goto n
f:
	if base.F64_ge(f, n) != 0 {
		goto u
	}
	A = n
v:
	B = A
	goto j
u:
	A = f
	goto v
}
func Fn16173(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188311
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83228192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[173]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[174])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188313
	e = Fn22911(m, 83228192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188314
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[175]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[176])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188315
	f = Fn22911(m, 83228192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[177]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[178])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188317
	c = Fn22911(m, 83228192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188318
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[179]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[180])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188319
	K = Fn25510(m, 83228192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[174]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[181])) = h
		T = *(*int32)(unsafe.Add(a, _consts[176]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[178]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16490(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125977
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83243608)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125978
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[142]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[182])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125979
	e = Fn22911(m, 83243608)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[183]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[184])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125981
	f = Fn22911(m, 83243608)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125982
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[185]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[186])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125983
	c = Fn22911(m, 83243608)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125984
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[144]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[187])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125985
	K = Fn25510(m, 83243608)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[182]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[188])) = h
		T = *(*int32)(unsafe.Add(a, _consts[184]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16505(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104485
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83239952)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104486
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[189]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[190])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104487
	e = Fn22911(m, 83239952)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104488
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[191]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[192])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104489
	f = Fn22911(m, 83239952)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104490
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[193]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[194])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104491
	c = Fn22911(m, 83239952)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104492
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[195]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[196])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104493
	K = Fn25510(m, 83239952)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[190]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[197])) = h
		T = *(*int32)(unsafe.Add(a, _consts[192]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[194]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16534(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104598
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83245320)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[198]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[199])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104600
	e = Fn22911(m, 83245320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[200]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[201])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104602
	f = Fn22911(m, 83245320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[202]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[203])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104604
	c = Fn22911(m, 83245320)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104605
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[204]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[205])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104606
	K = Fn25510(m, 83245320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[199]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[206])) = h
		T = *(*int32)(unsafe.Add(a, _consts[201]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[203]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, d, n, o, e, p, q, f, r, s, t, u int32
	var g, v, w, x, c, y, z, A, h, B, C, D int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60614
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l1 == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60615
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[207]))
	d = Fn15667(m, l1, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60616
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = *(*int32)(unsafe.Add(a, _consts[208]))
	e = Fn15667(m, l1, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60617
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[209]))
	f = Fn15667(m, l1, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60618
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	s = *(*int32)(unsafe.Add(a, _consts[96]))
	t = Fn2174(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	if e == 0 {
		goto e
	}
	c = 89443016
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = b + 32
	return z
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60622
	h = Fn22911(m, 82573472)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60623
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60624
	Fn22925(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
a:
	return 0
c:
	if e == 0 {
		goto g
	}
	c = 89443008
	goto b
e:
	if f != 0 {
		c = 89443020
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60619
	g = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60620
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1610(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60621
	Fn22925(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if f == 0 {
		goto f
	}
	c = 89443012
	goto b
}
func Fn16761(m *base.Module) {
	a := m.M
	var p, q, b, r, e, s, t, c, u, v, f, g, w, d, x, h int32
	var i, y, o, z, j, k, A, B, l, n, C, D, E, F int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176522
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	e = Fn16530(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176523
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176524
	c = Fn22907(m, 82492552, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176525
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == v {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176526
	if g < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= g {
		goto a
	}
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d+g<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176527
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == x {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176528
	if i < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= i {
		goto a
	}
	o = 2
	*(*int32)(unsafe.Add(a, uint32(d+i<<(uint(o)%32)))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176529
	z = 0
	j = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == z {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176530
	if k < 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176531
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == B {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176532
	if n < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+n<<2))) = 4
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = D
	m.G0 = b + 32
	return
c:
	return
a:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, d, n, o, e, p, q, f, r, s, t, u int32
	var g, v, w, x, c, y, z, A, h, B, C, D int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60885
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l1 == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60886
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[207]))
	d = Fn15667(m, l1, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60887
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = *(*int32)(unsafe.Add(a, _consts[208]))
	e = Fn15667(m, l1, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60888
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[209]))
	f = Fn15667(m, l1, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60889
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	t = Fn2174(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	if e == 0 {
		goto e
	}
	c = 89443012
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = b + 32
	return z
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60893
	h = Fn22911(m, 82573472)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60894
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60895
	Fn22925(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
a:
	return 0
c:
	if e == 0 {
		goto g
	}
	c = 89443020
	goto b
e:
	if f != 0 {
		c = 89443008
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60890
	g = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60891
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1610(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60892
	Fn22925(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if f == 0 {
		goto f
	}
	c = 89443016
	goto b
}
func Fn16770(m *base.Module) {
	a := m.M
	var p, q, b, r, e, s, t, c, u, v, f, g, w, d, x, h int32
	var i, y, o, z, j, k, A, B, l, n, C, D, E, F int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176533
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	e = Fn16530(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176534
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176535
	c = Fn22907(m, 82492552, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[211])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176536
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == v {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176537
	if g < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= g {
		goto a
	}
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d+g<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176538
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == x {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176539
	if i < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= i {
		goto a
	}
	o = 2
	*(*int32)(unsafe.Add(a, uint32(d+i<<(uint(o)%32)))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176540
	z = 0
	j = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == z {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176541
	if k < 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176542
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == B {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176543
	if n < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+n<<2))) = 4
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = D
	m.G0 = b + 32
	return
c:
	return
a:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17050(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, t, u, i, v, w, f, x, j, g, y int32
	var d, z, A, B, h, C, k, l, D, E, F, e, G, n, H, I int32
	var J, o, K, L, N, O int32
	var P float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 641668114022403
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == p {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+188))
	i = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149401
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	f = Fn17039(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149403
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if f == 0 {
		goto b
	}
	g = Fn16958(m, f, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149405
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+140))
	h = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if g == 0 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149408
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if h == k {
		goto b
	}
	l = Fn15501(m, h, P)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149409
	E = Fn25510(m, 83196568)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = Fn22907(m, E, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(e-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(n)
	o = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149410
	K = Fn15556(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = N
	m.G0 = b + 32
	return K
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
func Fn17210(m *base.Module, l0 int32) float64 {
	a := m.M
	var j, r, b, s, h, f, t, u, v, w, c, x, y, z, A, B int32
	var C, D, E, F, g, G, H, I, J, k, K, l, n, L, N, O int32
	var P, Q, R, S, T int32
	var d, U, e, o, p, i, q float64
	j = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 583746185068546
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == j {
		goto b
	}
	f = Fn4076(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135916
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+224))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135917
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135918
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	q = float64(0)
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = S
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
e:
	d = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135919
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	g = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135922
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-6385) < 2 {
		l = g
		goto h
	}
	k = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
h:
	n = Fn16440(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		goto i
	}
	e = float64(5)
j:
	if base.F64_ne(d, d) != 0 {
		p = d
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
	i = e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135918
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+108))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		d = i
		goto g
	}
	q = i
	goto f
i:
	U = *(*float64)(unsafe.Add(a, uint32(n)+24))
	e = U
	goto j
d:
	i = p
	goto k
c:
	if base.F64_ge(d, e) != 0 {
		goto l
	}
	o = e
m:
	p = o
	goto d
l:
	o = d
	goto m
}
func Fn17217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, e, u, c, i, j, k, v, w, x, y, d, z int32
	var f, A, l, B, C, D, n, E, g, h, o, F, G, p, H, I int32
	var J, K int32
	var q int64
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 649386170253317
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	e = Fn22911(m, 83285088)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151198
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151199
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = Fn16475(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	Fn17754(m, e, i, j, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151201
	x = Fn25510(m, 82583304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = Fn22907(m, x, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151202
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(d-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = Fn12483(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151205
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if g == 0 {
		goto b
	}
	o = Fn16468(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151207
	G = 0
	p = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if h == G {
		goto b
	}
	H = Fn18014(m, h, o, p, 0, e, n)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = J
		m.G0 = b + 48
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
func Fn17284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, g, c, u, v, w, e, x, k, y, l, z, h int32
	var A, B, C, d, f, i, D, E, F, n, G, o, H, I, J, j int32
	var p, K, L, N, O, P, q, Q, R, S, T, U, V int32
	_ = Q
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 649021098033155
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == r {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151113
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151114
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(v < w) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151115
	e = Fn3478(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	l = y << 3
	z = *(*int32)(unsafe.Add(a, uint32(k+l)+16))
	if 4294967247 < uint32(z+-6457) {
		d = e
		f = k
		i = l
		goto f
	}
	h = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	d = h
	f = C
	i = B << 3
f:
	D = *(*int32)(unsafe.Add(a, uint32(f+i)+16))
	if uint32(D+-6443) < 4294967292 {
		j = f
		p = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151119
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(f+E<<3)+16))
	if 4294967291 < uint32(F+-6443) {
		o = d
		goto h
	}
	n = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
h:
	Fn17284(m, o, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	j = J
	p = I << 3
g:
	K = *(*int32)(unsafe.Add(a, uint32(j+p)+16))
	if uint32(K+-6455) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151120
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(j+L<<3)+16))
	if 4294967293 < uint32(N+-6455) {
		q = d
		goto i
	}
	O = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = O
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151122
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto b
	}
	Q = Fn3413(m, l1, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151114
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S < T {
		goto e
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = U
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn17320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, r, b, h, s, e, t, u, v, i, w, c, x, f, d, y int32
	var j, z, A, B, k, C, l, n, D, E, o, F int32
	var p int64
	var G, H, q, I float64
	g = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 800324205936645
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l2 == g {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if s == 0 {
		o = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186341
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+184))
	i = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186344
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if e == 0 {
		goto b
	}
	c = Fn16958(m, e, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186345
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	d = Fn22911(m, 83039216)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186346
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if c == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)+16))
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186347
	q = float64(-0.5)
	I = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(I, base.F64_mul(G, q))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_mul(H, q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186348
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+192))
	k = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186350
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if f == l {
		goto b
	}
	Fn16971(m, f, k, 0, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = E
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 48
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
func Fn17527(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121705
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83276096)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121706
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[213]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[214])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121707
	e = Fn22911(m, 83276096)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121708
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[215]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[216])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121709
	f = Fn22911(m, 83276096)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[217]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[218])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121711
	c = Fn22911(m, 83276096)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121712
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[219]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[220])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121713
	K = Fn25510(m, 83276096)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[214]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[221])) = h
		T = *(*int32)(unsafe.Add(a, _consts[216]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[218]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, c, y, z, d, A, e, h, i, B, j, k, l int32
	var n, C, D, E, F, f, G, o, p, q, H, r, s, t, I, J int32
	var K, L, u, N, O int32
	var g int64
	var P, Q float64
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 448961521385479
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == v {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, _consts[222]))
	if y != z {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104533
	d = Fn22911(m, 83263904)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104535
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == 0 {
		goto b
	}
	i = Fn17556(m, e, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104536
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	C = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	P = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn16896(m, d, h, i, n, l, k, j, C, P, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = d
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = N
	m.G0 = b + 48
	return u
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104537
	f = Fn22911(m, 83263904)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104538
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = Fn17556(m, c, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104539
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	I = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	Q = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn16896(m, f, p, o, q, t, s, r, I, Q, J, K)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		u = f
		goto d
	}
a:
	return 0
}
func Fn17578(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 155566
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83277632)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[223]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[224])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 155568
	e = Fn22911(m, 83277632)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155569
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[225]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[226])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 155570
	f = Fn22911(m, 83277632)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155571
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[227]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[228])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 155572
	c = Fn22911(m, 83277632)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[229]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[230])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 155574
	K = Fn25510(m, 83277632)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[224]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[231])) = h
		T = *(*int32)(unsafe.Add(a, _consts[226]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[228]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17586(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104584
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83277944)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104585
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[232]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[233])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104586
	e = Fn22911(m, 83277944)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[234]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[235])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104588
	f = Fn22911(m, 83277944)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104589
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[236]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[237])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104590
	c = Fn22911(m, 83277944)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104591
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[238]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[222])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104592
	K = Fn25510(m, 83277944)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[233]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[239])) = h
		T = *(*int32)(unsafe.Add(a, _consts[235]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[237]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, b, o, p, q, g, d, r, h, s, c, t, u, v, w int32
	var e, x, y, z, A, B, f, C, D, E, F, G, H, I, J, K int32
	var i int64
	var j, k float64
	_, _ = v, y
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 760887816224772
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[240])))
	if p&1 != 0 {
		goto b
	}
	Fn12095(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177159
	g = *(*int32)(unsafe.Add(a, _consts[241]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	j = float64(1)
	k = float64(5)
	d = Fn17821(m, j, k, j, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l2 == 0 {
		f = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177160
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	h = Fn1583(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177161
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177163
	v = Fn1586(m, c, 91)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177164
	e = Fn1572(m, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177166
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	y = Fn1586(m, e, 93)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177167
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = Fn1573(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177168
	Fn17500(m, l0, l1, g, d, l3, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 177169
	D = Fn17367(m, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = 0
		G = *(*int32)(unsafe.Add(a, _consts[10]))
		H = *(*int32)(unsafe.Add(a, _consts[8]))
		I = base.I32_div_s(l0-H, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = J
		m.G0 = b + 32
		return
	}
a:
	return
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
}
func Fn18316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, q, k, d, r, s, t, c, u, v, w int32
	var x, y, z, g, A, B, C, e, D, E, F, G, H, I, h, i int32
	var J, K, L, N, O, P, j, Q, R int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43226
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43228
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	p = Fn3966(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		j = l0
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43230
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == k {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+224))
	c = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43231
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43232
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		j = l0
		goto c
	}
	g = l0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43233
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+104))
	e = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43235
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43236
	if e != 0 {
		goto f
	}
	h = 0
d:
	i = Fn18008(m, g, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43232
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+108))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		g = i
		goto e
	}
	j = i
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = Q
	m.G0 = b + 32
	return j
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
a:
	return 0
f:
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-1) < 2 {
		h = e
		goto d
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
	goto d
}
func Fn18466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64) {
	a := m.M
	var o, p, b, q, d, f, r, s, c, t, e, u, v, w, g, x int32
	var y, z, A, B, h, C, D, E int32
	var F, i, j, k, l, n, G float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == o {
		goto d
	}
	F = *(*float64)(unsafe.Add(a, uint32(d)+16))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169566
	if l3 == f {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169567
	if l4 == 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169568
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	k = base.F64_sub(base.F64_sub(l5, i), F)
	r = *(*int32)(unsafe.Add(a, _consts[242]))
	if l4 == r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[243]))
	if l4 != s {
		l = float64(0)
		goto c
	}
	n = base.F64_mul(base.F64_sub(k, j), float64(0.5))
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169569
	c = Fn22911(m, 83039216)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169570
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169571
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(i, n)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169572
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169573
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+192))
	g = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169574
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169575
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+148))
	m.T0[A].(func(*base.Module, int32, int32))(m, l2, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = D
	m.G0 = b + 32
	return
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
d:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169576
	if l4 == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169577
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	Fn13466(m, l4, l1, l2, float64(5), float64(0), l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto g
c:
	n = l
	goto f
e:
	l = base.F64_sub(k, j)
	goto c
b:
	return
}
func Fn19150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, j, u, k, l, v, w, n, g, x, o, y, z int32
	var d, e, A, h, B, p, f, C, D, E, F, G, H, i, q, I int32
	var c, J, K int32
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 133265
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	j = *(*int32)(unsafe.Add(a, _consts[244]))
	if j&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[244])) = j | 1
	Fn19142(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133266
	k = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = Fn19144(m, b, k, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 133267
	w = 0
	n = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	g = Fn19144(m, b, n, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		d = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133268
	o = *(*int32)(unsafe.Add(a, _consts[247]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	y = Fn19144(m, b, o, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
e:
	if l2 == 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133270
	e = Fn3610(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133271
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133272
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if base.B2i32(h < B) == 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133273
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	f = Fn3614(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		i = p
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-1) < 2 {
		i = f
		goto c
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = G
c:
	q = Fn19150(m, l0, i, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	c = q
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	m.G0 = b + 32
	return c
a:
	return 0
f:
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
func Fn19152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, j, u, k, l, v, w, n, g, x, o, y, z int32
	var d, e, A, h, B, p, f, C, D, E, F, G, H, i, q, I int32
	var c, J, K int32
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 133254
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	j = *(*int32)(unsafe.Add(a, _consts[244]))
	if j&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[244])) = j | 1
	Fn19142(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133255
	k = *(*int32)(unsafe.Add(a, _consts[248]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = Fn19144(m, b, k, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 133256
	w = 0
	n = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	g = Fn19144(m, b, n, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		d = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133257
	o = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	y = Fn19144(m, b, o, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
e:
	if l2 == 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133259
	e = Fn3610(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133260
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133261
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if base.B2i32(h < B) == 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133262
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	f = Fn3614(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 133264
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		i = p
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-1) < 2 {
		i = f
		goto c
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = G
c:
	q = Fn19152(m, l0, i, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	c = q
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	m.G0 = b + 32
	return c
a:
	return 0
f:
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
func Fn19534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, c, r, s, d, t, u, v, w, i int32
	var x, e, y, z, A, f, B, C, D, E, F, g, j, G, H, h int32
	var I, J, K, L int32
	_, _ = v, A
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == k {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1) < 2 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28577
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28578
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28579
	d = Fn1572(m, c, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28581
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[250]))
	v = Fn1572(m, d, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28582
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28583
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn23465(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28585
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	Fn22925(m, e)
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
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28586
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[251]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(D+-1) < 2 {
		g = l1
		goto e
	}
	E = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28588
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if f == 0 {
		goto b
	}
	j = Fn12281(m, f, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28589
	H = *(*int32)(unsafe.Add(a, _consts[252]))
	h = Fn23467(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28591
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	Fn22925(m, h)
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
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	m.G0 = b + 32
	return j
}
func Fn19576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, e, w, x, j, f, y, g, z, k, A, B, l int32
	var n, c, C, D, E, o, d, F, p, h, q, r, i, G, H, s int32
	var I, J, K, L int32
	_, _ = G, I
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	e = *(*int32)(unsafe.Add(a, _consts[253]))
	if e == t {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22564
	o = e
d:
	d = Fn5062(m, o, l1, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22565
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p < 1 {
		goto e
	}
	h = (d + 15) & -4
	q = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22566
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22568
	if i == 0 {
		goto b
	}
	G = Fn3413(m, i, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = q + -1
	if s != 0 {
		h = h + 4
		q = s
		goto f
	}
e:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	K = *(*int32)(unsafe.Add(a, _consts[254]))
	m.G0 = b + 32
	return K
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22558
	w = *(*int32)(unsafe.Add(a, _consts[255]))
	x = *(*int32)(unsafe.Add(a, _consts[256]))
	j = 0
	f = Fn5117(m, w, x, 1, 3, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22559
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn5127(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22560
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	k = Fn5133(m, f, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22561
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	B = *(*int32)(unsafe.Add(a, _consts[257]))
	l = 0
	n = -1
	c = Fn5102(m, B, l, k, l, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22562
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn5103(m, f, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[253])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22564
	if c == E {
		goto b
	}
	o = c
	goto d
a:
	return 0
}
func Fn19750(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15645
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83381232)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15646
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[258]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[259])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15647
	e = Fn22911(m, 83381232)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15648
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[260]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[261])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15649
	f = Fn22911(m, 83381232)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15650
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[262]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[263])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15651
	c = Fn22911(m, 83381232)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15652
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[264]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[265])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15653
	K = Fn25510(m, 83381232)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[259]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[266])) = h
		T = *(*int32)(unsafe.Add(a, _consts[261]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[263]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn19985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, s, t, u, v, w, c, x, y int32
	var z, A, g, B, h, d, C, D, E, F, G, i, H, I, e, J int32
	var K, L, f, N, j, O, P int32
	_, _ = H, K
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13890
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l4 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13891
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+112))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13892
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	c = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l4, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13895
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967293 < uint32(A+-1777) {
		h = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
d:
	d = Fn19924(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13898
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	D = Fn1709(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn21099(m, d, 0, D, 16, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = F
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13899
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15358
	e = Fn22911(m, 83387520)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	j = e
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	m.G0 = b + 48
	return j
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13900
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15358
	f = Fn22911(m, 83387520)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
		j = f
		goto f
	}
a:
	return 0
}
func Fn20226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, t, c, u, v, w, x, y, f, z int32
	var g, h, A, B, C, D, E, d, F, G, H, I, J, K, e, L int32
	var i, N, O, P, Q, j, R, S, T, U, V int32
	var k, l int64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 62989990363140
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l4 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14667
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	c = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l4, q)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14670
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-1777) {
		g = c
		goto d
	}
	f = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = f
d:
	h = Fn19924(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14671
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+100))
	d = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l4, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 14672
	if d == 0 {
		e = v
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if 4294967293 < uint32(I+-1777) {
		e = d
		goto c
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14673
	L = 0
	i = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if l2 == L {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14674
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+144))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, h, e, i, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = b + 16
	l = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14675
	R = *(*int32)(unsafe.Add(a, _consts[31]))
	S = Fn19912(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = U
	m.G0 = b + 32
	return S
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
a:
	return 0
}
func Fn20569(m *base.Module, l0 int32) float64 {
	a := m.M
	var q, r, b, s, k, e, t, u, v, w, c, x, y, z, A, B int32
	var C, D, E, F, f, G, H, I, J, l, K, n, L, N, O, P int32
	var Q, R, S int32
	var d, g, o, p, h, i, T, j float64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110249
	e = Fn20566(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110251
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+224))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110252
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110253
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		i = float64(0)
		goto g
	}
	d = float64(0)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110254
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	f = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110256
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if J&-2 == 750 {
		n = f
		goto i
	}
	l = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
i:
	g = *(*float64)(unsafe.Add(a, uint32(n)+8))
	if base.F64_ne(d, d) != 0 {
		p = d
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto c
	}
	h = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110253
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+108))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = h
		goto h
	}
	i = h
g:
	if base.F64_ne(i, float64(0)) != 0 {
		j = i
		goto e
	}
	j = float64(10)
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = R
	m.G0 = b + 32
	return j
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
f:
	T = *(*float64)(unsafe.Add(a, uint32(k)+8))
	j = T
	goto e
a:
	return float64(0)
d:
	h = p
	goto j
c:
	if base.F64_ge(d, g) != 0 {
		goto k
	}
	o = g
l:
	p = o
	goto d
k:
	o = d
	goto l
}
func Fn20604(m *base.Module, l0 int32, l1 float64, l2 int64) float64 {
	a := m.M
	var s, t, b, u, g, v, h, w, i, c, x, y, z, e, A, B int32
	var C, D, o, E, j, F, G, H, I int32
	var p, k, f, d, l, q, n, r float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 102732
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	g = Fn20583(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102733
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102735
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	p = Fn2380(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102737
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102738
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102739
	k = base.F64_convert_i64_s(l2)
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y < z {
		goto e
	}
	n = float64(0)
c:
	r = base.F64_add(base.F64_div(base.F64_sub(l1, p), k), n)
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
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
	f = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102740
	e = Fn3478(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102742
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if 4294967293 < uint32(D+-6627) {
		j = e
		goto h
	}
	o = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	j = o
h:
	d = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_le(l1, d) != 0 {
		n = f
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(j)+16))
	if base.F64_lt(l1, l) == 0 {
		goto i
	}
	r = base.F64_add(base.F64_add(f, base.F64_div(base.F64_sub(d, p), k)), base.F64_div(base.F64_mul(base.F64_sub(l1, d), float64(0.5)), base.F64_sub(l, d)))
	goto f
d:
	n = q
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102739
	q = base.F64_add(f, base.F64_sub(float64(0.5), base.F64_div(base.F64_sub(l, d), k)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F < G {
		f = q
		goto g
	}
	goto d
	goto d
}
func Fn20710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, l, b, n, o, p, q, r, s, c, t, e, u, h, v, d int32
	var w, x, y, f, z, A, B, i, C, D, E, j, F, G, H, I int32
	var J, k, K, L int32
	_ = A
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77984
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == g {
		c = g
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 == 1466 {
		c = l1
		goto c
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77985
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77986
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	t = *(*int32)(unsafe.Add(a, _consts[268]))
	e = Fn15667(m, l3, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77987
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77988
	h = Fn20624(m, c, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77989
	d = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77990
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77991
	y = *(*int32)(unsafe.Add(a, _consts[269]))
	f = Fn1572(m, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77993
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	A = Fn1572(m, f, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77994
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn1573(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77995
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	D = Fn8458(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = D
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	m.G0 = b + 32
	return k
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
d:
	j = 0
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77996
	I = Fn8460(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = I
	goto e
}
func Fn20780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, p, q, c, r, e, s, t, u, v int32
	var w, f, g, x, y, z, A, B, h, i, C, D, E, F, G, H int32
	var I, J int32
	d = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 78507
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == d {
		c = d
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 1466 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78508
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78509
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	r = *(*int32)(unsafe.Add(a, _consts[270]))
	e = Fn15667(m, l3, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[271]))
	u = Fn1736(m, t, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78512
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[272]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == w {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 98629
e:
	G = Fn8460(m)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = I
		m.G0 = b + 48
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78514
	B = 0
	h = *(*int32)(unsafe.Add(a, _consts[273]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == B {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 98629
	goto e
}
func Fn20847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, e, q, r, s, t, g, u, v, w int32
	var d, x, y, f, z, A, B, C, h, i, D, E, F, G, H, j int32
	var I, J int32
	_, _, _ = k, s, B
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89728
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89729
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89730
	e = Fn1572(m, c, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89732
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[274]))
	s = Fn1572(m, e, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89733
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89734
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = Fn15667(m, l1, g, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89736
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89738
	f = Fn1572(m, d, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[275]))
	B = Fn1572(m, f, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89741
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn1573(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89742
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	E = Fn15667(m, l1, i, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89743
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	G = Fn20720(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		j = h
		goto d
	}
c:
	j = 1
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return j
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
func Fn20879(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var r, s, b, t, c, u, v, w, g, x, y, z, l, n, h, i int32
	var A, o, p, j, f, k, B, C, D, q, E, F int32
	var G, H, I, d, J, e float64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if u != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180580
	if c == 0 {
		goto b
	}
	G = Fn20568(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180581
	Fn20880(m, l0, l1, G, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180583
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	H = Fn20569(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180584
	Fn20880(m, l0, l1, H, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = E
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180586
	if c == 0 {
		goto b
	}
	I = Fn20568(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = base.F64_ceil(I)
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto e
	}
	h = base.I32_trunc_sat_f64_s(d)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180588
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	J = Fn20569(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = base.F64_floor(J)
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto g
	}
	j = base.I32_trunc_sat_f64_s(e)
h:
	if j < h {
		goto c
	}
	f = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180589
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	C = base.I32_rem_s(f, B)
	if C != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180590
	Fn20880(m, l0, l1, base.F64_convert_i32_s(f), l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	q = f + 1
	if q <= j {
		f = q
		goto i
	}
	goto c
a:
	return
e:
	if base.F64_gt(d, float64(0)) != 0 {
		goto k
	}
	l = -2147483648
l:
	if base.F64_ne(d, d) != 0 {
		goto m
	}
	n = l
n:
	h = n
	goto f
k:
	l = 2147483647
	goto l
m:
	n = 0
	goto n
g:
	if base.F64_gt(e, float64(0)) != 0 {
		goto o
	}
	o = -2147483648
p:
	if base.F64_ne(e, e) != 0 {
		goto q
	}
	p = o
r:
	j = p
	goto h
o:
	o = 2147483647
	goto p
q:
	p = 0
	goto r
}
func Fn20900(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var k, l, b, n, g, h, o, e, p, d, q, c, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E int32
	var i, f, j float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 180097
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l3 == k {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180098
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	e = Fn20479(m, l3, h, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180100
	if e == 0 {
		goto b
	}
	d = Fn12079(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180101
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 83119808)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180102
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn13868(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180103
	Fn13873(m, c, float64(12), float64(0))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180104
	i = base.F64_add(l2, float64(-12))
	Fn13873(m, c, i, float64(0))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180105
	f = base.F64_convert_i32_s(o)
	j = base.F64_mul(f, float64(0.5))
	Fn13873(m, c, l2, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180106
	Fn13873(m, c, i, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180107
	Fn13873(m, c, float64(12), f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180108
	Fn13873(m, c, float64(0), j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180110
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+120))
	m.T0[B].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = D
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
func Fn20919(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var i, j, b, k, c, l, n, o, p, d, q, g, r, s, t, u int32
	var v, e, w, x, y, z, f, A, h, B, C, D, E, F, G, H int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 180689
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 83039216)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180690
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180691
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180692
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+192))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn13825(m, base.F64_sub(l4, l2))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+120))
	m.T0[u].(func(*base.Module, int32, int32))(m, d, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180696
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 83039216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180698
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+192))
	f = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180699
	h = Fn13861(m, base.F64_sub(l5, l3))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180701
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+120))
	m.T0[E].(func(*base.Module, int32, int32))(m, f, h)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = G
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
}
func Fn20924(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var i, q, b, r, d, e, c, s, t, u, v, w, x, y, z, f int32
	var g, j, h, A, B, C, k, l, n, D, E, F, o, p, G, H int32
	var I, J int32
	_, _ = u, B
	i = 0
	q = m.G0
	b = q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 775761287970820
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == i {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 180622
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180623
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180624
	u = Fn1982(m, c, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180625
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180627
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180628
	j = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	h = Fn12457(m, j, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 180629
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 756854841933826
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	n = Fn13355(m, l, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180631
	o = *(*int32)(unsafe.Add(a, _consts[276]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if h == E {
		goto b
	}
	G = Fn12499(m, h, n, o, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 64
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180626
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = Fn2814(m, e, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		f = y
		goto d
	}
a:
	return 0
}
func Fn20947(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, x, b, y, o, z, h, d, A, B, C, f, D, E, F, G int32
	var p, H, i, j, k, I, J, l, K, L, q, N, O, P, Q, R int32
	var r int64
	var s, c, e, t, u, v, g, w float64
	n = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 773364696219653
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180064
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	s = Fn20948(m, l0, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180066
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180067
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180068
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(B < C) == 0 {
		w = s
		goto f
	}
	c = s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180069
	f = Fn3478(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-6721) < 2 {
		i = f
		goto h
	}
	p = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	i = p
h:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180073
	if k == 0 {
		goto b
	}
	I = Fn20521(m, k, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if -1 < I {
		g = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180075
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	K = Fn20521(m, l, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 1 {
		g = c
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180076
	e = Fn20948(m, l0, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		u = c
		goto e
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	v = e
i:
	g = v
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180068
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if O < P {
		c = g
		goto g
	}
	w = g
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = Q
	m.G0 = b + 48
	return w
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
a:
	return float64(0)
e:
	v = u
	goto i
c:
	if base.F64_le(c, e) != 0 {
		goto j
	}
	t = e
k:
	u = t
	goto e
j:
	t = c
	goto k
}
func Fn21040(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, v, b, w, e, x, d, g, n, y, c, z, o, A, B, p int32
	var q, C, r, f, h, i, D, E, F, s, t, j, G, H, u, k int32
	var I, J, K int32
	l = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184283
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if l0 == l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	e = Fn1709(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e < 1 {
		k = l0
		goto c
	}
	d = 0
	g = 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184285
	n = Fn1702(m, l0, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n&-256 != 57344 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184286
	c = Fn22907(m, 82491784, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184287
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = 0
	Fn2166(m, l0, o, d, c, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184288
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= d {
		goto b
	}
	p = -2
	q = (c+13)&p + g
	C = n + 8192
	*(*uint16)(unsafe.Add(a, uint32(q+p))) = uint16(C)
	r = d + 1
	if e <= r {
		goto g
	}
	f = r
	h = q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184289
	i = Fn1702(m, l0, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i&-256 != 57344 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184290
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= f {
		goto b
	}
	s = i + 8192
j:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(s)
	t = f + 1
	if e != t {
		f = t
		h = h + 2
		goto h
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184292
	j = Fn22911(m, 82575928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184293
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1720(m, j, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = j
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return k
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
a:
	return 0
k:
	k = l0
	goto c
f:
	u = d + 1
	if e != u {
		d = u
		g = g + 2
		goto e
	}
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184291
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F <= f {
		goto b
	}
	s = i
	goto j
}
func Fn21054(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105166
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83435232)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105167
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[277]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[278])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105168
	e = Fn22911(m, 83435232)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[279]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[280])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105170
	f = Fn22911(m, 83435232)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105171
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[281]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[282])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105172
	c = Fn22911(m, 83435232)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105173
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[283]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[284])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105174
	K = Fn25510(m, 83435232)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[278]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[285])) = h
		T = *(*int32)(unsafe.Add(a, _consts[280]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[282]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21120(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105556
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83438200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105557
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[277]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[286])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105558
	e = Fn22911(m, 83438200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105559
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[279]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[287])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105560
	f = Fn22911(m, 83438200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105561
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[288]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[289])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105562
	c = Fn22911(m, 83438200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[290]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[291])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105564
	K = Fn25510(m, 83438200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[286]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[292])) = h
		T = *(*int32)(unsafe.Add(a, _consts[287]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[289]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21154(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109495
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83439904)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[238]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[293])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109497
	e = Fn22911(m, 83439904)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109498
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[294]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[295])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109499
	f = Fn22911(m, 83439904)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[296]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[297])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109501
	c = Fn22911(m, 83439904)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109502
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[298]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[299])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109503
	K = Fn25510(m, 83439904)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[293]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[300])) = h
		T = *(*int32)(unsafe.Add(a, _consts[295]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[297]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, f, p, q, h, i, g, r, s, j, t int32
	var u, v, w, d, x, e, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 97966
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 83446288)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97967
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = int32(*(*uint8)(unsafe.Add(a, _consts[301])))
	if p&1 != 0 {
		goto b
	}
	Fn5656(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[302]))
	i = base.B2i32(l3 != h)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97968
	g = Fn22911(m, 82840360)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97969
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn7790(m, g, base.B2i32(l3 == h), 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if f == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97970
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21286(m, c, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97971
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn9338(m, c, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97972
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 82843552)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97973
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn7875(m, e, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97975
	if d != 0 {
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
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+100))
	m.T0[D].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 97976
	Fn7880(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97977
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	G = Fn7755(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return G
}
func Fn21365(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 29287
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83449480)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29288
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[303]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[304])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 29289
	e = Fn22911(m, 83449480)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29290
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[305]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[306])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 29291
	f = Fn22911(m, 83449480)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29292
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[307]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[308])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 29293
	c = Fn22911(m, 83449480)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29294
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[309]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[310])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 29295
	K = Fn25510(m, 83449480)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[304]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[311])) = h
		T = *(*int32)(unsafe.Add(a, _consts[306]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[308]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21621(m *base.Module, l0 int32) {
	a := m.M
	var k, l, b, n, o, p, g, c, q, r, s, d, t, u, h, v int32
	var w, x, e, y, z, i, A, B, C, D, f, E, F, j, G, H int32
	var I int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if p != 0 {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94632
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto d
	}
	q = Fn3474(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94633
	f = Fn22911(m, 83454928)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94634
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	F = *(*int32)(unsafe.Add(a, _consts[313]))
	j = Fn21408(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94635
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn1605(m, f, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, f)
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
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94641
	e = Fn22911(m, 83454928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94642
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = *(*int32)(unsafe.Add(a, _consts[312]))
	i = Fn21408(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94643
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1605(m, e, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94637
	d = Fn22911(m, 83454928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94638
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	u = *(*int32)(unsafe.Add(a, _consts[314]))
	h = Fn21408(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94639
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1605(m, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
	return
}
func Fn21691(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, d, q, e, r, s, t, u, f, v, g, w int32
	var x, y, h, z, i, A, j, c, B, C, D, E, F, k, G, H int32
	var I int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193242
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn2182(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193243
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn21396(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193244
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193245
	Fn21552(m, l1, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193246
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn21553(m, l1, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193247
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn2182(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193248
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn21396(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193249
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn21552(m, l1, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193250
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	h = *(*int32)(unsafe.Add(a, _consts[315]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[315])) = h | 1
	Fn21687(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193251
	i = *(*int32)(unsafe.Add(a, _consts[316]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn21552(m, l1, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193253
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+212))
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, c, j, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193254
	k = *(*int32)(unsafe.Add(a, _consts[317]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn21552(m, l1, k)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = H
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
func Fn21884(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, t, b, u, e, v, c, w, x, y, z, A, h, i, B, j int32
	var k, l, n, C, D, o, p, f, E, d, F, G, H, I, q, J int32
	var r, K, L, s, N, O, P int32
	_, _ = C, K
	g = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 874562715648002
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn3580(m, e, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203626
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203628
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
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
d:
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if base.B2i32(A&-2 == 872) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203628
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	k = c
	l = h
	n = l0 + 20
f:
	C = Fn3486(m, k, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l1+-1 < 2 {
		goto c
	}
	o = l1 + -2
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203630
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == p {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = Fn3580(m, f, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203631
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203633
	goto b
e:
	i = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203628
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if i == 0 {
		goto b
	}
	k = i
	l = j
	n = l0 + 20
	goto f
c:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	m.G0 = b + 32
	return
h:
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if base.B2i32(I&-2 == 872) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203633
	r = d
j:
	K = Fn3486(m, r, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = o + -1
	if s != 0 {
		o = s
		goto g
	}
	goto c
i:
	q = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203633
	if q == 0 {
		goto b
	}
	r = q
	goto j
}
func Fn22383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, f, o, c, p, q, d, r, s, t, g, h, u int32
	var v, w, e, x, y, z, i, A, B, C, D int32
	var j int64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 849488696573957
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = *(*int32)(unsafe.Add(a, _consts[318]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[318])) = f | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197788
	c = Fn22911(m, 83473616)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn21882(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197790
	d = Fn22911(m, 83499360)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197791
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197792
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 == 0 {
		goto b
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197793
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= 2 {
		goto c
	}
	g = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197794
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	Fn22536(m, d, s, h, c, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197795
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn22537(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197796
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn21886(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197797
	e = Fn22911(m, 83488720)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197798
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y <= 1 {
		goto c
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197799
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn22199(m, e, z, c, i, 1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = B
		m.G0 = b + 48
		return e
	}
a:
	return 0
c:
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
}
func Fn22586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, h, i, q, r, c, s, t, u, d, v, w, x int32
	var y, f, j, k, g, l, z, A, B, C, e, D int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l1 < 128 {
		e = n
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 195160
	if base.B2i32(uint32(l1) < 32)|base.B2i32(uint32(l1+-127) < 33) != 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195161
	i = *(*int32)(unsafe.Add(a, _consts[319]))
	if i&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[319])) = i | 1
	Fn22242(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195162
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[320]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == r {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195163
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= l1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195164
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[321]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195165
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v <= l1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+l1<<2)))
	if w != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 195166
	x = int32(*(*uint8)(unsafe.Add(a, _consts[322])))
	if x&1 != 0 {
		goto h
	}
	Fn22019(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[323]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if 144 <= uint32(l1+-880) {
		goto i
	}
	g = 89448900
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 195169
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if f == 0 {
		goto c
	}
	z = Fn3383(m, f, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = base.B2i32(z == 0)
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = D
	m.G0 = b + 32
	return e
a:
	return 0
e:
	e = 0
	goto b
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
i:
	j = l1 & 2147483392
	if j == 1024 {
		g = 89448904
		goto f
	}
	if j == 7936 {
		goto j
	}
	k = 89448912
k:
	g = k
	goto f
j:
	k = 89448908
	goto k
}
func Fn22757(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, c, p, q, r, d, s, t, u int32
	var v, e, w, x, y, z, f, A, B, C, D, g, E, F, G, H int32
	var I, J, K, L, N int32
	_, _, _, _, _ = t, x, B, F, H
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206356
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206357
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206358
	r = *(*int32)(unsafe.Add(a, _consts[324]))
	d = Fn1572(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206359
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206360
	t = Fn1626(m, d, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206361
	v = *(*int32)(unsafe.Add(a, _consts[325]))
	e = Fn1572(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206362
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206363
	x = Fn1626(m, e, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206364
	z = *(*int32)(unsafe.Add(a, _consts[326]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206365
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206366
	B = Fn1626(m, f, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206367
	D = *(*int32)(unsafe.Add(a, _consts[327]))
	g = Fn1572(m, f, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206368
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206369
	F = Fn1626(m, g, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206370
	H = Fn1586(m, g, 93)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206371
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = Fn1573(m, c)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = L
		m.G0 = b + 32
		return J
	}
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
func Fn22812(m *base.Module) {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, d, r, s, t, u int32
	var v, w, e, x, y, z, A, B, C, f, D, E, F, G, H, I int32
	var g, J, K, L, N, O, P, Q int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201017
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn22911(m, 83512088)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[328]))
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[329])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201019
	d = Fn22911(m, 83512088)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[330]))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = base.I32_div_s(d-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[331])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201021
	e = Fn22911(m, 83512088)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[332]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = base.I32_div_s(e-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[333])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201023
	f = Fn22911(m, 83512088)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[334]))
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = base.I32_div_s(f-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, _consts[335])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201025
	g = Fn22911(m, 83512088)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[336]))
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[10]))
		O = *(*int32)(unsafe.Add(a, _consts[8]))
		P = base.I32_div_s(g-O, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
		*(*int32)(unsafe.Add(a, _consts[337])) = g
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
		Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = Q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn23031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var g, h, b, i, j, d, e, k, l, c, n, f, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F int64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	switch j + -115 {
	case 0:
		d = l2
		goto b
	default:
	case 4:
		goto c
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93756
	e = Fn23015(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93757
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = *(*int32)(unsafe.Add(a, _consts[338]))
	c = Fn22908(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[338]))
	if f == 0 {
		goto d
	}
	base.MemoryFill(m, c, int32(0), f)
d:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(82654792-o) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93758
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3903(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93759
	Fn3697(m, c, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93760
	Fn3695(m, c, 1, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93761
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn3695(m, c, 2, s+-1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93762
	Fn3695(m, c, 10, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93763
	Fn3695(m, c, 12, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93764
	Fn3695(m, c, 13, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93765
	Fn3695(m, c, 14, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93767
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn3904(m, c, 14, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93768
	Fn23032(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93769
	Fn23022(m, l0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93770
	F = Fn3693(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = E
	m.G0 = b + 32
	return F - base.I64_extend_i32_s(d)
c:
	d = l3 + l2
	goto b
a:
	return 0
}
func Fn23058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, v, j, c, w, x, k, y, z, A, l, d, f int32
	var h, n, B, C, o, p, D, g, i, q, E, r, e, F, G, H int32
	var I int32
	var J, K int64
	_ = w
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 65597035511809
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l1 == s {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v < 1 {
		goto e
	}
	j = (l1 + 15) & -4
	c = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15274
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 65047279697920
	k = Fn22929(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = A
	l = base.I32_div_s(k, int32(2))
	if k&1 != 0 {
		goto g
	}
	d = l
h:
	if -1 < d {
		goto i
	}
	if d == -1 {
		e = c
		goto c
	}
	f = c
	h = j + c<<2
	n = 0 - d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15276
	J = Fn23025(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15275
	if f < 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C <= f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = base.I32_wrap_i64(J)
	o = f + 1
	p = n + -1
	if 2 <= uint32(p) {
		f = o
		h = h + 4
		n = p
		goto j
	}
	e = o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15273
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e < F {
		c = e
		goto f
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 48
	return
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
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15277
	K = Fn23025(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto c
	}
	g = c
	i = j + c<<2
	q = d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15278
	if g < 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E <= g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = base.I32_wrap_i64(K)
	r = q + -1
	if r != 0 {
		g = g + 1
		i = i + 4
		q = r
		goto k
	}
	e = d + c
	goto c
g:
	d = z - l
	goto h
}
func Fn23185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, u, e, j, k, O, v, l, P, Q, w, n, c, o, R, x int32
	var S, T, y, p, z, f, q, b, U, A, B, C, D, V, E, F int32
	var W, r, G, X, Y, H, s, Z, aa, d, ab, ac, ad, ae, t, I int32
	var af, g, J, h, i, ag, ah, ai, aj, ak, K, L int64
	_ = N
	N = 0
	u = *(*int32)(unsafe.Add(a, _consts[339]))
	af = int64(*(*int32)(unsafe.Add(a, _consts[8])))
	g = base.I64_extend_i32_s(l0) - af
	J = 2048
	h = base.I64_div_s(g, J)
	e = base.I32_wrap_i64(h)
	j = u + e<<1
	i = base.I64_div_s(g+base.I64_extend_i32_s(l2), J)
	k = base.I32_wrap_i64(i)
	if h == i {
		goto b
	}
	ag = base.I64_rem_s(g, int64(2048))
	ah = int64(*(*int16)(unsafe.Add(a, uint32(j))))
	if ag+1 != ah {
		goto b
	}
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(O)
b:
	if k <= e+1 {
		goto e
	}
	v = e ^ -1 + k
	l = e<<1 + 2
f:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[339]))
	*(*uint16)(unsafe.Add(a, uint32(Q+l))) = uint16(P)
	w = v + -1
	if w != 0 {
		v = w
		l = l + 2
		goto f
	}
e:
	if h != i {
		goto g
	}
	ai = int64(*(*int16)(unsafe.Add(a, uint32(j))))
	if g-h<<11+1 != ai {
		goto h
	}
g:
	n = 0
	c = l0 + l2
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	x = o + R
	if uint32(x) <= uint32(c) {
		f = n
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 0 {
		p = c
		z = 1
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = c + T
	aj = base.I64_div_s(base.I64_extend_i32_s(y)-base.I64_extend_i32_s(o), int64(2048))
	p = y
	z = base.B2i32(aj == i)
i:
	if z == 0 {
		f = n
		goto a
	}
	if uint32(x) <= uint32(p) {
		f = n
		goto a
	}
	ak = base.I64_rem_s(base.I64_extend_i32_s(p)-base.I64_extend_i32_s(o), int64(2048))
	f = base.I32_wrap_i64(ak) + 1
a:
	*(*uint16)(unsafe.Add(a, uint32(u+k<<1))) = uint16(f)
h:
	if l2 == 0 {
		goto j
	}
	base.MemoryCopy(m, l1, l0, l2)
j:
	if l2 < 1 {
		goto k
	}
	q = 0
	b = l1
l:
	if uint32(b) < uint32(q) {
		r = q
		goto c
	}
	U = 0
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	K = base.I64_extend_i32_s(b) - base.I64_extend_i32_s(A)
	L = base.I64_div_s(K, int64(2048))
	B = base.I32_wrap_i64(K - L<<11)
	C = base.I32_wrap_i64(L)
	D = A + C<<11 + 2048
	V = *(*int32)(unsafe.Add(a, _consts[339]))
	E = V + C<<1
	F = int32(*(*int16)(unsafe.Add(a, uint32(E))))
	if F == U {
		goto m
	}
	if F+-1 <= B {
		r = D
		goto c
	}
m:
	W = B + 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(W)
	r = D
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G == 0 {
		goto n
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	H = Y + G<<3
	s = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if s == X {
		goto o
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	if Z&240 != 0 {
		goto p
	}
	d = 4
q:
	ab = base.I32_rem_u_s(d+11, d)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = (d - ab + ac*d + 18) & -8
d:
	I = b + t
	if uint32(I) < uint32(l1+l2) {
		q = r
		b = I
		goto l
	}
k:
	return
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = ae
	goto d
o:
	ad = *(*int32)(unsafe.Add(a, uint32(H)+8))
	t = ad
	goto d
p:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = aa
	goto q
}
func Fn23443(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38412
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83642112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38413
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[340]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[341])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38414
	e = Fn22911(m, 83642112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38415
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[342]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[343])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38416
	f = Fn22911(m, 83642112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[344]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[345])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38418
	c = Fn22911(m, 83642112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38419
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[346]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[347])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38420
	K = Fn25510(m, 83642112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[341]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = *(*int32)(unsafe.Add(a, _consts[8]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[348])) = h
		T = *(*int32)(unsafe.Add(a, _consts[343]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[345]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn23710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, b, p, f, g, d, c, q, r, s, t, u, v, h, i int32
	var w, x, j, k, l, y, z, A, B, n, C, D, E, F int32
	_ = r
	e = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105162274242562
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l2 == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 0 <= f+-1 {
		goto c
	}
	n = b + 8
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 24490
	C = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 104500849278976
	if l1 != C {
		D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
		E = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = E
		m.G0 = b + 48
		return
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
c:
	g = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24486
	d = g + -1
	c = Fn3618(m, l2, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24488
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 104500849278976
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	n = B
	goto d
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if base.B2i32(uint32(v+-2325) < 112) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 104500849278976
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	k = c
	l = h
i:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24489
	Fn23682(m, l0, 50, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 < d {
		g = d
		goto e
	}
	goto g
h:
	i = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 104500849278976
	if i == x {
		goto b
	}
	k = i
	l = j
	goto i
}
func Fn23845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, b, p, e, h, q, i, c, r, s, t, d, u, v, w int32
	var x, y, z, j, A, f, B, k, C, l, D, n, E, F, G, H int32
	var I int32
	_, _ = v, y
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37568
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37569
	if l2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37570
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	i = *(*int32)(unsafe.Add(a, _consts[349]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37571
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37572
	t = *(*int32)(unsafe.Add(a, _consts[350]))
	d = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37573
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37574
	v = Fn1626(m, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37575
	x = *(*int32)(unsafe.Add(a, _consts[351]))
	y = Fn1572(m, d, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37576
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37577
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f = Fn24163(m, i, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37579
	if f == k {
		goto b
	}
	Fn22925(m, f)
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
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37580
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37581
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	D = *(*int32)(unsafe.Add(a, _consts[352]))
	n = Fn23743(m, l, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37582
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	F = Fn23769(m, e, n)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = H
		m.G0 = b + 32
		return F
	}
a:
	return 0
}
func Fn24091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, f, l, n, g, o, p, q, r, s, t, u, v int32
	var w, c, x, h, d, y, z, A int32
	var B, e, C, D int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37593
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, _consts[353]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[353])) = f | 1
	Fn23996(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37594
	if l1 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= n {
		goto e
	}
	e = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37597
	C = Fn24433(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37598
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37599
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	Fn23673(m, l0, C+e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if base.B2i32(uint32(t+-2531) < 2) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37600
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if base.B2i32(uint32(w+-2531) < 2) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = l2
h:
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37603
	D = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn23669(m, l0, D*40+e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = z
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37595
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37596
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	B = Fn24433(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = B
	goto f
g:
	c = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	h = c
	goto h
}
func Fn24212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, f, t, u, v, g, c, w, x, y, h int32
	var z, i, e, A, B, d, j, C, D, E, k, F, G, H, l, n int32
	var I, J, K, L int32
	var N int64
	_ = J
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39750
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = int32(*(*uint8)(unsafe.Add(a, _consts[353])))
	if r&1 != 0 {
		goto e
	}
	Fn24110(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39751
	f = 0
	t = *(*int32)(unsafe.Add(a, _consts[354]))
	Fn24093(m, l2, f, f, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39752
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v <= 0 {
		goto c
	}
	g = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39755
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-2533) {
		i = c
		goto f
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
f:
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39756
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	N = int64(*(*int32)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39757
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39758
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn23673(m, l1, N)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39759
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39761
	if d == j {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-2533) {
		l = d
		goto d
	}
	k = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto d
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
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39762
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn3708(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	L = *(*int32)(unsafe.Add(a, _consts[254]))
	m.G0 = b + 32
	return L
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
}
func Fn24464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, h, q, c, r, s, t, e, u, v, f, w, d, x int32
	var y, i, z, g, A, B, j, C, k, l, D int32
	var n int64
	o = 0
	p = m.G0
	b = p - 64
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150482769149956
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l0 == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35038
	q = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 150379689934849
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 12
	if c == q {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35039
	if l1 == r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35040
	t = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 150379689934849
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 12
	if e == t {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if v < s {
		k = h
		l = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35042
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = Fn4073(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	d = Fn4107(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35045
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35046
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if y != 0 {
		goto f
	}
	j = 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = C
	l = j
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 64
	return l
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
	return 0
c:
	j = 0
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35048
	i = Fn4100(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 35050
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto a
	}
	A = Fn3917(m, g, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto e
	}
	goto c
	goto c
}
func Fn24498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, i, s, j, t, c, u, v, w, d, x int32
	var e, y, z, f, A, g, B, k, C, D, l, E, h, F, G, H int32
	var I, J, K int32
	_, _ = n, C
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22771
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = Fn24494(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22772
	i = Fn24488(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22773
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn1583(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22774
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22776
	w = *(*int32)(unsafe.Add(a, _consts[355]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22778
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22780
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[356]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22782
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22784
	if g == k {
		goto b
	}
	C = Fn1586(m, g, 39)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22785
	l = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22786
	h = Fn24492(m, l0, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22788
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	Fn22925(m, h)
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
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22789
	H = Fn24490(m, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = J
		m.G0 = b + 32
		return H
	}
a:
	return 0
}
func Fn24499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, i, s, j, t, c, u, v, w, d, x int32
	var e, y, z, f, A, g, B, k, C, D, l, E, h, F, G, H int32
	var I, J, K int32
	_, _ = n, C
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22790
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = Fn24495(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22791
	i = Fn24488(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22792
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn1583(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22793
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22794
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22795
	w = *(*int32)(unsafe.Add(a, _consts[355]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22799
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[356]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22803
	if g == k {
		goto b
	}
	C = Fn1586(m, g, 39)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22804
	l = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22805
	h = Fn24492(m, l0, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22807
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	Fn22925(m, h)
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
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22808
	H = Fn24490(m, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = J
		m.G0 = b + 32
		return H
	}
a:
	return 0
}
func Fn25182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, p, B, f, C, D, E, g, h, q, F, c, G, i, H int32
	var I, J, r, j, k, s, b, l, K, L, N, d, n, O, t, e int32
	var P, u, v, o, w, Q, R, x, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	switch z {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		x = -31
	}
g:
	return x
a:
	return 2
h:
	y = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = y
	return y
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = 1
	goto a
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l) < uint32(b) {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = l
	o = K
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(o) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v - b
	w = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(int64(w<<(uint(Q)%32)) + int64(R&o))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = 0
	x = w
	goto g
c:
	if uint32(c) < 3 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = c
	j = G
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(j) >> 3)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r + -3
	k = j & 7
	if k != 0 {
		goto n
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = 0
	return s
e:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = F
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = p + -1
	h = B
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(h) >> (uint(q) % 32))
	if h&q != 0 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = A
	goto b
o:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f == C {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 7
	h = D | E
	goto p
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == H {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = c | 8
	j = int32(int64(I<<(uint(c)%32)) | int64(J))
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	b = k
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = L
	n = l
q:
	if d == N {
		goto h
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	e = n + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(int64(O<<(uint(n)%32)) | int64(P))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	if uint32(e) < uint32(b) {
		d = t
		n = e
		goto q
	}
	v = e
	o = u
	goto k
}
func Fn25186(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, d, t, e, f, u, b, v, N, w, l, g, n, x, y, z int32
	var A, h, o, B, i, C, O, D, E, F, P, Q, R, p, G, j int32
	var H, S, q, I, T, r, c, J, U, V, W, X, K, s, k int32
	L = m.G0
	d = L - 16
	m.G0 = d
	t = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if e == 0 {
		k = t
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 8 <= uint32(f) {
		goto c
	}
	j = e
d:
	H = 1073741824
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = S - q
	if uint32(H) < uint32(I) {
		r = H
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = int32(uint32(T)>>3) + I
e:
	if r < j {
		goto f
	}
	c = j
g:
	if c < 1 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if J == 0 {
		K = q
		s = j
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	m.T0[J].(func(*base.Module, int32, int32, int32))(m, U, q, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = X
	s = W
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = s - c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K + c
	if s == c {
		k = 1
		goto a
	}
h:
	k = 2
a:
	m.G0 = d + 16
	return k
c:
	u = f >> 3
	if u < e {
		goto j
	}
	b = e
k:
	if b != 0 {
		goto l
	}
	v = 0
	o = f
	B = d + 8
	i = v
	C = v
m:
	if 31 < uint32(o) {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O & int32(int64(D<<(uint(o)%32))^int64(D))
n:
	if C == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto p
	}
	base.MemoryCopy(m, B, E, i)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E + i
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if F == 0 {
		p = e
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, P, d+8, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p = R
q:
	G = p - b
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = G
	if p == b {
		k = t
		goto a
	}
	j = G
	goto d
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = f
	l = d + 8
	g = b
	n = N
r:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(n)
	x = g + -1
	y = l + 1
	z = 8
	A = int32(uint32(n) >> (uint(z) % 32))
	h = w + -8
	if uint32(h) < uint32(z) {
		goto s
	}
	if g != 1 {
		w = h
		l = y
		g = x
		n = A
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	o = h
	B = y
	i = x
	C = base.B2i32(g != 1)
	goto m
j:
	b = u
	goto k
b:
	return 0
f:
	c = r
	goto g
}
func Fn25490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, f, g, d, u, L, N, h, n, O, o, v, p, c, b, i int32
	var w, P, q, r, j, x, y, z, Q, k, s, A, B, C, e, D int32
	var E, R, F, l, G, H, I, J, S, K int32
	t = 0
	f = l0 + 1280
	g = t
	d = t
e:
	u = l1 + g<<2
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1 {
		o = d
		goto a
	}
	N = g + 1
	h = 0
f:
	*(*uint8)(unsafe.Add(a, uint32(f+d+h))) = uint8(N)
	if 256 < d+h+1 {
		goto g
	}
	n = h + 1
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O <= n {
		goto h
	}
	h = n
	goto f
b:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[358])) = J
	return S
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(p)
	c = p
	b = 1
	i = p
j:
	w = b << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1612+w))) = c - i
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+c))))
	if b != P {
		k = c
		s = i
		goto c
	}
	q = c<<1 + 512
	r = c
	j = i
k:
	*(*uint16)(unsafe.Add(a, uint32(l0+q))) = uint16(j)
	x = 1
	y = r + x
	z = j + x
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r+1281))))
	if b == Q {
		q = q + 2
		r = y
		j = z
		goto k
	}
	K = 0
	if int32(uint32(j+K)>>(uint(b)%32)) == K {
		k = y
		s = z
		goto c
	}
	J = 68767698
	goto b
a:
	v = g + 1
	if v != 16 {
		g = v
		d = o
		goto e
	}
	goto i
h:
	o = d + n
	goto a
g:
	J = 68767137
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+1608)) = -1
	base.MemoryFill(m, l0, int32(255), int32(512))
	C = 1
	if k < C {
		I = C
		goto l
	}
	e = 0
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	if 9 < uint32(D) {
		goto n
	}
	E = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0+512+e<<(uint(E)%32)))))
	F = (9 - D) & 255
	l = E
o:
	*(*uint8)(unsafe.Add(a, uint32(int32(int64(l0)+int64(R<<(uint(F)%32)))+l+-1))) = uint8(e)
	if int32(uint32(l)>>(uint(F)%32)) == 0 {
		l = l + 1
		goto o
	}
n:
	G = 1
	H = e + G
	if H != k {
		e = H
		goto m
	}
	I = G
l:
	return I
c:
	*(*int32)(unsafe.Add(a, uint32(l0+1540+w))) = s << (uint(16-b) % 32)
	A = 1
	B = b + A
	if B != 17 {
		c = k
		b = B
		i = s << (uint(A) % 32)
		goto j
	}
	goto d
	goto d
}
