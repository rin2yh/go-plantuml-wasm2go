package p133

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p132"
	"math"
	"unsafe"
)

func Fn77(m *base.Module, l0 float64, l1 float64) float64 {
	var n, i, j, q, a, b, o, g, k, y, c, r, z, s, A, B float64
	var p, h, l, C, d, t, D, u, E, F, G, e, v, H, w, I float64
	var J, f float64
	var x int32
	n = math.Float64frombits(uint64(0x7ff0000000000000))
	i = base.F64_abs(l0)
	if base.F64_eq(i, n) != 0 {
		f = n
		goto a
	}
	j = base.F64_abs(l1)
	if base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		f = n
		goto a
	}
	q = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ne(l0, l0) != 0 {
		f = q
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		f = q
		goto a
	}
	x = base.F64_gt(j, i)
	if x != 0 {
		goto b
	}
	a = i
c:
	if x != 0 {
		goto d
	}
	b = j
e:
	if base.F64_eq(b, float64(0)) != 0 {
		f = a
		goto a
	}
	if base.F64_eq(base.F64_sub(a, b), a) != 0 {
		f = a
		goto a
	}
	if base.F64_gt(a, float64(9.480751908109176e+153)) == 0 {
		goto f
	}
	o = float64(4.6841138145405905e-170)
	g = base.F64_mul(a, o)
	k = base.F64_mul(b, o)
	y = Fn40(m, g, g, base.F64_mul(k, k))
	c = base.F64_sqrt(y)
	r = base.F64_mul(c, c)
	z = Fn40(m, c, c, base.F64_neg(r))
	s = base.F64_mul(g, g)
	A = Fn40(m, base.F64_neg(k), k, base.F64_sub(r, s))
	B = Fn40(m, g, g, base.F64_neg(s))
	return base.F64_div(base.F64_sub(c, base.F64_div(base.F64_sub(base.F64_add(z, A), B), base.F64_add(c, c))), o)
a:
	return f
b:
	a = j
	goto c
d:
	b = i
	goto e
f:
	if base.F64_lt(b, float64(1.4916681462400413e-154)) != 0 {
		p = float64(4.6841138145405905e-170)
		h = base.F64_div(a, p)
		l = base.F64_div(b, p)
		C = Fn40(m, h, h, base.F64_mul(l, l))
		d = base.F64_sqrt(C)
		t = base.F64_mul(d, d)
		D = Fn40(m, d, d, base.F64_neg(t))
		u = base.F64_mul(h, h)
		E = Fn40(m, base.F64_neg(l), l, base.F64_sub(t, u))
		F = Fn40(m, h, h, base.F64_neg(u))
		return base.F64_mul(base.F64_sub(d, base.F64_div(base.F64_sub(base.F64_add(D, E), F), base.F64_add(d, d))), p)
	}
	G = Fn40(m, a, a, base.F64_mul(b, b))
	e = base.F64_sqrt(G)
	v = base.F64_mul(e, e)
	H = Fn40(m, e, e, base.F64_neg(v))
	w = base.F64_mul(a, a)
	I = Fn40(m, base.F64_neg(b), b, base.F64_sub(v, w))
	J = Fn40(m, a, a, base.F64_neg(w))
	f = base.F64_sub(e, base.F64_div(base.F64_sub(base.F64_add(H, I), J), base.F64_add(e, e)))
	goto a
}
func Fn95(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, b int32
	a = 1
	if uint32(a) < uint32(l1) {
		b = l1
	} else {
		b = a
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l0
	{
		m.ExcTag = uint32(int32(0))
		m.ExcVals[0] = uint64(uint32(l0 + 8))
		m.ExcPending = 1
	}
	return
}
func Fn151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, y, j, k, l, n, z, d, A, e, B, o, p int32
	var q, r, C, c, s, f, D, g, E, F, G, t, u, H, I, h int32
	var J, i, K, L int32
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = y + -5
	k = 65535
	if j < k {
		goto g
	}
	l = k
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 1 < n {
		q = n
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174501
	Fn152(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if d|l1 == 0 {
		goto c
	}
	if d != 0 {
		q = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174502
	Fn146(m, l0, base.B2i32(l1 == 4))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174503
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if B != 0 {
		goto h
	}
	if l1 == 4 {
		goto i
	}
	o = 0
j:
	i = o
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return i
g:
	l = j
	goto b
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
	i = 0
	goto f
e:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = r
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c = q + C
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	f = s + l
	if c == r {
		goto k
	}
	if c < f {
		t = c
		u = s
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c - f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174504
	Fn146(m, l0, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174505
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if E == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	t = G
	u = F
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t-u < H+-262 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174506
	Fn146(m, l0, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174507
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if J != 0 {
		goto b
	}
	goto c
a:
	return 0
h:
	if l1 == 4 {
		goto m
	}
	p = 1
n:
	i = p
	goto f
i:
	o = 2
	goto j
m:
	p = 3
	goto n
}
func Fn184(m *base.Module) {
	a := m.M
	var w, x, b, y, c, z, A, k, d, B, e, f, l, n, o, C int32
	var p, g, D, q, E, r, h, F, i, j, s, t, u, G, v, H int32
	_ = w
	w = 0
	x = m.G0
	b = x - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 654252368199680
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	c = Fn22907(m, 82492552, 17)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 65535
	*(*int64)(unsafe.Add(a, uint32(b+136))) = 140733193404415
	*(*int64)(unsafe.Add(a, uint32(b+128))) = 35180077125631
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 8791798055935
	*(*int64)(unsafe.Add(a, uint32(b+112))) = 2194728288511
	*(*int64)(unsafe.Add(a, uint32(b+104))) = 545460846655
	*(*int64)(unsafe.Add(a, uint32(b+96))) = 133143986191
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 30064771075
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	A = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = A - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 80
	if k < 1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = B
	l = k
c:
	n = 4
	o = f + n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	p = l + -1
	if p != 0 {
		e = e + n
		f = o
		l = p
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 152331
	g = Fn22907(m, 82492552, 19)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+72))) = 15
	*(*int64)(unsafe.Add(a, uint32(b+64))) = 4294967310
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 8589934605
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 12884901900
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 17179869195
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 21474836490
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 25769803785
	q = 16
	*(*int64)(unsafe.Add(a, uint32(b+q))) = 30064771080
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18
	*(*int64)(unsafe.Add(a, uint32(b))) = 73014444048
	E = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = E - q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	if r < 1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = (g + 15) & -4
	j = F
	s = r
e:
	t = 4
	u = j + t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	v = s + -1
	if v != 0 {
		i = i + t
		j = u
		s = v
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = g
	H = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 176
	return
a:
	return
}
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, r, b, s, g, d, t, u, v, j, w, x, e, y, k, z int32
	var l, c, h, A, B, C, n, o, p, D, f, E, F, q, G, H int32
	i = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 390399642304514
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == i {
		goto b
	}
	d = Fn3477(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90898
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90899
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u < v {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90900
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if j&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = j | 1
	Fn277(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	q = x
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return q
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
	q = f
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90901
	e = Fn3478(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	l = z << 3
	c = *(*int32)(unsafe.Add(a, uint32(k+l)+16))
	if uint32(c+-4935) < 2 {
		goto c
	}
	if uint32(c+-4939) < 154 {
		goto c
	}
	if uint32(c+-5097) < 4294966722 {
		goto c
	}
	if uint32(c+-4525) < 2 {
		goto c
	}
	if uint32(c+-4531) < 40 {
		goto c
	}
	if 343 < uint32(c+-4573) {
		n = e
		o = k
		p = l
		goto i
	}
c:
	h = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	n = h
	o = C
	p = B << 3
i:
	D = *(*int32)(unsafe.Add(a, uint32(o+p)+100))
	f = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, n, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90905
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F < 0 {
		goto e
	}
	goto d
	goto d
}
func Fn505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, o, p, d, q, r, g, s, t, u, e int32
	var v, h, w, x, y, i, z, A, c, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 111179
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = f | 1
	Fn503(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111180
	o = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if o&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111181
	d = Fn22911(m, 83717064)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111182
	r = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.I32_div_s(d-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 111183
	e = Fn545(m, l1, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111185
	if e == h {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 5426 {
		c = e
		goto b
	}
	i = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto b
	}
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
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111186
	B = Fn556(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111187
	H = Fn556(m, l0, l1, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return c
}
func Fn593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, h, i, e, v, j, k, c, w, x, y int32
	var l, n, o, z, A, d, B, f, C, D, E, F, G, g, H, I int32
	var p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 513291541544964
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if t&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	if l1 != 0 {
		goto e
	}
	h = 119513
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
		goto g
	}
	i = 82524096
h:
	e = Fn22911(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 != 0 {
		goto i
	}
	j = l0
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	if l1 != 0 {
		goto k
	}
	k = 119514
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	c = Fn24742(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119515
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119516
	x = Fn24743(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119517
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119518
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = Fn582(m, l0, l1, n, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119519
	Fn24744(m, c, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 9223372034707292160
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119520
	d = Fn24743(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119521
	if d == f {
		g = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 5422 {
		g = d
		goto c
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return g
a:
	return 0
e:
	h = 119511
	goto f
g:
	i = 82523840
	goto h
i:
	j = l1
	goto j
k:
	k = 119512
	goto l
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
func Fn766(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, t, u, v, e, f, w, c, x, y, g, h, z, i int32
	var j, k, A, l, n, B, C, o, p, D, d, E, F, G, H, q int32
	var I, J, K, L, N int32
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146256
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if u&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146257
	if l0 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+416)) = -9223372030412324865
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146258
	e = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn24860(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	c = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = Fn24908(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146261
	g = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	h = Fn24810(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g < h {
		goto g
	}
	i = h
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146263
	j = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	k = Fn24810(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k < j {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146264
	n = Fn24906(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto e
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146265
	o = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn24860(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p == 0 {
		goto l
	}
	d = p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	E = Fn24810(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	Fn24926(m, d, E-G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146268
	q = Fn24906(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto m
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = K - J
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return
a:
	return
c:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = g
	goto h
i:
	l = j
	goto j
}
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, b, o, p, h, c, q, r, s, t, u, f, v, d, i int32
	var w, x, y, z, A, e, j, B, C, D, k, E, F, G, l, H int32
	var I int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120965
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l2 == g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120966
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p <= 0 {
		goto b
	}
	h = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120967
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto f
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120968
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v <= 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120969
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = 0
	if d == i {
		e = i
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 5360 {
		e = d
		goto d
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120970
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	if j&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = j | 1
	Fn820(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120972
	if e != 0 {
		goto h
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
h:
	k = Fn1247(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120973
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	F = Fn822(m, l1, f, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120974
	if F != 0 {
		goto i
	}
	l = 89435048
j:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return H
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
f:
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 5484 {
		f = c
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = t
		goto c
	}
a:
	return 0
i:
	l = 89435044
	goto j
}
func Fn1132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, p, b, q, j, k, e, f, r, s, c, t, l, u, v, w int32
	var x, y, g, z, A, n, d, B, o, C, D, E, F, G, h, H int32
	var I, J, K, L, N, O int32
	i = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147190
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l2 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147191
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j <= 0 {
		goto c
	}
	k = (l2 + 15) & -4
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if j == 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147193
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	r = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if r&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147195
	if e == 0 {
		goto b
	}
	c = Fn24729(m, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = 0
	if c == l {
		g = l
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-5333) < 2 {
		g = c
		goto d
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
d:
	z = Fn24913(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147199
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if f == n {
		goto b
	}
	d = Fn24729(m, f, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147201
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = 0
	if d == o {
		h = o
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-5333) < 2 {
		h = d
		goto e
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F
e:
	H = Fn24913(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147202
	J = Fn2054(m, z-H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return J
c:
	Fn22930(m)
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
func Fn1287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, c, s, d, t, u, v, j, e, w int32
	var x int32
	var k int64
	var y, z, A, B, C, D, E, F, f, g, h, i float64
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 657598147723269
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	q = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153110
	c = Fn22911(m, 82545344)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153111
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153112
	d = Fn22911(m, 82545344)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153113
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153114
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153115
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	if l0 == 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	z = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_sub(y, z)
	A = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	B = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_sub(A, B)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l2 == 0 {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	D = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_sub(C, D)
	E = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	F = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_sub(E, F)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	u = Fn1274(m, l0, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 3 {
		e = 0
		goto c
	}
	j = 0
	f = *(*float64)(unsafe.Add(a, uint32(d)+16))
	g = *(*float64)(unsafe.Add(a, uint32(c)+16))
	h = *(*float64)(unsafe.Add(a, uint32(d)+24))
	i = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_ge(base.F64_add(base.F64_mul(f, g), base.F64_mul(h, i)), float64(0)) == j {
		e = j
		goto c
	}
	e = base.F64_le(base.F64_add(base.F64_mul(f, f), base.F64_mul(h, h)), base.F64_add(base.F64_mul(g, g), base.F64_mul(i, i)))
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 48
	return e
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
func Fn1582(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, e, f, n, g, h, o, d, p, q, r, s, t int32
	var c, u, v, w, x, i, y, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	_, _, _, _ = j, q, w, C
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 486396456337411
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113249
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn1583(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113250
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113251
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, d, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113252
	c = Fn1572(m, d, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113253
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113254
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 32
	*(*int32)(unsafe.Add(a, _consts[0])) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 13344463388672
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+136))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, c, y, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113255
	F = Fn1572(m, c, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 113256
	H = Fn1573(m, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
	return H
}
func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, b, o, A, p, c, B, g, C, q, r, d, h, e, i int32
	var D, E, F, G, H, j, I, J, k, l, s, f, K, L, N, O int32
	var P, t, n, Q, u, v, R, w, x int32
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if A != 0 {
		w = o
		x = y
		goto e
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27540
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == p {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27543
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = B - C
	if l2 < q {
		goto f
	}
	r = q
g:
	d = l1
	h = 0
	e = c
	i = g
h:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27544
	if e == D {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, e, d, H-d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if j != -1 {
		goto i
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(J)
	u = d
	v = base.B2i32(0 < h)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = R
	x = v
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return x
d:
	u = l
	v = 1
	goto j
a:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = l2
	goto g
i:
	k = j + h
	l = j + d
	if r <= l {
		goto k
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27546
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == s {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+100))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O != 0 {
		goto b
	}
	if k <= 0 {
		goto b
	}
	goto d
c:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27543
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n != 0 {
		d = l
		h = k
		e = t
		i = n
		goto h
	}
	goto a
k:
	if 0 < k {
		goto d
	}
	goto b
	goto b
}
func Fn1730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, u, b, l, d, e, n, v, h, j, w, x, o, y, c, p int32
	var z, q, f, i, A, B, C, D, r, s, E, F, G, t, g int32
	k = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if k < l2 {
		goto f
	}
	d = k
g:
	if 65535 < l1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	n = -1
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v <= d {
		g = n
		goto a
	}
	h = d
	j = (e+13)&-2 + d<<1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 122
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w <= h {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if x == l1&65535 {
		t = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o < y {
		h = o
		j = j + 2
		goto i
	}
	g = n
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return g
f:
	d = l2
	goto g
d:
	g = t
	goto a
b:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	p = -1
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z+p <= d {
		g = p
		goto a
	}
	q = 1023
	f = d
	i = (c+13)&-2 + d<<1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= f {
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if int32(uint32(l1+983040)>>10)&q|55296 != B {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= f+1 {
		goto b
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	if l1&q|56320 == D {
		t = f
		goto d
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = -1
	s = f + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s < E+r {
		f = s
		i = i + 2
		goto j
	}
	g = r
	goto a
e:
	return 0
}
func Fn2167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, j, k, c, v, l, w, d, n, f, o, p, g, e int32
	var h, x, y, z, A, q, r, s, B, C, i, D, E int32
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l0 == l1 {
		i = t
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 70
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if c == k {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71
	if l1 == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73
	w = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if d == w {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l < n {
		goto e
	}
	f = n
f:
	if f < 1 {
		goto g
	}
	o = 13
	p = -2
	g = (d + o) & p
	e = 0
	h = (c + o) & p
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= e {
		goto c
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z <= e {
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	q = y - A
	if q != 0 {
		i = q
		goto b
	}
	r = 2
	s = e + 1
	if f != s {
		g = g + r
		e = s
		h = h + r
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = B - C
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 48
	return i
c:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = l
	goto f
d:
	return 0
}
func Fn2361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, p, q, r, i, s, t, j, k, g, F, G, u, H int32
	var v, w, I, J int32
	var e, x, y, z, A, l, n, B, c, d, C, D, f, h int64
	o = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l2+-1 < o {
		v = p
		w = o
		goto f
	}
	e = base.I64_extend_i32_u(l3)
	q = 1
	x = base.I64_extend_i32_u(int32(uint32(l3) >> (uint(q) % 32)))
	r = 15
	i = -4
	s = l2<<2 + i
	t = l2
	j = (l1+r)&i + s
	k = (l0+r)&i + s
	y = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58262
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58263
	g = t + -1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F <= g {
		goto c
	}
	z = y << 32
	A = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	l = z | A
	if -1 < z {
		goto h
	}
	n = 1
	B = int64(uint64(l) >> (uint(n) % 64))
	c = base.I64_div_u_s(B, x)
	d = (B-c*x)<<(uint(n)%64) | A&n
	if l3&q == 0 {
		D = d
		goto d
	}
	if uint64(c) <= uint64(d) {
		goto i
	}
	if uint64(e) < uint64(c-d) {
		goto j
	}
	f = e - c + d
	h = c + -1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58264
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58265
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G <= g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_wrap_i64(h)
	u = -4
	if 0 < g {
		t = g
		j = j + u
		k = k + u
		y = f
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = H
	w = base.I32_wrap_i64(f)
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return w
c:
	Fn22930(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = D
	h = c
	goto a
h:
	C = base.I64_div_u_s(l, e)
	f = l - C*e
	h = C
	goto a
i:
	D = d - c
	goto d
j:
	f = e<<1 - c + d
	h = c + -2
	goto a
e:
	return 0
}
func Fn2366(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, k, l, c, d, u, v, w, x, e, y, n, f, o int32
	var z, g, A, p, B, h, C, q, r, D int32
	var E, i, j float64
	var F int64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if s < l {
		q = k
		r = l
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 1023 < c {
		goto e
	}
	if c < 64 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21744
	d = Fn2336(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	E = Fn2367(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = E
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21747
	w = Fn22963(m, base.F64_abs(i))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = C
	r = h
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return r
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21748
	e = Fn2336(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21749
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = base.F64_add(base.F64_mul(base.F64_convert_i32_u(c+-1), float64(0.3010299956639812)), float64(1))
	if base.F64_gt(j, float64(0)) != 0 {
		goto h
	}
	n = -2147483648
i:
	if base.F64_lt(j, float64(2.147483648e+09)) != 0 {
		goto j
	}
	f = n
k:
	o = Fn2341(m, base.I64_extend_i32_s(f))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21751
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if e == 0 {
		goto b
	}
	g = Fn2368(m, e, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21752
	if g == p {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = f + base.B2i32(B != 0)
	goto g
f:
	if 1 <= c {
		goto l
	}
	i = float64(1)
	goto c
a:
	return 0
l:
	F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	i = base.F64_convert_i64_s(F)
	goto c
h:
	n = 2147483647
	goto i
j:
	f = base.I32_trunc_sat_f64_s(j)
	goto k
}
func Fn2379(m *base.Module, l0 int32) int64 {
	a := m.M
	var s, t, b, e, d, k, u, l, n, o, v, f, w, p, x, y int32
	var z, g, A, q, B, C, D, E, F, c, G, H, h, I int32
	var r, J, K, L, N, i int64
	var j float64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d < -63 {
		h = e
		i = 0
		goto c
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < k {
		o = k
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = base.F64_mul(base.F64_convert_i32_s(u+-1), float64(0.3010299956639812))
	if base.F64_gt(j, float64(0)) != 0 {
		goto g
	}
	l = -2147483648
h:
	if base.F64_lt(base.F64_abs(j), float64(2.147483648e+09)) != 0 {
		goto i
	}
	n = l
j:
	o = n + 1
f:
	if o < d {
		h = e
		i = r
		goto c
	}
	if d == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v != 0 {
		goto k
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if J != -1 {
		goto d
	}
k:
	if -1 < d {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21917
	f = Fn2336(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21918
	K = int64(*(*int32)(unsafe.Add(a, uint32(l0)+32)))
	p = Fn2341(m, 0-K)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if f == 0 {
		goto b
	}
	y = Fn2317(m, f, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21927
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	N = Fn2312(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = H
	i = N
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = h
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
g:
	l = 2147483647
	goto h
i:
	n = base.I32_trunc_sat_f64_s(j)
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21925
	E = Fn2336(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21921
	g = Fn2336(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21922
	L = int64(*(*int32)(unsafe.Add(a, uint32(l0)+32)))
	q = Fn2341(m, L)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21924
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if g == 0 {
		goto b
	}
	C = Fn2368(m, g, q)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		c = C
		goto e
	}
a:
	return 0
}
func Fn2450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, g, o, p, q, r, e, s, t, u int32
	var v, w, h, x, y, d, f, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _, _, _, _ = i, o, q, v, x, z, B, D
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36350
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36351
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36352
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36353
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	o = Fn1723(m, c, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36354
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn1586(m, c, 58)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36355
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = Fn1709(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36356
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36357
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	x = Fn1723(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36358
	z = Fn1723(m, c, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36359
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	B = Fn1586(m, c, 35)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36360
	D = Fn1723(m, c, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36361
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
func Fn2576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var p, q, b, r, c, e, j, s, l, t, u, k, v, w, x, y int32
	var n, f, o, g, z, h, i, d, A, B int32
	_ = p
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l3 <= l2 {
		goto d
	}
	if l6 <= l5 {
		goto d
	}
	c = l2
	e = l5
	j = (l4+13)&-2 + l5<<1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95521
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95522
	if l2 < 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= c {
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l1+c+12))))
	if -1 < l {
		goto g
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95523
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 8094
	k = Fn22911(m, 82604520)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	h = c
	i = e
	d = k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95526
	if l7 != 0 {
		goto h
	}
e:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l7)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l7)+16)) = h
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 48
	return d
d:
	h = l2
	i = l5
	d = 0
	goto c
i:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95524
	if l4 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95525
	if l5 < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if y <= e {
		goto a
	}
	n = 1
	f = e + n
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(l)
	o = 0
	g = c + n
	if l3 <= g {
		h = g
		i = f
		d = o
		goto c
	}
	if f < l6 {
		c = g
		e = f
		j = j + 2
		goto f
	}
	h = g
	i = f
	d = o
	goto c
b:
	return 0
}
func Fn3124(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, e, d, o, f, p, q, r, i, g, s, j int32
	var t, u, v, w, x, y, z, A, B, C, h, D, E, F, G, H int32
	_ = w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 223024766779395
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == k {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51928
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51929
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 82630408)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51930
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+20)))
	Fn3131(m, f, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51931
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == i {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51932
	w = Fn3113(m, l0, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 51933
	h = Fn22911(m, 82587408)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51934
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn1605(m, h, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51935
	Fn22925(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	goto e
a:
	return 0
}
func Fn3177(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, h, i, j, r, s, t, d, u, v, w int32
	var e, x, c, y, k, z, A, B, C, D, E, F, G, f, H, l int32
	var I, J, K, L, N, O int32
	_, _, _, _, _, _ = n, z, B, D, F, I
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 229501577461764
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if q != 0 {
		goto c
	}
	h = 8
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = Fn1583(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53436
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53437
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53438
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	e = Fn1572(m, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53440
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = Fn1572(m, e, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53441
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53442
	z = Fn1586(m, c, 44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53443
	B = Fn1626(m, c, t)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53444
	D = Fn1586(m, c, 44)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53445
	F = Fn1626(m, c, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53446
	f = Fn1572(m, c, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53448
	if f == l {
		goto b
	}
	I = Fn1586(m, f, 41)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 53449
	K = Fn1573(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return K
c:
	h = 38848
	goto d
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
func Fn3227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, b, p, c, q, r, s, i, t, u, e, v, f, j, w int32
	var k, x, d, y, z, A, g, B, C, D, l, n, E, F, G, H int32
	var I int32
	_ = C
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 240264765505540
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == h {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+116))
	i = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 55942
	e = Fn22911(m, 82620576)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55944
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	j = Fn1944(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55945
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn1583(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55946
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	d = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55947
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55948
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	g = Fn1572(m, d, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55950
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	C = Fn1572(m, g, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55951
	n = Fn1573(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55952
	Fn1605(m, e, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55953
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, e)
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
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return i
a:
	return 0
}
func Fn4363(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, b, l, f, n, o, p, g, q, r, s, c, t, u, d int32
	var e, v, w, x, y, i, z, A, B, C, j, D, E, F, G, H int32
	var I, J int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 752246342025219
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == h {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+104))
	g = m.T0[p].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175147
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		d = h
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(c+-6367) < 658 {
		goto b
	}
	if uint32(c+-7027) < 1262 {
		goto b
	}
	if uint32(c+-4351) < 2014 {
		goto b
	}
	if uint32(c+-8291) < 4294960502 {
		goto b
	}
	if uint32(c+-1507) < 2 {
		goto b
	}
	if uint32(c+-1513) < 2456 {
		goto b
	}
	if 375 < uint32(c+-3971) {
		d = g
		goto d
	}
b:
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175148
	e = Fn22911(m, 82652224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175149
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175150
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+116))
	i = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175151
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+140))
	j = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175152
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(e-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
}
func Fn4474(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, f, g, c, r, s, t, u, h, v, w, x, y, d int32
	var z, A, i, B, C, D, E, F, j, k, l, G, H, e, I, J int32
	var K, n, o, L int32
	_, _ = p, w
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		n = f
		o = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4303
	c = Fn22911(m, 82689680)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4304
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	h = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 40011915329536
	Fn4466(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	i = 2048
	B = base.I32_div_s(c-A, i)
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = base.I32_div_s(l0-E, i)
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4306
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == k {
		goto c
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(k == l))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(base.B2i32(G == l))
c:
	if j == 0 {
		goto d
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(H)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4307
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = K
	o = J
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 48
	return o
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
	return 0
}
func Fn5066(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, s, t, u, e, v, f, g, d int32
	var h, w, x, y, z, A, B, C, i, D, j, k, E, F, G, H int32
	var I, J, K, L, N, O int32
	_, _, _, _, _ = s, x, A, F, I
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2526
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2527
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2528
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = Fn1723(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2529
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2530
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	e = Fn2170(m, l0, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e < 0 {
		j = l
		goto c
	}
	f = 0
	g = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2531
	d = g + 2
	h = Fn1706(m, l0, f, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2532
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	x = Fn1723(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2533
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	A = Fn1723(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2530
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	i = Fn2170(m, l0, C, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if -1 < i {
		f = d
		g = i
		goto d
	}
	j = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2534
	k = Fn1703(m, l0, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2535
	F = Fn1723(m, c, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2536
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	I = Fn1723(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2537
	K = Fn1573(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn5190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, d, e, i, w, f, x, j, k, y, z int32
	var l, A, g, B, n, o, C, D, p, E, h, F, q, G, H, I int32
	var c, J, K int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l1 != 0 {
		goto d
	}
	c = 1
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = u + v<<3
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(e+-1023) {
		goto e
	}
	if 4294967293 < uint32(e+-1021) {
		goto f
	}
	if uint32(e+-1027) < 4294967292 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4677
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967291 < uint32(w+-1027) {
		j = l1
		goto h
	}
	f = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4678
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	j = f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4679
	k = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	y = Fn4478(m, i, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4683
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(E+-1023) {
		q = l1
		goto i
	}
	h = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4684
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto c
	}
	q = h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4685
	G = int32(*(*uint16)(unsafe.Add(a, uint32(q)+28)))
	H = Fn4477(m, p, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4680
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(A+-1021) {
		n = l1
		goto j
	}
	g = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4681
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	n = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4682
	o = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	C = Fn4478(m, l, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
	goto b
g:
	c = base.B2i32(uint32(e+-1055) < 4294967294)
	goto b
a:
	return 0
}
func Fn5217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, b, u, f, h, i, e, v, w, x, k, c, l, n, y int32
	var z, A, o, B, C, D, j, E, F, p, q, g, G, H, I, J int32
	var K, L, r, d, N, O int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4191
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if l3 == s {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if f < l1 {
		d = -1
		goto c
	}
	h = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4193
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	e = -1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = Fn1702(m, i, v+e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f-k < h {
		d = e
		goto c
	}
	c = h
	l = k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4194
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4195
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	o = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l2, c+l+-1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != w {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4196
	C = Fn5216(m, l0, l2, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4198
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	E = Fn5218(m, j, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = E + c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p <= f-q {
		c = p
		l = q
		goto f
	}
	d = e
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return d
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
d:
	d = e
	goto c
a:
	return 0
h:
	if c < 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4200
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+116))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, G+c, l2, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if !(K <= -1) {
		d = c
		goto c
	}
	r = c + 1
	if r <= f {
		h = r
		goto e
	}
	goto d
	goto d
}
func Fn5556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, f, d, r, s, t, u, c, v, h, w, x, y int32
	var z, A, B, C, D, e, E, F, G, H, i, I, j, k, g, J int32
	var K, l, L, N int32
	var n int64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 414387034652676
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if l1 == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96484
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto a
	}
	d = Fn15302(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96486
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96487
	if c == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96488
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+108))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto e
	}
	l = 1
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return l
a:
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
c:
	l = 0
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96489
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	e = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96491
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-4975) < 2 {
		j = e
		goto g
	}
	i = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 96493
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if g == 0 {
		goto a
	}
	J = Fn5557(m, g, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn5632(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, i, j, p, q, r, s, k, t, f, c, d, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, g, h, I int32
	var J, K, L, N, O, P, e, Q, R int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12486
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	if j&i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = j | 1
	Fn5513(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12487
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12488
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	k = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	f = k + -1
	if f < 0 {
		goto f
	}
	c = 0
	d = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12490
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn5636(m, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12492
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn5636(m, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto i
	}
	g = c
	h = d + -1
j:
	if g <= h {
		c = g
		d = h
		goto g
	}
f:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	e = I
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return e
a:
	return 0
d:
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
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	e = P
	goto b
i:
	if c != 0 {
		goto k
	}
	if d == f {
		e = l0
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12493
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+108))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, d+1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
	goto b
h:
	g = c + 1
	h = d
	goto j
}
func Fn5760(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, h, r, c, s, t, u, v, w, x, e, y, z int32
	var A, f, B, C, D, d, i, E, j, k, F, l, g, G, H, I int32
	var J, K, n, L, N int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12494
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = h | 1
	Fn5513(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12495
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12496
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn12495(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12497
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12498
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	n = 1
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return n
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
e:
	e = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12499
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	f = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12500
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		g = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if base.B2i32(uint32(d+-1) < 7076)&base.B2i32(uint32(d+-841) < 4294966458)&(base.B2i32(uint32(d+-964) < 4294967179)&base.B2i32(uint32(d+-3637) < 4294964629))&base.B2i32(uint32(d+-3983) < 4294966952)&(base.B2i32(uint32(d+-6483) < 4294964798)&base.B2i32(uint32(d+-7075) < 4294966706)) != 0 {
		j = f
		goto h
	}
	i = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		g = e
		goto c
	}
	j = i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12501
	k = Fn7772(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k < e {
		goto i
	}
	l = k
j:
	g = l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12498
	G = *(*int32)(unsafe.Add(a, _consts[5]))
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
		goto g
	}
	n = g
	goto f
i:
	l = e
	goto j
}
func Fn6051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, f, o, p, h, q, d, r, s, t, u, v, w int32
	var x, y, z, e, A, B, C, c, i, D, g, E, F, G, j, H int32
	var I, J, K, L, N int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 97142
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97143
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = Fn22911(m, 83433288)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97144
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn20993(m, f, p, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97145
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn12495(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 97146
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97147
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97148
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	e = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97151
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if base.B2i32(uint32(c+-1) < 7076)&base.B2i32(uint32(c+-841) < 4294966458)&(base.B2i32(uint32(c+-964) < 4294967179)&base.B2i32(uint32(c+-3637) < 4294964629))&base.B2i32(uint32(c+-3983) < 4294966952)&(base.B2i32(uint32(c+-6483) < 4294964798)&base.B2i32(uint32(c+-7075) < 4294966706)) != 0 {
		g = e
		goto e
	}
	i = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	g = i
e:
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+68))
	j = m.T0[G].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97152
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	I = Fn20994(m, f, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(K)
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
a:
	return
}
func Fn6467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, e, r, s, f, t, g, h, u int32
	var v, w, i, x, d, y, z, A, B, C, D, j, E, F, G, H int32
	var I, J, K, L, N, O int32
	_, _, _, _, _ = k, v, A, F, I
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74290
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74291
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74292
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74293
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[23]))
	e = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74295
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	f = Fn2174(m, e, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if f != 0 {
		goto c
	}
	g = 74297
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if f != 0 {
		goto e
	}
	h = 44932
f:
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74298
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	d = Fn15667(m, l2, x, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74299
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	A = Fn1723(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74301
	C = Fn1709(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = Fn1706(m, d, 1, C+-1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74302
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	F = Fn1723(m, c, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74303
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	I = Fn1723(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74304
	K = Fn1573(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
c:
	g = 74296
	goto d
e:
	h = 44928
	goto f
}
func Fn6489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, e, t, c, f, u, v, g, w, h int32
	var x, i, y, z, j, A, k, B, d, C, D, E, F, G int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 312454575816708
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72750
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
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 != 1454 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72751
	f = Fn5530(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72752
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72753
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	g = Fn15667(m, l3, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn12457(m, f, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72755
	i = Fn5530(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72756
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	z = *(*int32)(unsafe.Add(a, _consts[29]))
	j = Fn15667(m, l3, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72757
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn12457(m, i, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72758
	Fn6060(m, c, h, k, d, d, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 72759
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
	e = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72750
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	c = e
	goto e
a:
	return 0
}
func Fn6634(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var d, g, b, h, c, i, j, e, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	var B, f float64
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 591447061430274
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l0 == d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137708
	B = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83119808)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137709
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137710
	f = base.F64_sub(l2, B)
	e = *(*int32)(unsafe.Add(a, _consts[30]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = e | 1
	Fn6628(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137711
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn13873(m, c, base.F64_convert_i32_s(l-n), float64(0))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137712
	Fn13873(m, c, f, float64(0))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137713
	Fn13873(m, c, f, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137714
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn13873(m, c, base.F64_convert_i32_s(r-s), l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137715
	Fn13873(m, c, float64(0), base.F64_mul(l3, float64(0.5)))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137716
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137717
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137718
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+120))
	m.T0[x].(func(*base.Module, int32, int32))(m, l1, c)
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
func Fn6640(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var e, h, b, i, c, j, k, l, f, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z int32
	var A, g, d float64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 590901600583682
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137581
	A = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83119808)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137582
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137583
	g = float64(0)
	Fn13873(m, c, g, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137584
	d = base.F64_sub(l2, A)
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = f | 1
	Fn6628(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137585
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn13873(m, c, base.F64_add(d, base.F64_convert_i32_s(o)), float64(0))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137586
	Fn13873(m, c, d, base.F64_mul(l3, float64(0.5)))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137587
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn13873(m, c, base.F64_add(d, base.F64_convert_i32_s(r)), l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137588
	Fn13873(m, c, float64(0), l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137589
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137590
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137591
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+120))
	m.T0[w].(func(*base.Module, int32, int32))(m, l1, c)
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
func Fn6652(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var e, h, b, i, c, j, k, l, n, f, o, p, q, r, s, t int32
	var u, v, w, x, y int32
	var z, g, d float64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 590953140191234
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137593
	z = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83119808)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137595
	g = float64(0)
	Fn13873(m, c, g, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137596
	d = base.F64_sub(l2, z)
	Fn13873(m, c, d, float64(0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137597
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = f | 1
	Fn6628(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137598
	p = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn13873(m, c, base.F64_add(d, base.F64_convert_i32_s(p)), base.F64_mul(l3, float64(0.5)))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137599
	Fn13873(m, c, d, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137600
	Fn13873(m, c, float64(0), l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137601
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137602
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137603
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var e, h, b, i, c, j, k, l, n, f, o, p, q, r, s, t int32
	var u, v, w, x, y int32
	var z, g, d float64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 591395521822722
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137696
	z = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83119808)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137697
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137698
	g = float64(0)
	Fn13873(m, c, g, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137699
	d = base.F64_sub(l2, z)
	Fn13873(m, c, d, float64(0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137700
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = f | 1
	Fn6628(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137701
	p = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn13873(m, c, base.F64_add(d, base.F64_convert_i32_s(p)), base.F64_mul(l3, float64(0.5)))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137702
	Fn13873(m, c, d, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137703
	Fn13873(m, c, float64(0), l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137704
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137705
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137706
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn6673(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var e, h, b, i, c, j, k, l, f, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z int32
	var A, g, d float64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 591343982215170
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137684
	A = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 83119808)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137685
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn13868(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137686
	g = float64(0)
	Fn13873(m, c, g, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137687
	d = base.F64_sub(l2, A)
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = f | 1
	Fn6628(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137688
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn13873(m, c, base.F64_add(d, base.F64_convert_i32_s(o)), float64(0))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137689
	Fn13873(m, c, d, base.F64_mul(l3, float64(0.5)))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137690
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn13873(m, c, base.F64_add(d, base.F64_convert_i32_s(r)), l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137691
	Fn13873(m, c, float64(0), l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137692
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137693
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137694
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+120))
	m.T0[w].(func(*base.Module, int32, int32))(m, l1, c)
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
func Fn6895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var j, k, b, l, c, n, o, p, q, g, r, h, s, t, u, v int32
	var w, x, d, y, i, z, A, B, C, D, e, E, F, G, H, I int32
	var f, J, K, L, N int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189320
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = Fn4163(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-5259) < 2 {
		h = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
d:
	s = Fn9669(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189324
	d = Fn4163(m, l8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189325
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = 0
	if d == i {
		e = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-862) < 26 {
		e = d
		goto c
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
c:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189326
	f = Fn22911(m, 82573472)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189328
	Fn22925(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6999(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, d, r, s, t, c, u, h, v, w, x, e, y int32
	var z, A, B, i, C, g, D, j, k, E, f, F, l, G, n, H int32
	var I, J int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 833464173592579
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == o {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+204))
	c = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194057
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194058
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	e = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194060
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	i = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194061
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	g = Fn6906(m, c, h, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194062
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn6598(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194064
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if g == 0 {
		goto b
	}
	f = Fn6901(m, g, j, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194066
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn6911(m, f, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194067
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn6911(m, f, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return f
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
func Fn7235(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, g, h, q, r, d, s, t, u, i, v int32
	var w, x, e, y, z, A, j, B, C, D, f, E, F, G, k, H int32
	var I, J, K, L int32
	_, _, _ = w, C, I
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 201136
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	c = Fn22911(m, 82648584)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201138
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn7236(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201139
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn3470(m, c, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201141
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	i = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201142
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201143
	w = Fn3482(m, c, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201145
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+224))
	j = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	C = Fn3482(m, c, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201147
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+224))
	k = m.T0[G].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 201148
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	I = Fn3482(m, c, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return c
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
func Fn7378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, p, d, q, e, r, s, t, f, u int32
	var g, v, w, x, h, y, i, z, A, B, C int32
	var D, E, F, G, H, I, J, K float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 824968728281091
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+228))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192080
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192082
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+152))
	h = m.T0[x].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192083
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192084
	if h == 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192085
	if d == 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192086
	F = *(*float64)(unsafe.Add(a, uint32(d)+16))
	G = Fn2114(m, D, E)
	a = m.M
	H = Fn2114(m, G, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192087
	i = Fn22911(m, 83101624)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(h)+8))
	J = *(*float64)(unsafe.Add(a, uint32(f)+8))
	K = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192088
	Fn13485(m, i, base.F64_add(I, base.F64_add(K, J)), H)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return i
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
func Fn7462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, d, q, r, s, e, t, u, v, w int32
	var g, x, h, i, y, z, A, B, j, C, D, f, E, F, G, H int32
	_, _, _ = k, y, C
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 187423
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187424
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187426
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l2 == 0 {
		goto b
	}
	d = Fn3477(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187427
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187428
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(r < s) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187429
	e = Fn3478(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187431
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-6769) < 2 {
		h = e
		goto e
	}
	g = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187433
	i = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == 0 {
		goto b
	}
	y = Fn3413(m, c, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187428
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A < B {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 187434
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187436
	j = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if c == 0 {
		goto b
	}
	C = Fn3413(m, c, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 187437
	f = Fn22911(m, 82809968)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187438
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn7061(m, f, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 32
		return f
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
func Fn7485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, f, r, g, s, d, t, u, v int32
	var h, w, i, e, x, y, z, j, A, B, C, D, E int32
	var F, G, H, I, J float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 897652459831299
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == k {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+228))
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 209002
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn7478(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 209004
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+228))
	h = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 209005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if g == 0 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 209006
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if h == i {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 209007
	H = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	I = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	e = Fn22911(m, 83039216)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 209008
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = H
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_sub(base.F64_sub(F, G), I)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 209009
	if f == 0 {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 209011
	y = Fn7487(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = Fn12062(m, base.F64_add(J, base.F64_convert_i32_u(y)))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 209012
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	B = Fn12026(m, e, j)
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
}
func Fn7713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, l, b, n, e, o, p, q, d, r, f, s, t, u, g, v int32
	var w, c, h, x, y, z, A int32
	var B, C, j, k, D, E float64
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 877844070662146
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+152))
	d = m.T0[q].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204390
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(B, float64(0)) != 0 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_eq(C, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204391
	j = float64(24)
	f = Fn13587(m, d, j, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204393
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	t = Fn13583(m, f, float64(24), float64(0))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204396
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn22911(m, 82797704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204397
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204398
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	E = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Fn6766(m, h, c, base.F64_mul(D, float64(0.5)), float64(0), E)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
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
a:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204394
	g = Fn22911(m, 83101624)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204395
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	k = float64(24)
	Fn13485(m, g, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = g
	goto d
}
func Fn7714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, o, p, q, r, s, e, t, u, v int32
	var w, x, f, y, z, A, g, B, i, h, C, D, E, F int32
	var G, H, I, J, K, L float64
	_, _ = r, w
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204399
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn7713(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204401
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+152))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204403
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+152))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204405
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+152))
	g = m.T0[A].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204407
	G = *(*float64)(unsafe.Add(a, uint32(g)+16))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204408
	h = Fn22911(m, 82797704)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	I = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204410
	J = *(*float64)(unsafe.Add(a, uint32(c)+24))
	K = *(*float64)(unsafe.Add(a, uint32(c)+32))
	L = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Fn6731(m, h, H, base.F64_add(G, I), J, K, L)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return h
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
}
func Fn7723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, l, b, n, e, o, p, q, d, r, f, s, t, u, g, v int32
	var w, c, h, x, y, z, A int32
	var B, C, j, k, D, E float64
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 878711654055938
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+152))
	d = m.T0[q].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204592
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(B, float64(0)) != 0 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_eq(C, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204593
	j = float64(24)
	f = Fn13587(m, d, j, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204595
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	t = Fn13583(m, f, float64(24), float64(0))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204598
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn22911(m, 82797704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204600
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	E = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Fn6766(m, h, c, base.F64_mul(D, float64(0.5)), float64(0), E)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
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
a:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204596
	g = Fn22911(m, 83101624)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204597
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	k = float64(24)
	Fn13485(m, g, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = g
	goto d
}
func Fn8759(m *base.Module) {
	a := m.M
	var q, r, b, s, t, u, d, v, h, w, x, y, z, A, B, C int32
	var D, i, e, E, f, g, j, k, l, F, n, G, H, c, I, o int32
	var J, K, p, L, N, O, P, Q, R, S, T, U int32
	_ = q
	q = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 84003
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	t = Fn25510(m, 82575928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = Fn22907(m, t, 7)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 16
	w = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b+h))) = w
	x = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	z = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = D - h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if i < 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = E
	j = i
c:
	k = 4
	l = g + k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	n = j + -1
	if n != 0 {
		f = f + k
		g = l
		j = n
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 84004
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	G = Fn3469(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 84005
	c = Fn22911(m, 82883128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 84006
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	o = *(*int32)(unsafe.Add(a, _consts[40]))
	if o&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = o | 1
	Fn8759(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 84007
	K = *(*int32)(unsafe.Add(a, _consts[41]))
	p = Fn15447(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 84008
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	O = Fn15447(m, N)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[9]))
		S = *(*int32)(unsafe.Add(a, _consts[10]))
		T = base.I32_div_s(c-S, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
		*(*int32)(unsafe.Add(a, _consts[43])) = c
		U = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn8765(m *base.Module) {
	a := m.M
	var q, r, b, s, t, u, d, v, h, w, x, y, z, A, B, C int32
	var D, i, e, E, f, g, j, k, l, F, n, G, H, c, I, o int32
	var J, K, p, L, N, O, P, Q, R, S, T, U int32
	_ = q
	q = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 84139
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	t = Fn25510(m, 82575928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = Fn22907(m, t, 7)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 16
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b+h))) = w
	x = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	y = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	z = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = D - h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if i < 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = E
	j = i
c:
	k = 4
	l = g + k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	n = j + -1
	if n != 0 {
		f = f + k
		g = l
		j = n
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 84140
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	G = Fn3469(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 84141
	c = Fn22911(m, 82883392)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 84142
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	o = *(*int32)(unsafe.Add(a, _consts[49]))
	if o&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = o | 1
	Fn8765(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 84143
	K = *(*int32)(unsafe.Add(a, _consts[50]))
	p = Fn15447(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 84144
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	N = *(*int32)(unsafe.Add(a, _consts[51]))
	O = Fn15447(m, N)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[9]))
		S = *(*int32)(unsafe.Add(a, _consts[10]))
		T = base.I32_div_s(c-S, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
		*(*int32)(unsafe.Add(a, _consts[52])) = c
		U = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn8912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, h, o, p, e, q, r, s, c, t, u, v int32
	var f, w, g, x, i, y, d, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _ = A, D
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84894
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84895
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	h = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84896
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	e = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84898
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	r = Fn1709(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84899
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84900
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84901
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84905
	if g == i {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[56]))
	d = Fn1572(m, g, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84906
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84907
	A = Fn1626(m, d, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84908
	C = *(*int32)(unsafe.Add(a, _consts[57]))
	D = Fn1572(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84909
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn8942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, h, o, p, e, q, r, s, c, t, u, v int32
	var f, w, g, x, i, y, d, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _ = A, D
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84989
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84990
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	h = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	p = *(*int32)(unsafe.Add(a, _consts[58]))
	e = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84993
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	r = Fn1709(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84994
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84995
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84996
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84998
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85000
	if g == i {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[59]))
	d = Fn1572(m, g, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85001
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85002
	A = Fn1626(m, d, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85003
	C = *(*int32)(unsafe.Add(a, _consts[57]))
	D = Fn1572(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85004
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn8945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, l, b, n, o, p, q, r, s, c, t, e, u, f, v, g int32
	var w, h, i, x, y, j, z, A, B, C, D, E, F, G, H int32
	var k int64
	d = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 365097989963781
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 == d {
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1429) < 50 {
		c = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85008
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	e = Fn15667(m, l3, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	f = Fn3704(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85011
	g = Fn5530(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85013
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	i = Fn19183(m, f, g, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85014
	y = *(*int32)(unsafe.Add(a, _consts[53]))
	j = Fn15667(m, l3, y, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85015
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+364))
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, c, j, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 85016
	E = Fn8460(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 48
		return E
	}
a:
	return 0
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
}
func Fn9103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, e, C, D, E, F, G, H int32
	var I, J, K, L int32
	_, _, _, _, _, _, _ = f, l, q, t, z, D, G
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67635
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67637
	k = *(*int32)(unsafe.Add(a, _consts[60]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67638
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67639
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	d = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = Fn1723(m, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67641
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[62]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67642
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	w = Fn15667(m, l2, v, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67643
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67644
	B = *(*int32)(unsafe.Add(a, _consts[63]))
	e = Fn15667(m, l2, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67645
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	D = Fn1723(m, c, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67646
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67647
	I = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
}
func Fn9319(m *base.Module, l0 int32) int64 {
	a := m.M
	var s, t, b, f, c, u, g, l, d, v, w, x, e, y, z, A int32
	var B, n, C, o, h, D, E, F, G, H, I, i, J int32
	var p, q, r, j, K, k int64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto d
	}
	i = f
	k = 42
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return k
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
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if u != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10432
	if g == l {
		goto a
	}
	d = Fn3477(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10433
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10434
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w < x {
		goto f
	}
	j = 1125899906842597
g:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = I
	k = j
	goto c
e:
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	i = f
	k = K
	goto c
b:
	return 0
f:
	p = 1125899906842597
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10435
	e = Fn3478(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10436
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10437
	goto a
j:
	j = r
	goto g
i:
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if base.B2i32(uint32(B+-1403) < 2) == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10437
	o = e
l:
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10439
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	D = Fn1741(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10434
	q = 31
	r = (p*q+base.I64_extend_i32_s(D))*q + 10
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F < G {
		p = r
		goto h
	}
	goto j
k:
	n = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10437
	if n == 0 {
		goto a
	}
	o = n
	goto l
}
func Fn9440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, g, n, o, e, p, q, r, h, s, f, t, i int32
	var u, c, v, w, x, y, z, A, B, C, D, E, F, G, H, d int32
	var I, J int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 114237
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = *(*int32)(unsafe.Add(a, _consts[66]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = g | 1
	Fn9441(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114238
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114239
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+68))
	h = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114241
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == 0 {
		goto b
	}
	f = Fn5061(m, e, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114243
	if f == i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	c = Fn5020(m, f, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114244
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114245
	w = *(*int32)(unsafe.Add(a, _consts[68]))
	x = Fn2174(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114246
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	A = Fn2174(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114247
	C = *(*int32)(unsafe.Add(a, _consts[70]))
	D = Fn2174(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114248
	F = *(*int32)(unsafe.Add(a, _consts[71]))
	G = Fn2174(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = base.B2i32(G != 0)
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn9727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, t, b, u, c, v, w, x, j, y, d, z, A, B, f, C int32
	var k, l, g, D, n, o, E, p, e, F, q, h, G, r, H, I int32
	var s, J, K int32
	i = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 753324378816516
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == i {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+152))
	j = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175399
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+152))
	f = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175401
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	g = Fn9721(m, b, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175403
	if f == n {
		goto a
	}
	o = Fn13584(m, f, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175405
	if g == p {
		goto a
	}
	e = Fn9690(m, g, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175406
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == q {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if G == 0 {
		s = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175408
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if e == r {
		goto a
	}
	H = Fn13587(m, e, float64(0), float64(24))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	s = H
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return s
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
}
func Fn9792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, t, b, u, c, v, w, x, j, y, d, z, A, B, f, C int32
	var k, l, g, D, n, o, E, p, e, F, q, h, G, r, H, I int32
	var s, J, K int32
	i = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 753921379270660
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == i {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+152))
	j = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175538
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+152))
	f = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175540
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	g = Fn9785(m, b, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175542
	if f == n {
		goto a
	}
	o = Fn13584(m, f, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175544
	if g == p {
		goto a
	}
	e = Fn9690(m, g, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175545
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == q {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if G == 0 {
		s = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175547
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if e == r {
		goto a
	}
	H = Fn13587(m, e, float64(0), float64(20))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	s = H
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return s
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
}
func Fn9803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, t, b, u, c, v, w, x, j, y, d, z, A, B, f, C int32
	var k, l, g, D, n, o, E, p, e, F, q, h, G, r, H, I int32
	var s, J, K int32
	i = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 754063113191428
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == i {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+152))
	j = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175571
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+152))
	f = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175573
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	g = Fn9797(m, b, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175575
	if f == n {
		goto a
	}
	o = Fn13584(m, f, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175577
	if g == p {
		goto a
	}
	e = Fn9690(m, g, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175578
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == q {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if G == 0 {
		s = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175580
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if e == r {
		goto a
	}
	H = Fn13587(m, e, float64(0), float64(20))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	s = H
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return s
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
}
func Fn9879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, o, e, p, q, r, g, s, t, u int32
	var v, w int32
	var h, x, y, i float64
	var f int64
	_ = j
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 135597
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = Fn22911(m, 82922584)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4626322717216342016
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4627730092099895296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135599
	d = Fn22911(m, 82922584)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135600
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 83101624)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135601
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = float64(0)
	Fn13485(m, e, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135602
	r = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 582380385468416
	if e == r {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(x, float64(0)) != 0 {
		goto c
	}
	i = float64(12)
d:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135604
	t = Fn9684(m, l1, c, d)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 48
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
c:
	y = *(*float64)(unsafe.Add(a, uint32(e)+16))
	i = base.F64_add(y, float64(3))
	goto d
}
func Fn10588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, r, d, s, t, u, h, v, w, e, x int32
	var i, y, z, A, B int32
	var C, D, c, f, j, k, l float64
	_, _ = n, t
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 429015693262850
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 429007103328256
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	g = Fn22911(m, 82968520)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99890
	d = Fn10586(m, g, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99891
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 429011398295552
	h = Fn22911(m, 82968776)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99893
	e = Fn10587(m, h, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99895
	if e == 0 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+16))
	D = *(*float64)(unsafe.Add(a, uint32(e)+16))
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(c, c) != 0 {
		k = c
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
	l = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99896
	i = Fn22911(m, 83101624)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99897
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn13485(m, i, base.F64_add(base.F64_add(l, float64(30)), float64(5)), base.F64_add(base.F64_add(C, D), float64(15)))
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 48
		return i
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
d:
	l = k
	goto e
b:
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
func Fn10603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, e, n, o, p, q, d, r, s, c, t, f, u int32
	var g, v, w, x, y, z, A, B, C, h, D, E, F, G, i, H int32
	var I, J, K, L, N int32
	_ = v
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47524
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == j {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47526
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	r = Fn3754(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47527
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 82646704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47528
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3617(m, c, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47530
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	v = Fn3482(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47531
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = Fn3712(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h == 0 {
		goto e
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if i == 0 {
		goto f
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = base.I32_div_s(l0-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
a:
	return
}
func Fn10773(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, d, c, s, t, u, v, w, x, f, y, z, A int32
	var e, B, C, D, E, i, F, g, j, k, l, G, n, h, H, I int32
	var J, K, L, N, o, O, P int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 456744002125828
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	d = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	c = Fn10784(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106345
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106346
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		o = d
		goto c
	}
	f = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106347
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106349
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-5077) {
		g = e
		goto e
	}
	i = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	g = i
e:
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106350
	l = Fn2848(m, k, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106352
	if f == n {
		goto b
	}
	h = Fn2851(m, f, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106346
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+108))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		f = h
		goto d
	}
	o = h
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return o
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
}
func Fn11109(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, o, b, p, h, e, c, q, d, r, i, f, s, t, u, v int32
	var w, g, x, j, y, z, A, B int32
	var k, C int64
	var D, E, F, l float64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l1 != 0 {
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176610
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	c = Fn10773(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176611
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn2846(m, 24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176612
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176613
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if k != int64(-9223372036854775807-1) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176614
	f = Fn2852(m, d, 9223372036854775807, base.I64_extend_i32_s(0-i))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176616
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	t = Fn2852(m, f, 1, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176618
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	C = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176619
	D = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	E = Fn11110(m, l0, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = base.F64_add(base.F64_div(base.F64_mul(D, base.F64_convert_i64_s(C)), float64(86400)), E)
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return l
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176620
	j = Fn2846(m, 24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176621
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	F = Fn11110(m, l0, j)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		l = F
		goto f
	}
a:
	return float64(0)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176617
	v = Fn2852(m, d, 0-k, base.I64_extend_i32_s(0-i))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
	goto e
}
func Fn11170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, h, d, q, r, s, t, i, e, u, v, w int32
	var x, j, f, y, z, A, B, c, C, g, D, E, F, G int32
	var H, k, I, J, K float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160791
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	H = Fn11119(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160793
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	k = m.T0[s].(func(*base.Module, int32, int32) float64)(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160795
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	I = m.T0[w].(func(*base.Module, int32, int32) float64)(m, e, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160797
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	J = m.T0[A].(func(*base.Module, int32, int32) float64)(m, f, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160798
	c = Fn22911(m, 82994912)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160799
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = Fn11121(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	K = Fn15477(m, g)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+32)) = H
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = K
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = k
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_sub(base.F64_add(I, J), k)
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return c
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
func Fn11484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, r, b, s, i, j, e, k, c, t, u, v, f, w, x, y int32
	var l, n, z, o, d, A, B, C, p, D, E, g, F, G int32
	var q int64
	_ = x
	h = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 370887605878789
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l2 == h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i < 1 {
		goto d
	}
	j = i
	e = (l2 + 15) & -4
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86356
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86357
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86358
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86359
	v = *(*int32)(unsafe.Add(a, _consts[73]))
	f = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86361
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto b
	}
	x = Fn1572(m, f, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86362
	n = Fn1573(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86363
	if l0 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86364
	d = Fn390(m, l0, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86365
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	B = Fn21097(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		g = d
		goto c
	}
f:
	p = j + -1
	if p != 0 {
		j = p
		e = e + 4
		goto e
	}
d:
	if l1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86355
	D = Fn21097(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		g = l1
		goto c
	}
g:
	g = 0
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 48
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
a:
	return 0
}
func Fn11491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, e, r, f, c, s, t, u, g, v int32
	var h, w, x, y, z, A, d, B, C, D, i, E, F, G, H int32
	var j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 551349246754820
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128373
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
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-7049) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128373
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	f = l2
f:
	c = Fn10682(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 128374
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128375
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	t = Fn10685(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128376
	g = Fn10686(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128377
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = 0
	if l3 == h {
		d = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1) < 2 {
		d = l3
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128378
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128379
	Fn10749(m, l1, g, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128375
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	C = Fn10685(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
g:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128380
	E = Fn8460(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return E
e:
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128373
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	f = e
	goto f
a:
	return 0
}
func Fn11494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, e, r, f, c, s, t, u, g, v int32
	var h, w, x, y, z, A, d, B, C, D, i, E, F, G, H int32
	var j int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 551482390740996
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128404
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
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-7049) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128404
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	f = l2
f:
	c = Fn10682(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 128405
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	t = Fn10685(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128407
	g = Fn10686(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128408
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = 0
	if l3 == h {
		d = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1) < 2 {
		d = l3
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128409
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128410
	Fn10752(m, l1, g, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	C = Fn10685(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
g:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128411
	E = Fn8460(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return E
e:
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128404
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	f = e
	goto f
a:
	return 0
}
func Fn11529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, c, q, r, s, e, t, g int32
	var d, u, v, w, h, x, y, z, A, B, C, D, E int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128335
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == f {
		c = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-6735) < 2 {
		c = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128336
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128338
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if base.B2i32(uint32(s+-7049) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128338
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	g = l3
f:
	d = Fn10682(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128339
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128340
	v = Fn10685(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128341
	h = Fn10686(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128342
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128343
	Fn11019(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128340
	z = Fn10685(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128344
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	B = Fn8460(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return B
e:
	e = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128338
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	g = e
	goto f
}
func Fn11538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, c, q, r, s, e, t, g int32
	var d, u, v, w, h, x, y, z, A, B, C, D, E int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128356
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == f {
		c = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-6735) < 2 {
		c = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128357
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128359
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if base.B2i32(uint32(s+-7049) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128359
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	g = l3
f:
	d = Fn10682(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128361
	v = Fn10685(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128362
	h = Fn10686(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128363
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128364
	Fn11020(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128361
	z = Fn10685(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128365
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	B = Fn8460(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return B
e:
	e = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128359
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	g = e
	goto f
}
func Fn12573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var v, w, e, x, y, z, d, A, B, f, C, D, E, F, G, H int32
	var I, J int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 164035
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l1 == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164036
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+224))
	c = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 164037
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164038
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+108))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164039
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	e = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164041
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		f = t
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(d+-7171) < 46 {
		goto b
	}
	if uint32(d+-7223) < 4294962113 {
		goto b
	}
	if uint32(d+-2042) < 4757 {
		goto b
	}
	if uint32(d+-6801) < 262 {
		goto b
	}
	if 103 < uint32(d+-7065) {
		f = e
		goto d
	}
b:
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
d:
	Fn12572(m, l0, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 164038
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+108))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto f
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return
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
	return
}
func Fn13061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, c, r, s, t, f, u, d, v, w, g, x, y int32
	var z, e, A, B, C, D int32
	var h, i, j, k, l int64
	var n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81264
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	c = Fn22911(m, 82678352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81265
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if s&1 != 0 {
		goto c
	}
	Fn5761(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81266
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	f = Fn1709(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 1 <= f {
		goto d
	}
	j = 1125899906842597
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81269
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j&281474976710655 ^ 25214903917
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81270
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = (k*8602081037417187945 + 277363943098) & 281474976710655
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81271
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = base.F64_convert_i32_s(x)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81273
	y = Fn1709(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83101624)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81275
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn13485(m, e, base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i64_u(int64(uint64(l)>>21)|(k*806876925344+352)&9007199120523264), float64(1.1102230246251565e-16)), float64(0.5)), float64(0.8)), base.F64_mul(n, base.F64_convert_i32_s(y))), n)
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
	d = 0
	h = 1125899906842597
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81268
	v = Fn1702(m, l2, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = h*31 + base.I64_extend_i32_s(v)
	g = d + 1
	if f != g {
		d = g
		h = i
		goto f
	}
	j = i
	goto e
}
func Fn13075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, h, c, r, i, j, s, e, t, k, f, u, g int32
	var v, l, w, d, x, y, z, A, B, C, D, n, E, F int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 48720
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l0 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48721
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn13413(m, l0, l1, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48722
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48723
	j = Fn1732(m, c, 44)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j != -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = c
d:
	f = Fn1953(m, k, 34, 32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48728
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn1953(m, f, 39, 32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48730
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	l = Fn2179(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48731
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = Fn5742(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48732
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48733
	y = *(*int32)(unsafe.Add(a, _consts[75]))
	z = Fn1714(m, d, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		n = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48734
	B = *(*int32)(unsafe.Add(a, _consts[76]))
	C = Fn1714(m, d, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = base.B2i32(C == 0)
e:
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48724
	e = Fn1706(m, c, 0, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	k = e
	goto d
}
func Fn13102(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, i, c, o, p, q, d, e, r, s, t, u, v int32
	var w, f, g, x, y, z, h, A, B, C, D, j, E, F, G int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 590356139737091
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == k {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137454
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(p < q) == 0 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137456
	e = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto f
	}
	f = 0
c:
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137458
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn12007(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137459
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137460
	Fn12009(m, g, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		d = h
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137462
	j = Fn22911(m, 82587408)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137463
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn1610(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137464
	Fn22925(m, j)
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
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-4653) < 2 {
		f = e
		goto c
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137461
	Fn12011(m, d, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = d
	goto h
}
func Fn13181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, l, n, o, e, c, p, f, g, q, r, s, t int32
	var d, u, v, w, x, y, z, A, B int32
	var h, C int64
	_ = i
	i = 0
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 672428669796356
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if l&1 != 0 {
		goto c
	}
	Fn2562(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156563
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156564
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = Fn2185(m, l1, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 156565
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156566
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn13180(m, l0, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156567
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156568
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156569
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Fn1662(m, l0, c, 0, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156570
	Fn1662(m, l0, l2, 0, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156571
	d = Fn22911(m, 82745712)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156572
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn5442(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156573
	Fn5444(m, d, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156574
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn5444(m, d, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156575
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	C = Fn5443(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156576
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13180(m, l0, base.I32_wrap_i64(C))
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn13188(m *base.Module) {
	a := m.M
	var n, p, b, q, d, r, s, t, e, u, v, c, w, x, f, g int32
	var y, h, z, i, j, A, o, B, k, l, C, D, E, F int32
	n = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 809253442945026
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == n {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+72))
	e = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188420
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188421
	c = Fn22907(m, 82492552, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188422
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == x {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188423
	if g < 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= g {
		goto b
	}
	h = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(h+g<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188424
	z = 0
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == z {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188425
	if j < 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= j {
		goto b
	}
	o = 2
	*(*int32)(unsafe.Add(a, uint32(h+j<<(uint(o)%32)))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188426
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == B {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188427
	if l < 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(C <= l) {
		*(*int32)(unsafe.Add(a, uint32(h+l<<2))) = 3
		D = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return
	}
b:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13222(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var j, k, b, l, n, o, e, p, q, r, s, f, g, t, u, h int32
	var v, c, w, x, d, y, z, A, B, C, D, E, F, G, H, I int32
	var i, J, K, L int32
	var N, O float64
	_, _, _ = j, z, B
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 107082
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = Fn13210(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	if l2 == e {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107084
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s <= 0 {
		goto b
	}
	f = (l2 + 19) & -8
	N = *(*float64)(unsafe.Add(a, uint32(f)))
	g = Fn13210(m, l0, N)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107085
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u <= 1 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 107086
	h = Fn13210(m, l0, O)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107087
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107088
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107089
	d = Fn1572(m, c, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107091
	z = Fn1586(m, d, 44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107092
	B = Fn1572(m, d, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 107093
	D = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = base.I32_div_s(l0-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	i = D
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
a:
	return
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
	Fn22930(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13260(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) int32 {
	a := m.M
	var d, j, b, k, e, l, c, n, f, o, p, q, g, r, s, t int32
	var h, u, v, w, i, x, y, z, A, B, C, D int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 460033947074562
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == d {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[84]))
	c = Fn13209(m, b, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107111
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn13210(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107113
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn13211(m, c, p, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn13210(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107115
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn13211(m, c, s, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn13210(m, l0, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn13211(m, c, v, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn13210(m, l0, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	y = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn13211(m, c, y, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13212(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107121
	Fn13228(m, l0, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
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
func Fn13300(m *base.Module, l0 int32) {
	a := m.M
	var e, o, b, p, f, d, q, r, s, t, u, v, c, g, w, x int32
	var l, h, y, z, i, j, A, B, C, n, D, E, k, F, G, H int32
	var I int32
	_ = w
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 463504280649730
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == e {
		goto b
	}
	d = Fn3618(m, f, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107919
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		c = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-5559) {
		c = d
		goto d
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107921
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	w = Fn3624(m, g, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107922
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107924
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	y = Fn3474(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107926
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = Fn3618(m, i, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107927
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	n = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(n+-6529) < 4294966324 {
		goto e
	}
	if 967 < uint32(n+-5559) {
		goto f
	}
e:
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107928
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn13216(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	Fn13214(m, k, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
}
func Fn14104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, n, b, o, c, g, h, d, i, e, j, p, k, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, f, N int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == l {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l3 == g+1 {
		goto e
	}
	if g < l3 {
		goto f
	}
	h = g - l3
	if 2147483646 < uint32(h) {
		goto g
	}
	d = c
	i = h + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106412
j:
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return f
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106419
	J = *(*int32)(unsafe.Add(a, _consts[89]))
	K = Fn8458(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	B = Fn14105(m, c, l1, l2, l3, l4, l5, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106418
	H = Fn8460(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106416
	y = *(*int32)(unsafe.Add(a, _consts[90]))
	z = Fn8458(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
	goto b
c:
	q = Fn14105(m, k, l1, l2, l3, l4, l5, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106415
	w = Fn8460(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = c
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		k = e
		goto c
	}
	goto j
i:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = i + -1
	if j != 0 {
		d = e
		i = j
		goto h
	}
	goto k
a:
	return 0
}
func Fn14185(m *base.Module, l0 int32) {
	a := m.M
	var l, p, b, q, c, r, e, s, t, u, n, f, v, g, w, h int32
	var x, y, o, i, z, d, A, j, B, k, C, D, E int32
	l = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 440328637120514
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == l {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102524
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102526
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = Fn14115(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102528
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	Fn14102(m, f, n, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102530
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if w == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102532
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	x = Fn14115(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102534
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	Fn14102(m, i, o, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102536
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102538
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102540
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto a
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(C)
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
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
b:
	return
}
func Fn14224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, i, q, r, d, g, s, t, u, v, j int32
	var w, e, x, h, y, z, A, B, C, D, E, F, G, H, f, I int32
	var J, k, K, L, N int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 534680478679043
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l0 == l {
		goto b
	}
	c = Fn3477(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124491
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124492
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		k = i
		goto e
	}
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124493
	g = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124495
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+32))
	if v == 83717680 {
		e = g
		goto g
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
	e = j
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124496
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x <= 0 {
		goto c
	}
	h = (e + 15) & -4
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if l2 <= y {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124497
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z <= 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A <= l1 {
		f = d
		goto d
	}
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124498
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B <= 2 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C <= D {
		f = d
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124499
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E <= 2 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	G = Fn2054(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124492
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I < J {
		d = f
		goto f
	}
	k = f
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return k
c:
	Fn22930(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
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
a:
	return 0
}
func Fn14296(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var r, G, c, H, j, f, I, J, K, g, L, N, O, a, s, d int32
	var t, u, v, k, l, n, w, x, P, o, Q, R, S, h, T, U int32
	var V, p, W, X, Y, Z int32
	var y, z, A, e, i, B, C, q, aa, D, E, F float64
	r = 0
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = r
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 454214266388482
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = j
	if j == r {
		goto b
	}
	f = Fn3477(m, j)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 105756
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 105757
	J = *(*int32)(unsafe.Add(b, uint32(f)+8))
	K = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if J < K {
		goto e
	}
	y = float64(0)
	E = y
	F = y
f:
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 105763
	p = Fn22911(m, 83101624)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 105764
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = p
	Fn13485(m, p, F, E)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[0])) = Y
	m.G0 = c + 32
	return p
b:
	Fn22909(m)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	z = float64(0)
	A = z
	e = z
g:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 105758
	g = Fn3478(m, f)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 105761
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = g
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, _consts[5]))
	O = *(*int32)(unsafe.Add(b, uint32(g)))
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
		o = g
		goto h
	}
	x = Fn25607(m)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	o = x
h:
	Q = *(*int32)(unsafe.Add(b, _consts[5]))
	R = *(*int32)(unsafe.Add(b, uint32(o)))
	S = *(*int32)(unsafe.Add(b, uint32(Q+R<<3)+152))
	h = m.T0[S].(func(*base.Module, int32, int32) int32)(m, o, l1)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 105762
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = h
	if h == 0 {
		goto b
	}
	i = *(*float64)(unsafe.Add(b, uint32(h)+8))
	if base.F64_ne(e, e) != 0 {
		C = e
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto c
	}
	q = i
i:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 105757
	aa = *(*float64)(unsafe.Add(b, uint32(h)+16))
	D = base.F64_add(A, aa)
	U = *(*int32)(unsafe.Add(b, uint32(f)+8))
	V = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if U < V {
		A = D
		e = q
		goto g
	}
	E = D
	F = q
	goto f
d:
	q = C
	goto i
c:
	if base.F64_ge(e, i) != 0 {
		goto j
	}
	B = i
k:
	C = B
	goto d
j:
	B = e
	goto k
}
func Fn14428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, h, e, d, c, i, t, f, u, v, w, x int32
	var g, y, z, j, A, B, C, D, E, F int32
	var k int64
	var l, n, o, G, H, I, J float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s != 0 {
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108615
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108616
	Fn14416(m, l0, c, i, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108617
	if c == 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	l = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = l
	n = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108618
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn22911(m, 83101624)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108619
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn13485(m, f, l, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = f
e:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
c:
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108620
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn14419(m, l0, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108621
	o = float64(0)
	G = *(*float64)(unsafe.Add(a, uint32(d)+80))
	H = *(*float64)(unsafe.Add(a, uint32(d)+88))
	Fn14426(m, d, o, o, G, H)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108622
	g = Fn22911(m, 83101624)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108623
	I = *(*float64)(unsafe.Add(a, uint32(d)+80))
	J = *(*float64)(unsafe.Add(a, uint32(d)+88))
	Fn13485(m, g, I, J)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = g
		goto e
	}
a:
	return
}
func Fn14655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, g, h, i, t, c, u, v, d, w, e, x int32
	var y, z, n, A, o, B, C, f, j, k, D, E, F, G, H, l int32
	var I, J, K, L int32
	_, _ = p, I
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l1 != 0 {
		g = l1
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	g = s
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121745
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	i = Fn4071(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121747
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	c = Fn4085(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121748
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121749
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(v != 0) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121751
	d = Fn4097(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121752
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121755
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1) < 2 {
		o = e
		goto g
	}
	n = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
g:
	B = Fn1709(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121756
	if f == j {
		l = j
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-5685) {
		l = f
		goto c
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = G
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121758
	if k == 0 {
		goto b
	}
	I = Fn4068(m, k, l, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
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
a:
	return
}
func Fn14721(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, d, r, s, f, c, t, u, v, e, w, j, x int32
	var k, y, g, z, A, B, h, i, l, C, D, E, F, G, n, H int32
	var I, J, K, L, N, O, P int32
	_, _ = o, H
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 106444
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	d = Fn22911(m, 82646704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106447
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106448
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106449
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(u < v) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106450
	e = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	k = x << 3
	y = *(*int32)(unsafe.Add(a, uint32(j+k)+16))
	if 4294967289 < uint32(y+-6047) {
		h = e
		i = j
		l = k
		goto f
	}
	g = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	h = g
	i = B
	l = A << 3
f:
	C = *(*int32)(unsafe.Add(a, uint32(i+l)+16))
	if C&-2 != 6044 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106452
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(i+D<<3)+16))
	if E&-2 == 6044 {
		n = h
		goto g
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = F
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106454
	if d == 0 {
		goto b
	}
	H = Fn3413(m, d, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106449
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if J < K {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	L = Fn3712(m, d)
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
}
func Fn14757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, v, w, e, x, c, y, z, A, f int32
	var d, B, j, C, D, E, F, G, g, k, H, h, I, J, K, l int32
	var n, o, i, L, N int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 123595
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = Fn14802(m, b, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123596
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123597
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	e = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123599
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123600
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123601
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z < A {
		goto f
	}
	i = -2147483648
c:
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123606
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = K + -1
	n = 0
	if n < l {
		goto g
	}
	o = n
h:
	i = o
	goto c
a:
	return 0
f:
	f = -2147483648
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123602
	d = Fn3478(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = 0
	if d == j {
		g = j
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-6041) {
		g = d
		goto d
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
d:
	k = Fn14740(m, l0, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123605
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if k < f {
		goto j
	}
	h = k
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123601
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I < J {
		f = h
		goto i
	}
	i = h
	goto c
j:
	h = f
	goto k
g:
	o = l
	goto h
}
func Fn14889(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, b, l, c, n, o, p, q, r, d, s, t, u, v, w int32
	var x, y, f, z, A, B, g, h, C, e, D, E, F int32
	var G, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162097
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn14882(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162098
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162099
	o = Fn12493(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	i = float64(0)
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return i
a:
	return float64(0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162100
	q = Fn25510(m, 82583304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = Fn22907(m, q, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162101
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = Fn12494(m, c, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(d-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162102
	f = Fn12483(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162103
	A = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if A&1 != 0 {
		goto e
	}
	Fn18259(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162104
	g = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn14877(m, l0, f, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162105
	e = Fn14884(m, l0, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162106
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(e)+16))
	i = base.F64_mul(base.F64_sub(float64(5), G), float64(0.5))
	goto d
}
func Fn15482(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, i, j, s, k, l, t, c, u, v, w, d, x int32
	var e, y, n, z, f, A, g, B, o, C, h, D, E, F, G, H int32
	var I, J int32
	var K float64
	_ = E
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 691919231385604
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = Fn1583(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161101
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn1583(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161102
	K = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161103
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161104
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	d = Fn1572(m, c, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161106
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161108
	if e == n {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[95]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161110
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161112
	if g == o {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[96]))
	h = Fn1572(m, g, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161114
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	E = Fn1982(m, h, K)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 161115
	G = Fn1573(m, c)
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
func Fn15613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, d, n, o, p, e, q, c, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, g, E, F, G, H, I int32
	var J, K, h, L, N int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26065
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = Fn15610(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26067
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	d = Fn15345(m, f, l1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26068
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26069
	o = Fn15346(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26070
	e = Fn22911(m, 83200872)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26071
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn22911(m, 83203520)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26072
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	s = Fn25510(m, 82575928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn22907(m, s, 16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26073
	A = Fn25510(m, 83202696)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn22907(m, A, 16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26074
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+104))
	m.T0[J].(func(*base.Module, int32, int32, int32))(m, l0, e, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = c
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return h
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
func Fn15718(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, d, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, e, E, F, G, H int32
	_, _ = s, x
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 682010741833730
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l0 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158794
	i = Fn21045(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 91 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158795
	Fn21047(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158796
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158798
	o = Fn21045(m, l0, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158799
	d = Fn21045(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158800
	Fn21047(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 93 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158801
	s = Fn1586(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 92 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158802
	u = Fn21045(m, l0, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158803
	Fn21047(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158804
	x = Fn1586(m, c, u)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158798
	z = Fn21045(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158805
	B = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return B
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158806
	e = Fn22911(m, 82587408)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158807
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158808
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
	return 0
}
func Fn15871(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, q, b, r, d, s, t, u, e, v, w, x, y, c, z, A int32
	var B, C, D, E, F, G, H, f, I, i, J, j, k, g, K, L int32
	var N, l, n, o, O, P, Q, p, R, S int32
	h = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 693216311508994
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+132))
	e = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161404
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+224))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161405
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161406
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+108))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	p = 0
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return p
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
a:
	return 0
c:
	p = 1
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161407
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+104))
	f = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161410
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	j = J << 3
	k = *(*int32)(unsafe.Add(a, uint32(i+j)+16))
	if uint32(k+-7059) < 4294966898 {
		goto g
	}
	if 359 < uint32(k+-6697) {
		l = f
		n = i
		o = j
		goto h
	}
g:
	g = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	l = g
	n = N
	o = L << 3
h:
	O = *(*int32)(unsafe.Add(a, uint32(n+o)+112))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn16028(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, u, v, i, w, d, e, f, x, g, y int32
	var h, z, A, B, C, D, E, F int32
	var G, H, j, k, l, n, o, p float64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 170513
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l0 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170515
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if uint32(v+-5349) < 2 {
		d = c
		goto c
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
	d = i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170516
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(d)+40))
	H = *(*float64)(unsafe.Add(a, uint32(d)+32))
	j = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 170517
	k = *(*float64)(unsafe.Add(a, uint32(e)+24))
	f = Fn22911(m, 83102656)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170518
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	l = float64(72)
	n = float64(0.5)
	o = base.F64_mul(base.F64_mul(H, l), n)
	p = base.F64_mul(base.F64_mul(G, l), n)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_sub(k, p)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(j, o)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170519
	g = Fn22911(m, 83102656)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(p, k)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_sub(j, o)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170521
	h = Fn22911(m, 83223408)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(h-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return h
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
func Fn16056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, b, t, f, g, c, u, e, v, h, w, i, l, j, x int32
	var n, o, d, y, p, z, A int32
	var B, C, D, E, q float64
	var r int64
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 723242427875332
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == k {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168395
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto a
	}
	c = Fn18421(m, g, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168396
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168397
	e = Fn18634(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168398
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	h = Fn16028(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168399
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if h == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168401
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if i == 0 {
		goto a
	}
	j = Fn16286(m, i, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168402
	if e == n {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(e)+8))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168404
	if j == o {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(e)+24))
	d = Fn13603(m, j, B, C)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 168405
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if d != p {
		z = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		D = *(*float64)(unsafe.Add(a, uint32(d)+8))
		E = *(*float64)(unsafe.Add(a, uint32(d)+16))
		q = float64(0)
		*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_add(E, q)
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(D, q)
		m.G0 = b + 32
		return d
	}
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
func Fn16198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, x, b, y, g, l, n, z, h, A, e, i, j, o, f, B int32
	var C int32
	var D, E, F, G, H, I, J, p, q, c, d, r, s, t, u, v float64
	var w float64
	k = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == k {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188453
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	D = Fn16195(m, n, g, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if base.F64_gt(base.F64_abs(D), float64(2)) != 0 {
		f = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188454
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if A == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188455
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188459
	E = *(*float64)(unsafe.Add(a, uint32(e)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(e)+32))
	G = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188461
	if l1 == 0 {
		goto a
	}
	o = 16
	p = E
	q = F
	c = G
i:
	d = *(*float64)(unsafe.Add(a, uint32(l1+o)))
	if base.F64_ne(c, c) != 0 {
		s = c
		goto f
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
	t = d
j:
	if base.F64_gt(t, base.F64_add(p, float64(2))) == 0 {
		f = 0
		goto b
	}
	if base.F64_ne(c, c) != 0 {
		v = c
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	w = d
k:
	f = base.F64_lt(w, base.F64_add(q, float64(-2)))
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return f
a:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188456
	if e == 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188460
	if j == 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(e)+24))
	J = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188462
	if l1 == 0 {
		goto a
	}
	o = 8
	p = H
	q = I
	c = J
	goto i
f:
	t = s
	goto j
c:
	if base.F64_le(c, d) != 0 {
		goto l
	}
	r = d
m:
	s = r
	goto f
l:
	r = c
	goto m
g:
	w = v
	goto k
d:
	if base.F64_ge(c, d) != 0 {
		goto n
	}
	u = d
o:
	v = u
	goto g
n:
	u = c
	goto o
}
func Fn16295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) {
	a := m.M
	var O, P, b, Q, R, S, e, T, U, k, V, W, l, X, h, Y int32
	var Z, aa, ab, ac int32
	var v, y, ad, p, q, ae, af, ag, ah, c, ai, aj, r, s, ak, al float64
	var am, an, d, ao, i, n, z, A, B, j, o, C, D, E, f, t float64
	var F, G, H, g, u, I, J, K, L, N float64
	var w, x int64
	_ = Z
	O = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179045
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	v = Fn16290(m, l0, l2, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if base.F64_eq(v, float64(0)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179046
	y = Fn16291(m, l0, l2, l5)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179047
	e = Fn22911(m, 83102656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179048
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l3 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179049
	U = m.G0
	k = U - 16
	m.G0 = k
	w = int64(uint64(base.I64_reinterpret_f64(l4))>>32) & 2147483647
	if 1072243195 < uint64(w) {
		goto n
	}
	if uint64(w) < 1045430272 {
		c = l4
		goto b
	}
	ad = Fn25647(m, l4, float64(0), 0)
	a = m.M
	c = ad
b:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	ai = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	W = m.G0
	l = W - 16
	m.G0 = l
	x = int64(uint64(base.I64_reinterpret_f64(l4))>>32) & 2147483647
	if 1072243195 < uint64(x) {
		goto o
	}
	if uint64(x) < 1044816030 {
		d = float64(1)
		goto c
	}
	aj = Fn25648(m, l4, float64(0))
	a = m.M
	d = aj
c:
	m.G0 = l + 16
	ao = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(ai, base.F64_mul(c, v))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_sub(ao, base.F64_mul(d, v))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179050
	h = Fn22911(m, 83106976)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	n = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(i, i) != 0 {
		A = i
		goto i
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(n, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), n), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	B = n
p:
	j = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	o = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_ne(j, j) != 0 {
		D = j
		goto j
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(o, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), o), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	E = o
q:
	f = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	t = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(f, f) != 0 {
		G = f
		goto k
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto f
	}
	if base.F64_ne(t, float64(0)) != 0 {
		goto f
	}
	H = t
r:
	g = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	u = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_ne(g, g) != 0 {
		J = g
		goto l
	}
	if base.F64_ne(base.F64_div(float64(1), g), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto g
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(u, float64(0)) != 0 {
		goto g
	}
	K = u
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179051
	L = base.F64_mul(base.F64_abs(c), y)
	N = base.F64_mul(base.F64_abs(d), y)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_add(N, K)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = base.F64_add(L, H)
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_sub(E, N)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_sub(B, L)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179052
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179053
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Z = Fn16082(m, l1, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return
h:
	Fn22909(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	if 2146435071 < uint64(w) {
		goto t
	}
	V = Fn25643(m, l4, k)
	a = m.M
	p = *(*float64)(unsafe.Add(a, uint32(k)+8))
	q = *(*float64)(unsafe.Add(a, uint32(k)))
	switch V & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	ae = Fn25647(m, q, p, 1)
	a = m.M
	c = ae
	goto b
t:
	c = base.F64_sub(l4, l4)
	goto b
w:
	ah = Fn25648(m, q, p)
	a = m.M
	c = base.F64_neg(ah)
	goto b
v:
	ag = Fn25647(m, q, p, 1)
	a = m.M
	c = base.F64_neg(ag)
	goto b
u:
	af = Fn25648(m, q, p)
	a = m.M
	c = af
	goto b
o:
	if 2146435071 < uint64(x) {
		goto x
	}
	X = Fn25643(m, l4, l)
	a = m.M
	r = *(*float64)(unsafe.Add(a, uint32(l)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l)))
	switch X & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	ak = Fn25648(m, s, r)
	a = m.M
	d = ak
	goto c
x:
	d = base.F64_sub(l4, l4)
	goto c
A:
	an = Fn25647(m, s, r, 1)
	a = m.M
	d = an
	goto c
z:
	am = Fn25648(m, s, r)
	a = m.M
	d = base.F64_neg(am)
	goto c
y:
	al = Fn25647(m, s, r, 1)
	a = m.M
	d = base.F64_neg(al)
	goto c
i:
	B = A
	goto p
d:
	if base.F64_le(i, n) != 0 {
		goto B
	}
	z = n
C:
	A = z
	goto i
B:
	z = i
	goto C
j:
	E = D
	goto q
e:
	if base.F64_le(j, o) != 0 {
		goto D
	}
	C = o
E:
	D = C
	goto j
D:
	C = j
	goto E
k:
	H = G
	goto r
f:
	if base.F64_ge(f, t) != 0 {
		goto F
	}
	F = t
G:
	G = F
	goto k
F:
	F = f
	goto G
l:
	K = J
	goto s
g:
	if base.F64_ge(g, u) != 0 {
		goto H
	}
	I = u
I:
	J = I
	goto l
H:
	I = g
	goto I
}
func Fn16452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, d, u, e, v, f, w, g, h, k, x, i, y int32
	var l, j, z, A, B, c, n, o, C, p, D, E, F int32
	var q int64
	var G float64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 630844796436484
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	d = Fn16453(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146881
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = Fn16444(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146883
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	f = Fn17338(m, e, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146884
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146885
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn16444(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146887
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if h == 0 {
		goto b
	}
	i = Fn16998(m, h, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146888
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == l {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = z
d:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146890
	if d == n {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 146892
	if c == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(d)+32))
	o = Fn15501(m, c, base.F64_add(G, float64(10)))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146894
	if f == p {
		goto b
	}
	Fn15506(m, f, o)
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 146889
	A = Fn17030(m, i, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
	goto d
}
func Fn16581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, h, c, r, s, t, i, f, u, v, w, x, l int32
	var y, d, j, z, A, B, e, C, D, k, E, F, G, H, I, g int32
	var J, K, n, L, N int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 437545498312707
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == o {
		goto b
	}
	c = Fn3477(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101875
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101876
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s < t {
		goto e
	}
	n = 1
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return n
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
	i = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101877
	f = Fn3478(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101879
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-6793) {
		d = f
		goto h
	}
	l = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	d = l
h:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	z = *(*int32)(unsafe.Add(a, _consts[97]))
	A = Fn1952(m, j, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if A != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101882
	if e == 0 {
		goto b
	}
	C = Fn1714(m, e, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101884
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	E = Fn1714(m, k, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	g = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101876
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if J < K {
		i = g
		goto g
	}
	n = g
	goto f
c:
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+12)))
	g = I
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101886
	if e == 0 {
		goto b
	}
	G = Fn1714(m, e, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		g = i
		goto d
	}
	goto c
	goto c
}
func Fn17114(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, s, k, t, u, l, c, d, v, e, w, x, f, y int32
	var g, z, A, h, i, B, n, C, j, D, E, F int32
	var G, H, o, I, J, p float64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148631
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	t = Fn17107(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148632
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148634
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	G = Fn15477(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148635
	e = Fn17106(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148637
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	H = Fn15477(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = base.F64_sub(G, H)
	if base.F64_gt(o, float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148639
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	Fn17117(m, f, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148640
	g = Fn17113(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148642
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	I = Fn15477(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148644
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn17030(m, h, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148646
	if i == n {
		goto b
	}
	J = Fn15477(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = base.F64_sub(I, J)
	if base.F64_gt(p, float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148648
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	Fn17118(m, j, p)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	return
}
func Fn17395(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, d, r, i, s, t, e, u, f, v, w, g, x int32
	var y, j, k, l, h, z, A, n, B, C, D int32
	var E, F, c float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149926
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = Fn22911(m, 82841664)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149927
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = Fn17386(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149928
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn7837(m, d, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149929
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn7839(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149930
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn17394(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149932
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	E = Fn15477(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149933
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn17393(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	F = Fn15477(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = base.F64_sub(E, F)
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto c
	}
	l = base.I32_trunc_sat_f64_s(c)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn22911(m, 82840616)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149937
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149938
	n = 1
	Fn7802(m, h, l+n, A+n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return h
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
c:
	if base.F64_gt(c, float64(0)) != 0 {
		goto e
	}
	j = -2147483648
f:
	if base.F64_ne(c, c) != 0 {
		goto g
	}
	k = j
h:
	l = k
	goto d
e:
	j = 2147483647
	goto f
g:
	k = 0
	goto h
}
func Fn17596(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	*(*int32)(unsafe.Add(a, _consts[100])) = b
	*(*int32)(unsafe.Add(a, _consts[101])) = b
	*(*int32)(unsafe.Add(a, _consts[102])) = b
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	*(*int32)(unsafe.Add(a, _consts[106])) = b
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
	Fn25600(m, 83278736, 42)
	a = m.M
	return
}
func Fn17711(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var k, l, b, n, o, h, c, p, q, f, r, s, t, u, v, w int32
	var x, d, i, y, j, z, g, A, B, C int32
	var D, E, F, e float64
	_ = t
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43797
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	if l1 == o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43798
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43799
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43800
	f = Fn1572(m, c, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43802
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[141]))
	t = Fn1572(m, f, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43803
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43804
	i = Fn17712(m, l0, d, b, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43805
	j = Fn17712(m, l0, d, b, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, _consts[140]))
	if l1 != g {
		goto h
	}
	e = float64(0)
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return e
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
	x = *(*int32)(unsafe.Add(a, _consts[141]))
	d = x
	goto e
a:
	return float64(0)
f:
	F = *(*float64)(unsafe.Add(a, uint32(i)+8))
	e = F
	goto b
g:
	E = *(*float64)(unsafe.Add(a, uint32(j)+8))
	e = E
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43806
	D = Fn17711(m, l0, g, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = D
	goto b
}
func Fn18179(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, c, d, r, s, t, e, f, u, v, w, g, h int32
	var x, y, z, i, j, A, B, C, k, l, D, E, F, n, G, H int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194390219816961
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == o {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45262
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[142]))
	s = Fn1736(m, d, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45263
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[143]))
	v = Fn1736(m, f, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45266
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[144]))
	y = Fn1736(m, h, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45269
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[145]))
	B = Fn1736(m, j, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45272
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[146]))
	E = Fn1736(m, l, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto c
	}
	n = 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return n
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
	n = 1
	goto d
b:
	return 0
}
func Fn19583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, i, s, c, t, u, v, d, w, e, x, j, y int32
	var z, k, A, l, B, C, f, g, D, h, E, n, F, G, H, o int32
	var I, J int32
	_, _, _ = p, y, B
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22680
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	i = Fn19524(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22681
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22683
	v = *(*int32)(unsafe.Add(a, _consts[147]))
	d = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22685
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22687
	if e == j {
		goto b
	}
	y = Fn1586(m, e, 10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22688
	k = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22689
	B = Fn19581(m, l0, k, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22690
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22692
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[148]))
	h = Fn3383(m, g, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		o = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22693
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	n = Fn24344(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22694
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	G = Fn24610(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = G
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return o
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
func Fn20568(m *base.Module, l0 int32) float64 {
	a := m.M
	var s, t, b, i, j, f, u, v, w, x, c, y, z, A, B, C int32
	var D, E, F, G, g, H, I, J, K, k, L, l, N, O, P, Q int32
	var R, S, T, n int32
	var d, e, o, p, h, q, U, r float64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110241
	f = Fn20566(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110244
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110245
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+108))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto f
	}
	q = float64(0)
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = S
	r = q
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return r
e:
	U = *(*float64)(unsafe.Add(a, uint32(j)+8))
	n = i
	r = U
	goto h
a:
	return float64(0)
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
f:
	d = float64(0)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110246
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	g = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110248
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if K&-2 == 750 {
		l = g
		goto j
	}
	k = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
j:
	e = *(*float64)(unsafe.Add(a, uint32(l)+8))
	if base.F64_ne(d, d) != 0 {
		p = d
		goto d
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
	h = e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110245
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+108))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		d = h
		goto i
	}
	q = h
	goto g
d:
	h = p
	goto k
c:
	if base.F64_le(d, e) != 0 {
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
func Fn20593(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var q, r, b, s, t, u, c, v, w, x, y, h, z, i, A, B int32
	var C, D, E, F int32
	var j, e, k, l, f, n, o, p int64
	var G, g, H, I, d float64
	_ = B
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 102750
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	j = Fn20602(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102751
	G = Fn20601(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102752
	c = Fn22911(m, 82646704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102753
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102754
	if c == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 1000 < x {
		goto b
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102755
	g = base.F64_add(l1, base.F64_convert_i64_s(e*j))
	H = Fn20594(m, l0, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if base.F64_gt(H, G) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102756
	h = Fn20603(m, l0, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102757
	I = *(*float64)(unsafe.Add(a, uint32(h)+16))
	d = base.F64_ceil(base.F64_div(base.F64_sub(I, l1), base.F64_convert_i64_s(j)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	f = base.I64_trunc_sat_f64_s(d)
g:
	n = e + 1
	if f < n {
		goto h
	}
	o = f
i:
	p = o
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D < 1001 {
		e = p
		goto d
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return c
a:
	return 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102758
	i = Fn1980(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102759
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	B = Fn3413(m, c, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = e + 1
	goto j
f:
	if base.F64_gt(d, float64(0)) != 0 {
		goto k
	}
	k = int64(-9223372036854775807 - 1)
l:
	if base.F64_ne(d, d) != 0 {
		goto m
	}
	l = k
n:
	f = l
	goto g
k:
	k = 9223372036854775807
	goto l
m:
	l = 0
	goto n
h:
	o = n
	goto i
}
func Fn20689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, o, b, p, g, q, c, r, s, t, h, k, l, u, v, d int32
	var w, n, e, i, x, y, z, A, B, f, C, D int32
	j = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 442553430179844
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l2 == j {
		goto a
	}
	g = Fn3918(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103042
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto a
	}
	c = Fn3953(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103043
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103044
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = Fn3940(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103045
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if l1 == 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103047
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if h == k {
		goto a
	}
	u = Fn20573(m, h, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = u
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return f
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
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103053
	if e == i {
		f = i
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1) < 2 {
		f = e
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	f = A
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103049
	d = Fn3946(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103050
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103052
	if base.B2i32(l1 == n) == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn21024(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, h, q, i, c, r, s, t, e, u, v int32
	var w, x, j, y, k, f, z, A, B, C, D, g, E, F, G, H int32
	var I, J, K int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44759
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44760
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn3617(m, d, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44762
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if d == i {
		goto b
	}
	c = Fn3477(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44763
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44764
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(s < t) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44765
	e = Fn3478(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44767
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-1403) < 2 {
		k = e
		goto e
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
	k = j
e:
	f = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44769
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	z = Fn1709(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44770
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn3502(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44764
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C < D {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44771
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn22911(m, 83434128)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = 0
		G = *(*int32)(unsafe.Add(a, _consts[9]))
		H = *(*int32)(unsafe.Add(a, _consts[10]))
		I = base.I32_div_s(g-H, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return g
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
func Fn21122(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, f, u, h, g, v, w, x, d, y, z int32
	var e, i, A, j, k, B, l, C, D, E, F, n, G, H, I, o int32
	var J, K, L, N, O int32
	var p int64
	_, _ = q, H
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 69582765162500
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16202
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16203
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1571(m, c, f<<1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f < 1 {
		goto c
	}
	h = f
	g = l0 + 12
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16205
	v = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	w = Fn25510(m, 82571160)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16206
	z = 0
	e = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16207
	i = v + 128
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A <= i {
		goto e
	}
	j = 15
	k = -4
	B = *(*int32)(unsafe.Add(a, uint32((e+j)&k+i<<2)))
	l = 0
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = base.I32_div_s(d-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((d+j)&k))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16208
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	F = *(*int32)(unsafe.Add(a, _consts[150]))
	n = Fn2192(m, F, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16209
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	H = Fn1723(m, c, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = h + -1
	if o != 0 {
		h = o
		g = g + 1
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16210
	J = Fn1573(m, c)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 32
		return J
	}
a:
	return 0
e:
	Fn22930(m)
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
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, B, e, C, D, E, f, F, k, G, l, H, n int32
	var I, o, J, j, K, L, N, O int32
	var P, Q, R, d, S, g, p, q, r, c, T, h, s, t, u, U float64
	var i, v, w, x float64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 164260
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	Fn21256(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164262
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+152))
	f = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164263
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto e
	}
	P = *(*float64)(unsafe.Add(a, uint32(f)+16))
	Q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164264
	R = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	d = Fn21268(m, b, l1, k, R)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164265
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	S = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	g = Fn21268(m, b, l1, l, S)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		q = d
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto b
	}
	r = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164266
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	c = base.F64_mul(Q, float64(0.5))
	T = Fn21263(m, b, l1, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = base.F64_add(T, float64(10))
	if base.F64_ne(c, c) != 0 {
		t = c
		goto g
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
	u = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164267
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	U = Fn21263(m, b, l1, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = base.F64_add(U, float64(10))
	if base.F64_ne(c, c) != 0 {
		w = c
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto d
	}
	x = i
k:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 164268
	j = Fn22911(m, 83101624)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164269
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn13485(m, j, base.F64_add(u, x), base.F64_add(P, r))
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return j
	}
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = q
	goto i
b:
	if base.F64_ge(d, g) != 0 {
		goto l
	}
	p = g
m:
	q = p
	goto f
l:
	p = d
	goto m
g:
	u = t
	goto j
c:
	if base.F64_ge(c, h) != 0 {
		goto n
	}
	s = h
o:
	t = s
	goto g
n:
	s = c
	goto o
h:
	x = w
	goto k
d:
	if base.F64_ge(c, i) != 0 {
		goto p
	}
	v = i
q:
	w = v
	goto h
p:
	v = c
	goto q
}
func Fn21397(m *base.Module, l0 int32) {
	a := m.M
	var k, z, b, l, n, o, A, p, B, q, e, r, c, d, f, C int32
	var D, E, g, F, G, s, H, t, h, I, J, K, L, N, O, u int32
	var v, i, w, x, P, j, Q, R, y int32
	var S int64
	k = 0
	z = m.G0
	b = z - 208
	m.G0 = b
	l = -1
	n = k
	o = k
f:
	if l == 1 {
		c = n
		d = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	A = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if B == A {
		y = p
		goto c
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(q)
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	r = b + 12
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	c = q
	d = b + 188
g:
	if c != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 80841
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	if f != 0 {
		goto j
	}
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 208
	return
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	y = R
	goto c
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto k
a:
	O = int32(m.ExcTag)
	S = int64(m.ExcVals[0])
	m.ExcPending = 0
	if O == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
n:
	Fn21400(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(G)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if c != 1 {
		goto o
	}
	H = 0
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = H
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 80844
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t
	h = Fn22911(m, 83451528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 80845
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	Fn21399(m, h, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 80846
	Fn22925(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	Fn21398(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if E == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 80843
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	if g != 0 {
		goto n
	}
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
o:
	Fn95(m, s, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	u = int32(S)
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	w = b + 12
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x == 0 {
		goto e
	}
	if w == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == w {
		goto p
	}
	j = 0
q:
	if j != 0 {
		goto r
	}
	Fn95(m, i, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = j
	n = v
	o = d
	goto f
e:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j = x
	goto q
}
func Fn21599(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32, l5 float32, l6 float32) {
	a := m.M
	var q, r, b, s, c, t, d, u, e, v, f, w, g, x, h, y int32
	var i, z, j, A, k, B, l, C, n, D, o, E, F, p, G, H int32
	var I, J, K int32
	_, _ = q, I
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 404104882946049
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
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
b:
	d = Fn21524(m, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94090
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn21517(m, d, 32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94092
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn21524(m, e, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn21517(m, f, 32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn21524(m, g, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94098
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn21517(m, h, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94100
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn21524(m, i, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn21517(m, j, 32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94104
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = Fn21524(m, k, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94106
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = Fn21517(m, l, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = Fn21524(m, n, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94110
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	F = *(*int32)(unsafe.Add(a, _consts[152]))
	p = Fn21519(m, o, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94112
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = Fn21517(m, p, H)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21617(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32, l5 float32, l6 float32) {
	a := m.M
	var q, r, b, s, c, e, t, f, u, g, v, h, w, i, x, y int32
	var z, d, j, A, k, B, l, C, n, D, o, E, F, p, G, H int32
	var I, J, K, L int32
	_, _ = y, I
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 405681135943681
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == q {
		goto b
	}
	e = Fn21524(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn21517(m, e, 32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94459
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn21524(m, f, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94461
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn21517(m, g, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn21524(m, h, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94465
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	y = Fn21517(m, i, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94467
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = Fn21524(m, d, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn21517(m, j, 32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94471
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = Fn21524(m, k, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94473
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = Fn21517(m, l, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94475
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = Fn21524(m, n, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94477
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	F = *(*int32)(unsafe.Add(a, _consts[153]))
	p = Fn21519(m, o, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94479
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = Fn21517(m, p, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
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
a:
	return
}
func Fn21666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, t, b, u, e, v, f, c, w, n, d, h, i, x, o, p int32
	var y, j, q, g, k, z, r, A, s, B, C, D int32
	l = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90314
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90315
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = Fn1707(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90316
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90317
	c = Fn22907(m, 82491528, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 1 <= f {
		goto d
	}
	g = 0
e:
	if g != f {
		goto f
	}
	s = c
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return s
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
a:
	return 0
d:
	n = 0
	d = n
	h = (e + 13) & -2
	i = n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90318
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x <= i {
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	p = o & 65280
	if p == 61440 {
		goto i
	}
	if p != 0 {
		j = d
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90319
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90320
	if d < 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= d {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c+12+d))) = uint8(o)
	j = d + 1
j:
	q = i + 1
	if f != q {
		d = j
		h = h + 2
		i = q
		goto h
	}
	g = j
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90321
	k = Fn22907(m, 82491528, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	r = 0
	Fn1608(m, c, r, k, r, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	s = k
	goto g
}
func Fn21764(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, i, d, t, u, v, c, w, x, j, y, e, f int32
	var z, A, g, B, C, k, l, D, E, F, n, o, G, H, h, I int32
	var J, K, L, p, N, O int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		p = i
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91629
	t = *(*int32)(unsafe.Add(a, _consts[154]))
	u = Fn1714(m, d, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91630
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if w&1 != 0 {
		goto f
	}
	Fn21652(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91631
	j = Fn1709(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j < 1 {
		goto c
	}
	e = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91632
	f = Fn1702(m, c, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f < 128 {
		goto d
	}
	if uint32(f+-161) < 95 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91634
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == A {
		goto h
	}
	B = Fn21505(m, g, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
d:
	k = e + 1
	if j != k {
		e = k
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91635
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	D = *(*int32)(unsafe.Add(a, _consts[157]))
	E = Fn21506(m, l, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
i:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = base.I32_div_s(l0-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	p = h
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return p
h:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91636
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	G = Fn21506(m, o, n)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		h = G
		goto i
	}
a:
	return 0
}
func Fn21826(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, c, d, j, e, k, l, n, f, o, p, q, r, s int32
	var g int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == h {
		g = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170595
	e = Fn22911(m, 82578936)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn1804(m, e, d, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170597
	Fn21827(m, l0, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = s
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return
a:
	return
}
func Fn21827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, e, j, f, k, l, c, n, d, o, p, g, q int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = j + l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 170603
	Fn21826(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170604
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170605
	Fn1805(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170607
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	Fn22923(m, d, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = p
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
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
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	g = e
	goto d
a:
	return
}
func Fn22325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, c, r, d, s, e, t, u, g, v, h int32
	var w, x, i, y, z, j, A, B, k, C, D, E, F, G, H, I int32
	var l int64
	_ = y
	n = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 851314057674757
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	f = *(*int32)(unsafe.Add(a, _consts[159]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = f | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198213
	c = Fn22911(m, 83474392)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198214
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	d = Fn22911(m, 83496800)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198215
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	e = Fn22911(m, 83494752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198216
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if l0 != 0 {
		goto c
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198217
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = Fn22527(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198218
	h = 0
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+49)))
	Fn22530(m, e, l0, g, h, h, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198219
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 886180602183680
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	j = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	k = 2048
	C = base.I32_div_s(d-B, k)
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 198220
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(c-G, k)
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(j)
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 64
	return c
}
func Fn22403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, f, r, c, s, d, t, u, g, h, v, i, e int32
	var w, x, j, y, k, l, z, A, B, C int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 851095014342660
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	f = *(*int32)(unsafe.Add(a, _consts[159]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = f | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198162
	c = Fn22911(m, 83499616)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198163
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198164
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198165
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u <= 2 {
		goto b
	}
	g = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22521(m, d, l0, h, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198167
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn22911(m, 83494752)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x <= 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198169
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn22521(m, e, l0, j, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198170
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn22552(m, c, i, k, 5, float32(0.3), 1, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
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
func Fn22429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, d, t, e, u, v, c, g, w, h, i int32
	var x, j, y, z, k, l, A, B, C, D int32
	var n int64
	var E, o float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 852168756166660
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	f = *(*int32)(unsafe.Add(a, _consts[159]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = f | 1
	Fn22516(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198412
	d = Fn22911(m, 83500384)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198413
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 83494752)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198414
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198415
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v <= 2 {
		goto b
	}
	c = (l1 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198416
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22520(m, e, l0, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198417
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i <= 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 0 {
		goto e
	}
	k = i
	o = float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198420
	if k <= 3 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198421
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn22534(m, d, h, o, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return d
	}
a:
	return 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198418
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198419
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	E = Fn1983(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = z
	o = E
	goto f
}
func Fn22447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, f, r, c, s, d, t, u, e, g, v, h, w int32
	var i, j, x, y, k, l, z, A, B, C, D int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 853079289233412
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	f = *(*int32)(unsafe.Add(a, _consts[159]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = f | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198624
	c = Fn22911(m, 83480720)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198625
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198626
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198627
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u <= 3 {
		goto b
	}
	e = (l1 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198628
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22520(m, d, l0, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198629
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= 2 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198630
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn21983(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y <= 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198632
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	l = Fn21983(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198633
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn22068(m, c, h, j, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
func Fn22525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, p, q, r, s, t, d, u, v, e, w, x int32
	var y, c, z, A, h, B, C, f, D, i, j, E, F, G, H, I int32
	var J int32
	var g float32
	_, _ = E, G
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206960
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206961
	o = Fn22911(m, 82675720)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206962
	d = Fn22911(m, 83490080)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206963
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = float32(0)
	Fn22236(m, d, 1, g, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 5
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if l1 == e {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = z + A<<3
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(B+-8102) < 4294967292 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206964
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if 4294967291 < uint32(C+-8102) {
		i = l1
		goto e
	}
	f = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206965
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	i = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206967
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto c
	}
	E = Fn3482(m, c, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return
a:
	return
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206969
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	G = Fn3486(m, c, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, n, e, o, p, q, c, r, g, s, t, d, u, v int32
	var w, x, h, y, i, z, A int32
	var B, C, j, D, E, F, G, k float32
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 894448414228482
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == f {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	c = m.T0[q].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208256
	B = *(*float32)(unsafe.Add(a, uint32(l0)+36))
	C = Fn22243(m, g, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208257
	if c == 0 {
		goto b
	}
	j = base.F32_mul(C, base.F32_neg(B))
d:
	*(*float32)(unsafe.Add(a, uint32(c)+32)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != -1 {
		goto e
	}
	i = c
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return i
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	j = float32(0)
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208259
	d = Fn22911(m, 83472760)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208260
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn21863(m, d, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208261
	D = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = Fn22243(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208262
	if d == 0 {
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(d)+24)) = base.F32_mul(D, E)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != -1 {
		goto g
	}
	k = float32(0)
h:
	*(*float32)(unsafe.Add(a, uint32(d)+28)) = k
	i = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208263
	F = *(*float32)(unsafe.Add(a, uint32(l0)+44))
	G = Fn22243(m, h, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = base.F32_mul(F, G)
	goto h
}
func Fn22742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, n, b, o, p, d, c, q, r, e, s, t, f, u, g, v int32
	var w, h, x, i, y, z, j, A, B, C, k, D, E, F, G int32
	_, _ = l, B
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l4 != 0 {
		d = l4
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[160]))
	d = p
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200189
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200190
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200191
	e = Fn1572(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200193
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[161]))
	f = Fn1572(m, e, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200195
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	h = Fn1572(m, g, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200199
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200201
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[163]))
	j = Fn1572(m, i, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200203
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	B = Fn1572(m, j, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200204
	k = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200205
	Fn1605(m, l0, k)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn22842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, r, c, s, i, t, u, e, j, v, w int32
	var f, x, y, g, h, z, k, A, B, C, D int32
	var l int64
	var E, F float32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 874403801858052
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203590
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = Fn22004(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203591
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	c = Fn22911(m, 83472760)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203592
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int32)(unsafe.Add(a, _consts[164]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = i | 1
	Fn22574(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203594
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == u {
		goto b
	}
	j = Fn22237(m, e, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203595
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn21863(m, c, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203596
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83483616)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203598
	y = 0
	g = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == y {
		goto b
	}
	h = Fn22237(m, g, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203599
	if h == k {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 203600
	F = *(*float32)(unsafe.Add(a, uint32(h)+20))
	Fn22110(m, f, E, F, float32(0))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203601
	Fn21864(m, c, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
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
func Fn23071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, ah, b, ai, c, aj, ak, t, u, g, al, v, w, am, an, x int32
	var y, z, ao, A, B, h, ap, C, D, aq, ar, E, F, G, H, as int32
	var I, J, i, at, K, L, au, av, N, O, j, aw, P, Q, k, ax int32
	var R, S, ay, az, T, U, l, aA, V, W, n, aB, X, Y, aC, aD int32
	var Z, aa, o, p, aE, d, aF, aG, aH, e, aI, ab, q, r, ac, ad int32
	var aJ, ae, aK, s, aL, aM, aN, aO, af, ag, aP int32
	f = 0
	ah = m.G0
	b = ah - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16830
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	c = Fn23069(m, l1, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16831
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	ak = Fn25614(m, c)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t < 1 {
		goto c
	}
	u = t
	g = 0
o:
	al = base.I32_rem_u_s(ak+g, u)
	v = l0 + 4 + al<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	an = Fn25615(m, am, c)
	a = m.M
	if an != 0 {
		goto p
	}
	x = g + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= x {
		goto c
	}
	u = y
	g = x
	goto o
b:
	return 0
a:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16836
	aF = Fn25510(m, 82575928)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16837
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	e = Fn22907(m, aF, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab < 1 {
		goto q
	}
	q = d + 4
	r = (e + 15) & -4
	ac = ab
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16839
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	ad = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ae == ad {
		s = ad
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = aK
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = base.I32_div_s(e-aN, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aM+aO))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	af = 4
	ag = ac + -1
	if ag != 0 {
		q = q + af
		r = r + af
		ac = ag
		goto r
	}
q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aP
	m.G0 = b + 32
	return e
d:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aE
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16835
	aA = Fn25614(m, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V < 1 {
		goto e
	}
	W = V
	n = 0
u:
	aB = base.I32_rem_u_s(aA+n, W)
	X = l0 + 4 + aB<<3
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	aD = Fn25615(m, aC, c)
	a = m.M
	if aD != 0 {
		goto i
	}
	Z = n + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa <= Z {
		goto e
	}
	W = aa
	n = Z
	goto u
j:
	if z != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16832
	ao = Fn25614(m, l1)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A < 1 {
		goto f
	}
	B = A
	h = 0
v:
	ap = base.I32_rem_u_s(ao+h, B)
	C = l0 + 4 + ap<<3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = Fn25615(m, aq, l1)
	a = m.M
	if ar != 0 {
		goto w
	}
	E = h + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F <= E {
		goto f
	}
	B = F
	h = E
	goto v
c:
	z = 0
	goto j
p:
	z = v
	goto j
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16834
	aw = Fn25614(m, l1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P < 1 {
		goto g
	}
	Q = P
	k = 0
y:
	ax = base.I32_rem_u_s(aw+k, Q)
	R = l0 + 4 + ax<<3
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	az = Fn25615(m, ay, l1)
	a = m.M
	if az != 0 {
		goto z
	}
	T = k + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U <= T {
		goto g
	}
	Q = U
	k = T
	goto y
k:
	if G != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16833
	H = *(*int32)(unsafe.Add(a, _consts[167]))
	as = Fn25614(m, H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I < 1 {
		goto h
	}
	J = I
	i = 0
A:
	at = base.I32_rem_u_s(as+i, J)
	K = l0 + 4 + at<<3
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	av = Fn25615(m, au, H)
	a = m.M
	if av != 0 {
		goto B
	}
	N = i + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O <= N {
		goto h
	}
	J = O
	i = N
	goto A
f:
	G = 0
	goto k
w:
	G = C
	goto k
l:
	if j != 0 {
		p = j
		goto d
	}
	d = f
	goto a
h:
	j = 0
	goto l
B:
	j = K
	goto l
m:
	if l != 0 {
		p = l
		goto d
	}
	d = f
	goto a
g:
	l = 0
	goto m
z:
	l = R
	goto m
n:
	if o == 0 {
		d = f
		goto a
	}
	p = o
	goto d
e:
	o = 0
	goto n
i:
	o = X
	goto n
	goto i
}
func Fn23138(m *base.Module, l0 int64) {
	a := m.M
	var b, D, E, F, q, G, H, I, J, K, r, f, s, e, L, N int64
	var O int64
	var P, Q, R, i, t, u, j, v, S, T, w, U, c, V, W, x int32
	var X, Y, y, k, Z, aa, g, ab, ac, ad, ae, l, n, af, ag, ah int32
	var ai, aj, z, ak, al, am, d, an, A, ao, ap, B, o, aq, ar, h int32
	var as, at, au, av, p, aw, ax, C, ay, az, aA, aB, aC int32
	_, _, _, _, _ = P, Q, aw, aA, aB
	b = *(*int64)(unsafe.Add(a, _consts[168]))
	if l0 == b {
		goto a
	}
	if l0 <= b {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, _consts[168]))
	if l0 == D {
		goto g
	}
	Fn25585(m, l0)
	a = m.M
	P = 0
	E = base.I64_div_s(l0, int64(16))
	*(*uint32)(unsafe.Add(a, _consts[172])) = uint32(E)
	*(*int64)(unsafe.Add(a, _consts[168])) = l0
	F = base.I64_div_s(l0, int64(2048))
	*(*int32)(unsafe.Add(a, _consts[173])) = base.I32_wrap_i64(F) + 1
g:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, _consts[175])) = R
	q = 2048
	G = base.I64_div_s(b, q)
	i = base.I32_wrap_i64(G)
	t = 1
	H = *(*int64)(unsafe.Add(a, _consts[168]))
	I = base.I64_div_s(H, q)
	u = base.I32_wrap_i64(I)
	if u+t <= i+t {
		goto h
	}
	j = i<<1 + 2
	v = u - i
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*uint16)(unsafe.Add(a, uint32(T+j))) = uint16(S)
	w = v + -1
	if w != 0 {
		j = j + 2
		v = w
		goto i
	}
h:
	U = 0
	c = *(*int32)(unsafe.Add(a, _consts[169]))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == U {
		goto j
	}
	W = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == W {
		goto k
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Y + x<<3
	k = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if k == X {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if Z&240 != 0 {
		goto m
	}
	g = 4
n:
	ab = base.I32_rem_u_s(g+11, g)
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = (g - ab + ac*g + 18) & -8
b:
	n = c + l
	*(*int32)(unsafe.Add(a, _consts[169])) = n
	J = l0 - b
	*(*uint32)(unsafe.Add(a, uint32(n)+4)) = uint32(J)
	af = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	ag = *(*int32)(unsafe.Add(a, _consts[175]))
	ah = *(*int32)(unsafe.Add(a, _consts[170]))
	ai = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(ag+ah<<2))) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[170]))
	z = 1
	*(*int32)(unsafe.Add(a, _consts[170])) = aj + z
	ak = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = ak + z
	return
a:
	return
f:
	am = 0
	d = *(*int32)(unsafe.Add(a, _consts[169]))
	K = int64(*(*int32)(unsafe.Add(a, _consts[10])))
	r = base.I64_extend_i32_s(d) - K
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == am {
		f = r
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 0 {
		goto p
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	B = ap + A<<3
	o = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if o == ao {
		goto q
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if aq&240 != 0 {
		goto r
	}
	h = 4
s:
	as = base.I32_rem_u_s(h+11, h)
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = (h - as + at*h + 18) & -8
c:
	f = r + base.I64_extend_i32_s(p)
o:
	if f <= l0 {
		goto t
	}
	if f != b {
		s = f
		goto d
	}
	goto a
j:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al + base.I32_wrap_i64(l0-b)
	return
k:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = ae
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, uint32(y)+8))
	l = ad
	goto b
m:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	g = aa
	goto n
p:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = av
	goto c
q:
	au = *(*int32)(unsafe.Add(a, uint32(B)+8))
	p = au
	goto c
r:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+8))
	h = ar
	goto s
e:
	L = *(*int64)(unsafe.Add(a, _consts[168]))
	if e == L {
		goto u
	}
	Fn25585(m, e)
	a = m.M
	aA = 0
	N = base.I64_div_s(e, int64(16))
	*(*uint32)(unsafe.Add(a, _consts[172])) = uint32(N)
	*(*int64)(unsafe.Add(a, _consts[168])) = e
	O = base.I64_div_s(e, int64(2048))
	*(*int32)(unsafe.Add(a, _consts[173])) = base.I32_wrap_i64(O) + 1
u:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, _consts[175])) = aC
	goto a
v:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az + base.I32_wrap_i64(l0-b)
	e = l0
	goto e
d:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[170]))
	C = -1
	*(*int32)(unsafe.Add(a, _consts[170])) = ax + C
	ay = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = ay + C
	e = s
	goto e
t:
	if l0 != f {
		goto v
	}
	s = l0
	goto d
}
func Fn23494(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, s, t, h, i, u, c, v, w, x, d int32
	var y, e, z, j, A, B, k, C, f, D, l, E, F, G, H, I int32
	var n int64
	_, _ = o, A
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 127663607906308
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[177]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = g | 1
	Fn23481(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29725
	s = Fn24207(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29726
	h = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = Fn24180(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29727
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29728
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29729
	x = *(*int32)(unsafe.Add(a, _consts[179]))
	d = Fn1572(m, c, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29731
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29733
	if e == j {
		goto b
	}
	A = Fn1586(m, e, 39)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29734
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29735
	f = Fn24163(m, h, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29737
	if f == l {
		goto b
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 29738
	F = Fn24209(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
}
func Fn23656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, g, d, h, s, t, u, c, v int32
	var w, i, e, x, j, y, z, A, B, C, D, E, F, f, G, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36674
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	if o&1 != 0 {
		goto e
	}
	Fn23502(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36675
	q = *(*int32)(unsafe.Add(a, _consts[180]))
	Fn23484(m, q, l2, 0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36676
	if l2 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36677
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if g <= 0 {
		goto b
	}
	d = (l2 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-2535) < 2 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36678
	c = Fn22911(m, 83684952)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36679
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36680
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn23496(m, l1, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	j = Fn3476(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36683
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	f = c
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return f
a:
	return 0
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
f:
	F = *(*int32)(unsafe.Add(a, _consts[181]))
	f = F
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36684
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D <= 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	f = E
	goto d
}
func Fn24080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, c, h, o, p, q, r, s, t, u, v, i, w int32
	var f, x, y, j, z, g, A, B, C, D, E, F int32
	var d, e float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 159974646874114
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	Fn23967(m, h, l2, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37248
	d = Fn23956(m, l2, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37250
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	e = m.T0[t].(func(*base.Module, int32, float64) float64)(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if o&255 == 0 {
		goto c
	}
	if base.F64_eq(e, e) != 0 {
		goto c
	}
	if base.F64_ne(d, d) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37251
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	i = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	w = *(*int32)(unsafe.Add(a, _consts[183]))
	f = Fn24163(m, i, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37253
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37255
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37256
	j = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	z = *(*int32)(unsafe.Add(a, _consts[185]))
	g = Fn24163(m, j, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	Fn22925(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37259
	C = Fn1980(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return C
}
func Fn24452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, d, k, l, n, f, e, o, p, q, r, c, s int32
	var t, u, v, w, x, y, z, A, g, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35158
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = Fn22911(m, 83698008)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35159
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn24445(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35160
	Fn24451(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35162
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	e = Fn4076(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35164
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+224))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35165
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35166
	t = *(*int32)(unsafe.Add(a, _consts[5]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35167
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	g = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35168
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	C = Fn24449(m, l0, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35169
	Fn24454(m, l0, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35166
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+108))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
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
}
func Fn24672(m *base.Module, l0 int64) int32 {
	a := m.M
	var B, C, b, D, d, E, F, f, G, H, o, e, I, J, K, g int32
	var L, N, c, O, P, Q, R, S, T int32
	var h, p, i, j, q, r, s, k, t, l, u, v, w, U, x, y int64
	var n, V, W, X, Y, Z, aa, z, A int64
	_ = G
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 32656
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	h = 86400
	p = base.I64_div_s(l0, h)
	i = p - base.I64_extend_i32_u(base.B2i32(h^l0 < 0)&base.B2i32(p*h != l0))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32657
	j = 86400
	q = 0
	r = base.I64_rem_s(l0, j)
	if r != q {
		goto c
	}
	s = q
d:
	k = (j^l0)>>63&s + r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32658
	d = Fn24671(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32659
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	t = i + 3
	l = 7
	u = 0
	v = base.I64_rem_s(t, l)
	if v != u {
		goto e
	}
	w = u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32660
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32662
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F <= 0 {
		goto b
	}
	f = (d + 19) & -8
	U = *(*int64)(unsafe.Add(a, uint32(f)))
	G = 0
	H = m.G0
	o = 16
	e = H - o
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 140243567116288
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	x = U - base.I64_extend_i32_u(int32(1))
	y = Fn2103(m, x, 400)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = e + o
	K = base.I32_div_s(int32(1532), int32(5))
	n = y*-400 + x
	V = base.I64_div_s(n, int64(4))
	W = base.I64_div_s(n, int64(-100))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32663
	g = Fn22907(m, 82492808, 9)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N <= 0 {
		goto b
	}
	c = (g + 19) & -8
	X = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32665
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O <= 1 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32666
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P <= 2 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	Z = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = (l^t)>>63&w + v
	aa = base.I64_rem_s(k, int64(60))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aa
	z = 3600
	A = base.I64_div_s(k, z)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i - (base.I64_extend_i32_s(K+0) + y*146097 + V + n*365 + W + -719468) + 1
	R = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(k-A*z)), int32(60))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend16_s(base.I64_extend_i32_u(R))
	m.G0 = b + 32
	return g
c:
	s = j
	goto d
a:
	return 0
e:
	w = l
	goto f
b:
	Fn22930(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
func Fn24762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, h, n, c, o, p, q, e, r, s, t, u, v int32
	var i, w, d, x, y, z, f, A, B, C, D, E, g, F, G, H int32
	var I int32
	_, _, _, _, _ = j, s, u, B, D
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109253
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	h = Fn1583(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109254
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109255
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109256
	q = *(*int32)(unsafe.Add(a, _consts[186]))
	e = Fn1572(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109258
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = Fn1572(m, e, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109259
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109260
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn1583(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109261
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109263
	z = *(*int32)(unsafe.Add(a, _consts[187]))
	f = Fn1572(m, d, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	B = Fn1572(m, f, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109266
	D = Fn1573(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109267
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn22911(m, 82591976)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109268
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1610(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109269
	Fn22925(m, g)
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
func Fn25299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aA, d, w, O, x, c, b, f, y, P, Q, i, H, z, A, R int32
	var S, T, j, k, l, aB, I, U, V, B, W, X, Y, Z, C, aa int32
	var ab, ac, aC, aD, n, o, D, ad, ae, aE, af, ag, ah, ai, E, J int32
	var K, e, aj, p, q, g, r, h, ak, aF, al, aG, am, an, ao, ap int32
	var s, aq, ar, aH, L, as, at, au, av, t, aw, ax, aI, N, ay, az int32
	var F, G, aJ, aK, u, v int32
	aA = m.G0
	d = aA - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = w >> 31 & w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	if w < 1 {
		goto a
	}
	x = w
	c = O
i:
	if c < x {
		goto j
	}
	u = x
	v = c
d:
	if v < u {
		x = u
		c = v
		goto i
	}
a:
	m.G0 = d + 16
	return
j:
	b = x
	f = c
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = y + f
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(Q) < 28 {
		goto l
	}
	if Q != 30 {
		goto m
	}
	if f < -1 {
		goto n
	}
	i = f + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if b < i {
		goto p
	}
	H = b
q:
	z = i
r:
	if H != z {
		goto s
	}
	u = b
	v = H
	goto d
l:
	D = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ad != 12 {
		af = ad
		goto h
	}
	if b <= D {
		af = 256
		goto h
	}
	ae = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y+D))))
	ag = ae
	ah = aE | 256
t:
	if ah != l1 {
		u = b
		v = ag
		goto d
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	E = f - c
	if E|c < ai {
		goto a
	}
	if b < c {
		goto a
	}
	if b-c < E {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y + c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	if E < 1 {
		goto a
	}
	J = l3
	K = 1
u:
	e = d + 4
	aj = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q <= p {
		F = aj
		goto b
	}
	g = p + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(r+p))))
	if 214 < uint32((h+-32)&255) {
		goto v
	}
	G = h + -139
e:
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	if uint32(l2) <= uint32(K) {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ < aK {
		J = J + 4
		K = K + 1
		goto u
	}
	goto a
f:
	if o < n {
		b = n
		f = o
		goto k
	}
	u = n
	v = o
	goto d
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k <= j {
		goto c
	}
	l = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aB+j))))
	if 214 < uint32((I+-32)&255) {
		goto w
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = aC
	o = aD
	goto f
n:
	i = b
	goto o
p:
	H = i
	goto q
s:
	A = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y+z))))
	S = 15
	if R&S == S {
		n = b
		o = A
		goto f
	}
	T = 240
	if R&T != T {
		z = A
		goto r
	}
	n = b
	o = A
	goto f
c:
	goto g
w:
	U = base.I32_extend8_s(I)
	if -6 < U {
		goto x
	}
	if k <= l {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 2
y:
	goto g
x:
	if -2 < U {
		goto z
	}
	if k <= l {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 2
A:
	goto g
z:
	switch I + -28 {
	case 0:
		goto B
	case 1:
	default:
		goto c
	}
	Z = 4
	C = l
C:
	if k <= C {
		ab = C
		goto D
	}
	aa = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	ab = aa
D:
	ac = Z + -1
	if ac != 0 {
		Z = ac
		C = ab
		goto C
	}
	goto c
B:
	V = 0
	B = l
E:
	if k <= B {
		X = B
		goto F
	}
	W = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	X = W
F:
	Y = 1
	if V&Y == 0 {
		V = Y
		B = X
		goto E
	}
	goto c
h:
	ag = D
	ah = af
	goto t
b:
	G = F
	goto e
v:
	ak = base.I32_extend8_s(h)
	if -6 < ak {
		goto G
	}
	if q <= g {
		al = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p + 2
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r+g))))
	al = aF
H:
	G = h<<8 + al + -63124
	goto e
G:
	if -2 < ak {
		goto I
	}
	if q <= g {
		am = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p + 2
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r+g))))
	am = aG
J:
	G = 64148 - (h<<8 | am)
	goto e
I:
	switch h + -28 {
	case 0:
		goto K
	case 1:
	default:
		F = aj
		goto b
	}
	au = 0
	av = 4
	t = g
L:
	aw = au << 8
	if q <= t {
		N = aw
		ay = t
		goto M
	}
	ax = t + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ax
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r+t))))
	N = aw | aI
	ay = ax
M:
	az = av + -1
	if az != 0 {
		au = N
		av = az
		t = ay
		goto L
	}
	F = N
	goto b
K:
	an = 0
	ao = an
	ap = an
	s = g
N:
	aq = ao << 8
	if q <= s {
		L = aq
		as = s
		goto O
	}
	ar = s + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	L = aq | aH
	as = ar
O:
	at = 1
	if ap&at == 0 {
		ao = L
		ap = at
		s = as
		goto N
	}
	F = L
	goto b
}
func Fn25363(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, B, bE, e, bF, bG, bH, aa, ab, ac, ad, bI, bJ, bK, C, D int32
	var ae, af, ag, bL, ah, bM, bN, t, b, bO, bP, E, bQ, ai, aj, F int32
	var l, ak, bR, al, bS, am, n, G, H, an, bT, ao, bU, bV, bW, I int32
	var J, K, L, bX, bY, ap, bZ, aq, b0, ar, as, at, au, av, b1, f int32
	var b2, b3, b4, aw, ax, ay, az, b5, b6, b7, N, O, aA, aB, aC, b8 int32
	var aD, b9, ca, u, P, o, Q, aE, aF, aG, cb, cc, aH, cd, ce, cf int32
	var aI, cg, ch, ci, cj, ck, cl, cm, p, cn, d, aJ, aK, aL, aM, aN int32
	var R, co, cp, v, cq, cr, aO, aP, cs, ct, S, aQ, aR, cu, cv, aS int32
	var aT, cw, aU, cx, aV, aW, j, q, w, aX, aY, aZ, a0, a1, a2, cy int32
	var a3, T, a4, a5, a6, cz, a7, U, a8, cA, c, a9, ba, bb, cB, cC int32
	var bc, bd, cD, cE, cF, cG, V, be, bf, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, bg, cX, bh, h, W, r, X int32
	var bi, bj, bk, cY, cZ, bl, c0, c1, c2, bm, c3, c4, c5, g, k, s int32
	var Y, Z, bn, bo, bp, bq, br, c6, bs, bt, x, y, bu, bv, bw, bx int32
	var z, A, c7, by, bz, c8, bA, c9, bB, da, db, dc, bC, dd, de, df int32
	var i int32
	var dg, dh, di, dj, dk, dl, dm, dn int64
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if bD == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = m.G0
	e = bE - 16
	m.G0 = e
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bF != 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + 11796480
	bG = Fn25366(m, l0, 0)
	a = m.M
	t = bG
e:
	m.G0 = e + 16
	if t != 0 {
		i = t
		goto a
	}
	b = l0 + 64
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = bO - bP
	if E < 1 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = bQ + E
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ai) <= uint32(aj) {
		n = 0
		goto d
	}
	F = aj
k:
	l = F + int32(uint32(F)>>1) + 16
	if uint32(l) < uint32(ai) {
		F = l
		goto k
	}
	ak = -3
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = Fn89(m, bR, l<<3)
	a = m.M
	if al == 0 {
		n = ak
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = Fn89(m, bS, l)
	a = m.M
	if am == 0 {
		n = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = 0
d:
	if n != 0 {
		i = n
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if H <= an {
		ar = G
		as = an
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ao = 3
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	I = bT + G<<(uint(ao)%32)
	J = bU + G
	K = bW + H<<(uint(ao)%32) + -8
	L = H + bV + -1
m:
	dg = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(I))) = dg
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bY = bX & 243
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bY)
	ap = K + -8
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(bZ+aq<<3) <= uint32(ap) {
		I = I + 8
		J = J + 1
		K = ap
		L = L + -1
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = b0
	as = aq
l:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+108)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ar + E
j:
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	av = au + 11796480
	b1 = m.G0
	f = b1 - 16
	m.G0 = f
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b2 != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au + 23592960
	b3 = Fn25366(m, l0, 0)
	a = m.M
	u = b3
f:
	m.G0 = f + 16
	if u != 0 {
		i = u
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(o+1) < uint32(P) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
p:
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	return 0
a:
	return i
h:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cj != ck {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cl == cm {
		goto r
	}
q:
	p = l0 + 28
	cn = m.G0
	d = cn - 16
	m.G0 = d
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ - aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL - aM
	if aJ != aK {
		goto s
	}
	if aL == aM {
		j = 0
		goto c
	}
s:
	aN = d + 8
	R = Fn25333(m, aN)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = Fn25329(m, co, cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn25334(m, aN, cq, v+5898240)
	a = m.M
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if cr == 0 {
		goto t
	}
	aO = Fn25352(m, l0, v, R)
	a = m.M
	if aO == 0 {
		goto g
	}
	j = aO
c:
	m.G0 = d + 16
	if j != 0 {
		i = j
		goto a
	}
r:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = q - w
	aY = -11796479
	if aY < aX {
		goto u
	}
	aZ = aY
v:
	a0 = w + aZ
	a1 = base.B2i32(a0 != q)
	a2 = 23592960
	cy = base.I32_div_u_s(a0-(q+a1), a2)
	a3 = q + (cy+a1)*a2
	T = a3 - w
	a4 = 11796480
	if T < a4 {
		goto w
	}
	a5 = a4
x:
	a6 = a3 - (w + a5) + 23592959
	cz = base.I32_rem_u_s(a6, int32(23592960))
	a7 = cz - a6 + T
	if a7 == 0 {
		goto y
	}
	U = int32(uint32(a7) >> 31)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cA = m.G0
	c = cA - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	a9 = U*-11796480 + 5898240
	ba = l0 + U*28
	bb = ba + 64
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = Fn25335(m, cB, cC)
	a = m.M
	bd = base.I32_div_s(bc, int32(2))
	if a8 == 0 {
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+80)))
	if cD&255 == 0 {
		goto b
	}
	if uint32(bc+-11763714) < 4271439869 {
		goto b
	}
	Fn25331(m, c+8, bd)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = Fn25323(m, cE, cF, cG)
	a = m.M
	if V == 0 {
		goto b
	}
	be = V >> 31
	bf = V ^ be - be
	if a8 < bf {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bf <= cH {
		goto z
	}
b:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25334(m, c, cI, cJ+a9)
	a = m.M
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(bb)+16)) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cN + cO
A:
	bg = Fn25354(m, bb, c, 0)
	a = m.M
	m.G0 = c + 16
	if bg != 0 {
		i = bg
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bh = Fn25357(m, l0, U^1, cX)
	a = m.M
	if bh != 0 {
		i = bh
		goto a
	}
y:
	h = l0 + 64
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(r+1) < uint32(W) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
C:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = -1
	g = l0 + 92
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Y = s + 1
	if uint32(Y) < uint32(k) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
E:
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(df)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = -1
	i = 0
	goto a
i:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn25334(m, e+8, bH, B)
	a = m.M
	aa = l0 + 64
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bI != 2 {
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = bJ + ad
	D = ab + ac
G:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	ae = C + ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	af = D - ad
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ag = Fn25354(m, aa, e, 0)
	a = m.M
	if ag != 0 {
		t = ag
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL<<(uint(ah)%32) - af
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bM<<(uint(ah)%32) - ae
	bN = Fn25354(m, aa, e, 0)
	a = m.M
	t = bN
	goto e
F:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = bK
	D = ab
	goto G
n:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn25334(m, f+8, b4, av)
	a = m.M
	aw = l0 + 64
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b5 != 2 {
		goto H
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = b6 + az
	O = ax + ay
I:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	aA = N + ay
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	aB = O - az
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = Fn25354(m, aw, f, 0)
	a = m.M
	if aC != 0 {
		u = aC
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8<<(uint(aD)%32) - aB
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b9<<(uint(aD)%32) - aA
	ca = Fn25354(m, aw, f, 0)
	a = m.M
	u = ca
	goto f
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = b7
	O = ax
	goto I
o:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = 3
	di = *(*int64)(unsafe.Add(a, uint32(aE+Q<<(uint(aF)%32))))
	*(*int64)(unsafe.Add(a, uint32(aE+o<<(uint(aF)%32)))) = di
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aG+Q))))
	*(*uint8)(unsafe.Add(a, uint32(aG+o))) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aH = cc + o
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	ce = cd | 4
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = cf + P + -2
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	ch = cg | 8
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(ch)
	goto p
g:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = 64
	aQ = cs
	aR = ct
J:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aR + cu
	cv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ + cv
	aS = Fn25354(m, l0+S, d, 1)
	a = m.M
	if aS != 0 {
		j = aS
		goto c
	}
	aT = 0
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = aT - cw
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = aT - cx
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV
	aW = S + 28
	if aW != 120 {
		S = aW
		aQ = aV
		aR = aU
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	dj = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dj
	j = 0
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	aP = Fn25353(m, l0, R)
	a = m.M
	if aP != 0 {
		j = aP
		goto c
	}
	goto g
u:
	aZ = aX
	goto v
w:
	a5 = T
	goto x
z:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cS = Fn25324(m, cQ, cR)
	a = m.M
	Fn25334(m, c, cS, cP+(bd+a9))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cV + cW
	goto A
B:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bj = 3
	dk = *(*int64)(unsafe.Add(a, uint32(bi+X<<(uint(bj)%32))))
	*(*int64)(unsafe.Add(a, uint32(bi+r<<(uint(bj)%32)))) = dk
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bk+X))))
	*(*uint8)(unsafe.Add(a, uint32(bk+r))) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = cZ + r
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	c1 = c0 | 4
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = c2 + W + -2
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	c4 = c3 | 8
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(c4)
	goto C
D:
	Z = k + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = 3
	bp = s << (uint(bo) % 32)
	bq = Z << (uint(bo) % 32)
	dl = *(*int64)(unsafe.Add(a, uint32(bn+bq)))
	*(*int64)(unsafe.Add(a, uint32(bn+bp))) = dl
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(br+Z))))
	*(*uint8)(unsafe.Add(a, uint32(br+s))) = uint8(c6)
	bs = bp + 8
	if bq+-8 <= bs {
		goto K
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = bt + bs
	y = k<<3 + bt + -24
L:
	dm = *(*int64)(unsafe.Add(a, uint32(x)))
	bu = 8
	bv = y + bu
	dn = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(x))) = dn
	*(*int64)(unsafe.Add(a, uint32(bv))) = dm
	bw = x + bu
	if uint32(bw) < uint32(y) {
		x = bw
		y = y + -8
		goto L
	}
K:
	if k+-2 <= Y {
		goto M
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = bx + Y
	A = k + bx + -3
N:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	by = 1
	bz = A + by
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(c7)
	bA = z + by
	if uint32(bA) < uint32(A) {
		z = bA
		A = A + -1
		goto N
	}
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bB = c9 + s
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	db = da | 4
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(db)
	dc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = dc + k + -2
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	de = dd | 8
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(de)
	goto E
}
func Fn25403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, I, l, J, K, L, N, O, P, Q, n int32
	var R, o, S, T, p, q, r, U, s, V, W, X, Y, t, Z, aa int32
	var ab, c, ac, e int64
	var ad, u, v, f, g, d, ae, w, x, y, z, h, A, i, B, C float32
	var af, j, k float32
	D = m.G0
	b = D - 16
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if E != 1 {
		l = 0
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32))(m, F, 0, l2, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = I
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ab
	ad = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	*(*float32)(unsafe.Add(a, uint32(l0)+12)) = ad
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(l)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
f:
	m.G0 = b + 16
	return
d:
	u = *(*float32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	f = base.F32_sub(base.F32_reinterpret_i32(base.I32_wrap_i64(c)), v)
	g = base.F32_sub(base.F32_reinterpret_i32(base.I32_wrap_i64(int64(uint64(c)>>32))), u)
	d = base.F32_sqrt(base.F32_add(base.F32_mul(f, f), base.F32_mul(g, g)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = base.I32_rem_s(L, N)
	ae = *(*float32)(unsafe.Add(a, uint32(K+O<<2)))
	w = *(*float32)(unsafe.Add(a, uint32(l0)+12))
	x = base.F32_sub(ae, w)
	if base.F32_gt(d, x) != 0 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if P != 0 {
		C = d
		goto b
	}
	e = c
	j = d
	k = w
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*float32)(unsafe.Add(a, uint32(l0)+12)) = base.F32_add(j, k)
	goto f
a:
	return
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[Z].(func(*base.Module, int32, int32, int32, int32))(m, Y, t, b+8, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	af = *(*float32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	e = ac
	j = C
	k = af
	goto c
g:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	n = Q
	y = float32(0)
	z = x
h:
	h = base.F32_add(y, z)
	A = base.F32_div(h, d)
	*(*float32)(unsafe.Add(a, uint32(b)+4)) = base.F32_add(u, base.F32_mul(g, A))
	*(*float32)(unsafe.Add(a, uint32(b))) = base.F32_add(v, base.F32_mul(f, A))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[S].(func(*base.Module, int32, int32, int32, int32))(m, R, n&o, b, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	q = 1
	r = p ^ q
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(r)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = U + q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	i = base.F32_sub(d, h)
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = base.I32_rem_s(s, W)
	B = *(*float32)(unsafe.Add(a, uint32(V+X<<2)))
	if base.F32_gt(i, B) != 0 {
		n = r
		y = h
		z = B
		goto h
	}
	if p&1 != 0 {
		e = c
		j = i
		k = float32(0)
		goto c
	}
	C = i
	goto b
}
func Fn25438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, S, T, b, f, i, j, s, k, l, c, n, t, o, u int32
	var U, v, d, g, w, x, p, y, V, z, e, h, A, W, B, X int32
	var C, Y, D, E, F, G, H, I, Z, J, K, L, N, aa int32
	var O, P, Q, R int64
	if l1 == 4 {
		return l0
	}
	q = 4
	r = 0
	S = Fn25443(m, q, l2, l3, r)
	a = m.M
	if S != 0 {
		goto c
	}
	b = 0
d:
	if b == 0 {
		goto e
	}
	if l3 < 1 {
		goto f
	}
	f = l1<<3 | 4
	if 28 < uint32(f) {
		goto b
	}
	if int32(1)<<(uint(f)%32)&269488128 == 0 {
		goto b
	}
	i = l2 + -1
	j = 0
g:
	s = j * l2
	k = b + s<<2
	l = l0 + s*l1
	if f == 20 {
		goto h
	}
	if f == 28 {
		goto i
	}
	if i < 0 {
		goto a
	}
	c = k
	n = l
	t = l2
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(o)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(o)
	U = 255
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(o)
	v = t + -1
	if v != 0 {
		c = c + 4
		n = n + u
		t = v
		goto j
	}
a:
	E = j + 1
	if E != l3 {
		j = E
		goto g
	}
f:
	if l0 == 0 {
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	F = base.I32_wrap_i64(O)
	G = int32(1) << (uint(F) % 32)
	Fn86(m, l0-G, int32(int64(G)+int64(base.I32_wrap_i64(int64(uint64(O)>>5)))), F)
	a = m.M
k:
	return b
b:
	if l0 == 0 {
		goto l
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	J = base.I32_wrap_i64(Q)
	K = int32(1) << (uint(J) % 32)
	Fn86(m, l0-K, int32(int64(K)+int64(base.I32_wrap_i64(int64(uint64(Q)>>5)))), J)
	a = m.M
l:
	if b == 0 {
		goto m
	}
	R = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	L = base.I32_wrap_i64(R)
	N = int32(1) << (uint(L) % 32)
	Fn86(m, b-N, int32(int64(N)+int64(base.I32_wrap_i64(int64(uint64(R)>>5)))), L)
	a = m.M
m:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = 68805656
	return aa
e:
	if l0 == 0 {
		goto n
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	H = base.I32_wrap_i64(P)
	I = int32(1) << (uint(H) % 32)
	Fn86(m, l0-I, int32(int64(I)+int64(base.I32_wrap_i64(int64(uint64(P)>>5)))), H)
	a = m.M
n:
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = 68771575
	return Z
c:
	T = Fn83(m, l2*q*l3+r)
	a = m.M
	b = T
	goto d
i:
	if i < 0 {
		goto a
	}
	e = k
	h = l
	A = l2
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(W)
	B = 3
	X = 255
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(X)
	C = 1
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h+C))))
	*(*uint16)(unsafe.Add(a, uint32(e+C))) = uint16(Y)
	D = A + -1
	if D != 0 {
		e = e + 4
		h = h + B
		A = D
		goto o
	}
	goto a
h:
	if i < 0 {
		goto a
	}
	d = k
	g = l
	w = l2
p:
	x = 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(d+x))) = uint8(p)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(d+y))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g+y))))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(V)
	z = w + -1
	if z != 0 {
		d = d + 4
		g = g + x
		w = z
		goto p
	}
	goto a
	goto a
}
func Fn25439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, i, S, b, f, j, k, s, l, n, c, o, t, p, u, T int32
	var v, d, g, w, x, q, y, U, z, e, h, A, V, B, W, C int32
	var X, D, E, F, G, H, I, Y, J, K, L, N, Z int32
	var O, P, Q, R int64
	r = l2 * l3 << 3
	i = Fn84(m, r+16, 4)
	a = m.M
	if i == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(r)<<5 | 4
	b = i + 16
d:
	if b == 0 {
		goto e
	}
	if l3 < 1 {
		goto f
	}
	f = l1<<3 | 4
	if 28 < uint32(f) {
		goto b
	}
	if int32(1)<<(uint(f)%32)&269488128 == 0 {
		goto b
	}
	j = l2 + -1
	k = 0
g:
	s = k * l2
	l = b + s<<3
	n = l0 + s*l1<<1
	if f == 20 {
		goto h
	}
	if f == 28 {
		goto i
	}
	if j < 0 {
		goto a
	}
	c = l
	o = n
	t = l2
j:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(p)
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(c+u))) = uint16(p)
	T = 65535
	*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	v = t + -1
	if v != 0 {
		c = c + 8
		o = o + u
		t = v
		goto j
	}
a:
	E = k + 1
	if E != l3 {
		k = E
		goto g
	}
f:
	if l0 == 0 {
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	F = base.I32_wrap_i64(O)
	G = int32(1) << (uint(F) % 32)
	Fn86(m, l0-G, int32(int64(G)+int64(base.I32_wrap_i64(int64(uint64(O)>>5)))), F)
	a = m.M
k:
	return b
b:
	if l0 == 0 {
		goto l
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	J = base.I32_wrap_i64(Q)
	K = int32(1) << (uint(J) % 32)
	Fn86(m, l0-K, int32(int64(K)+int64(base.I32_wrap_i64(int64(uint64(Q)>>5)))), J)
	a = m.M
l:
	if b == 0 {
		goto m
	}
	R = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	L = base.I32_wrap_i64(R)
	N = int32(1) << (uint(L) % 32)
	Fn86(m, b-N, int32(int64(N)+int64(base.I32_wrap_i64(int64(uint64(R)>>5)))), L)
	a = m.M
m:
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = 68805656
	return Z
e:
	if l0 == 0 {
		goto n
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	H = base.I32_wrap_i64(P)
	I = int32(1) << (uint(H) % 32)
	Fn86(m, l0-I, int32(int64(I)+int64(base.I32_wrap_i64(int64(uint64(P)>>5)))), H)
	a = m.M
n:
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = 68771575
	return Y
c:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = 48
	b = S
	goto d
i:
	if j < 0 {
		goto a
	}
	e = l
	h = n
	A = l2
o:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(V)
	B = 6
	W = 65535
	*(*uint16)(unsafe.Add(a, uint32(e+B))) = uint16(W)
	C = 2
	X = *(*int32)(unsafe.Add(a, uint32(h+C)))
	*(*int32)(unsafe.Add(a, uint32(e+C))) = X
	D = A + -1
	if D != 0 {
		e = e + 8
		h = h + B
		A = D
		goto o
	}
	goto a
h:
	if j < 0 {
		goto a
	}
	d = l
	g = n
	w = l2
p:
	x = 4
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(d+x))) = uint16(q)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(d+y))) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g+y))))
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(U)
	z = w + -1
	if z != 0 {
		d = d + 8
		g = g + x
		w = z
		goto p
	}
	goto a
	goto a
}
func Fn25654(m *base.Module, l0 float64) float64 {
	var a, e, f, g, h int64
	var p, q, i, r int32
	var j, d, s, t, b, k, l, u, v, w, n, o, c, x float64
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370496 <= a {
		goto c
	}
	p = base.F64_eq(l0, float64(0))
	if p != 0 {
		goto d
	}
	j = math.Float64frombits(uint64(0x7ff8000000000000))
e:
	if p != 0 {
		d = j
		goto a
	}
	if a < 0 {
		d = j
		goto a
	}
	g = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	h = a & 4294967295
b:
	r = base.I32_wrap_i64(g) + 614242
	s = base.F64_convert_i32_s(int32(uint32(r)>>20) + i)
	t = base.F64_mul(s, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(r&1048575+1072079006)<<32|h), float64(-1))
	k = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, k)) & -4294967296)
	u = float64(0.4342944818781689)
	v = base.F64_mul(l, u)
	w = base.F64_add(t, v)
	n = base.F64_div(b, base.F64_add(b, float64(2)))
	o = base.F64_mul(n, n)
	c = base.F64_mul(o, o)
	x = base.F64_add(base.F64_sub(base.F64_sub(b, l), k), base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	return base.F64_add(w, base.F64_add(base.F64_add(v, base.F64_sub(t, w)), base.F64_add(base.F64_mul(x, u), base.F64_add(base.F64_mul(s, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(x, l), float64(2.5082946711645275e-11))))))
a:
	return d
c:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	e = a & 4294967295
	q = -1023
	f = int64(uint64(a) >> 32)
	if f != 1072693248 {
		g = f
		i = q
		h = e
		goto b
	}
	if e != 0 {
		g = f
		i = q
		h = e
		goto b
	}
	d = float64(0)
	goto a
d:
	j = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
}
